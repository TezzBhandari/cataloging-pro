package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	stdErrors "errors"

	controller "github.com/TejendraSinghBhandari/loksewa/internal/api/http/v1/controller"
	"github.com/TejendraSinghBhandari/loksewa/internal/api/http/v1/middleware"
	routes "github.com/TejendraSinghBhandari/loksewa/internal/api/http/v1/router"
	cache "github.com/TejendraSinghBhandari/loksewa/internal/cache/redis"
	"github.com/TejendraSinghBhandari/loksewa/internal/config"
	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/framework"
	"github.com/TejendraSinghBhandari/loksewa/internal/infra/postgres"
	"github.com/TejendraSinghBhandari/loksewa/internal/infra/redis"
	ports "github.com/TejendraSinghBhandari/loksewa/internal/ports/oauth"
	"github.com/TejendraSinghBhandari/loksewa/internal/providers/central"
	"github.com/TejendraSinghBhandari/loksewa/internal/providers/oauth"
	repository "github.com/TejendraSinghBhandari/loksewa/internal/repository/postgres"
	service "github.com/TejendraSinghBhandari/loksewa/internal/service"
	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/TejendraSinghBhandari/loksewa/pkg/server"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	_ "github.com/TejendraSinghBhandari/loksewa/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	log := logger.Get().With(zap.String("Component", "Startup"), zap.String("Method", "main"))
	defer log.Info(context.Background(), "Stopping application")

	appConfig, err := config.Load()
	if err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("Failed to load config: %v", err))
	}

	pg, err := postgres.NewPostgres(appConfig.PostgresqlDatabaseConfig)
	if err != nil {
		log.Fatal(context.Background(), "")
	}

	redisClient, err := redis.NewRedis(appConfig.RedisConfig)
	if err != nil {
		log.Fatal(context.Background(), "")
	}

	oar := repository.WithOAuthRepository(pg)

	transactor := postgres.WithGORMTransactor(pg)

	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	as := service.NewAuthService(
		oar,
		httpClient,
		appConfig.CentralAuthConfig.TokenURL,
		appConfig.CentralAuthConfig.LogoutURL,
		appConfig.CentralAuthConfig.ClientID,
		appConfig.CentralAuthConfig.ClientSecret,
	)

	tc := cache.WithTokenCache(redisClient)

	centralProvider := oauth.NewCentralProvider(*appConfig.CentralAuthConfig)
	oas := service.WithOAuthService(tc, oar, transactor, []ports.IOAuthProvider{centralProvider})

	ac := controller.WithAuthController(as)
	oac := controller.WithOAuthController(oas)

	jwksRefresh := time.Duration(appConfig.CentralAuthConfig.JWKSRefreshSeconds) * time.Second
	jwksProvider := central.NewJWKSProvider(appConfig.CentralAuthConfig.JWKSEndpoint, jwksRefresh)
	jwksProvider.Start(context.Background())
	defer jwksProvider.Stop()

	authMiddleware := middleware.WithAuthMiddleware(as, tc, jwksProvider)

	appServer := server.NewServer(server.WithAddress(fmt.Sprintf(":%s", appConfig.ServerConfig.Port)))
	r := appServer.GetRouter()

	r.Use(middleware.GlobalRecoverMiddleware())
	r.Use(middleware.Tracing())
	r.Use(middleware.APILogger())

	r.NoRoute(func(c *gin.Context) {
		pageNotFoundErr := appErrors.NotFound("NotFoundHandler", "Uh Oh 😥... We can't find the page you are looking for.", stdErrors.New("page not found"))
		framework.WriteErrResponse(c, pageNotFoundErr)
	})

	api := r.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) {
		err := pg.HealthCheck()
		if err != nil {
			framework.WriteErrResponse(c, err)
		}
		err = redisClient.HealthCheck()
		if err != nil {
			framework.WriteErrResponse(c, err)
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	routes.WithAuthRouter(ac, authMiddleware).Register(api)
	routes.WithOAuthRouter(oac, authMiddleware).Register(api)

	if config.GetSwaggerEnabled() == "true" {
		swaggerGroup := r.Group("/swagger")
		swaggerGroup.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	appServer.Start()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info(context.Background(), "Shutting down server...")
	if err := appServer.Shutdown(); err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("Server forced to shutdown: %v", err))
	}
	log.Info(context.Background(), "Server exiting")
}
