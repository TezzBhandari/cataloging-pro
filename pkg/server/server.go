package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/gin-gonic/gin"
)

const (
	_defaultAddr            = ":4000"
	_defaultReadTimeout     = 5 * time.Second
	_defaultWriteTimeout    = 5 * time.Second
	_defaultShutdownTimeout = 5 * time.Second
	_defaultIdleTimeout     = 5 * time.Second
)

type Option func(s *Server)

type Server struct {
	srv             *http.Server
	router          *gin.Engine
	addr            string
	readTimeout     time.Duration
	writeTimeout    time.Duration
	idleTimeout     time.Duration
	shutdownTimeout time.Duration
}

func NewServer(opts ...Option) *Server {
	s := &Server{
		srv:             nil,
		router:          nil,
		addr:            _defaultAddr,
		readTimeout:     _defaultReadTimeout,
		writeTimeout:    _defaultWriteTimeout,
		idleTimeout:     _defaultIdleTimeout,
		shutdownTimeout: _defaultShutdownTimeout,
	}

	for _, opt := range opts {
		opt(s)
	}

	s.router = gin.Default()
	s.srv = &http.Server{
		Addr:         s.addr,
		Handler:      s.router.Handler(),
		WriteTimeout: s.writeTimeout,
		ReadTimeout:  s.readTimeout,
		IdleTimeout:  s.idleTimeout,
	}
	return s
}

func (s *Server) Start() {
	go func() {
		logger.Get().Info(context.TODO(), fmt.Sprintf("Server starting on '%s'", s.addr))
		if err := s.srv.ListenAndServe(); err != nil {
			logger.Get().Fatal(context.TODO(), fmt.Sprintf("listen: %s\n", err))
		}
	}()
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Server) GetHttpServer() *http.Server {
	return s.srv
}

func (s *Server) GetRouter() *gin.Engine {
	return s.router
}

func WithAddress(addr string) Option {
	return func(s *Server) {
		s.addr = addr
	}
}
