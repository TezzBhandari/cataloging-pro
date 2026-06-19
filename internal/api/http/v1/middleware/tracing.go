package middleware

import (
	"net/http"
	"strconv"

	"github.com/TejendraSinghBhandari/loksewa/pkg/trace"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

const tracerName = "github.com/TejendraSinghBhandari/loksewa/http"

// Tracing starts a span for each HTTP request and propagates trace context.
// Register early in the middleware chain (e.g. after recover).
func Tracing() gin.HandlerFunc {
	tracer := otel.Tracer(tracerName)
	prop := otel.GetTextMapPropagator()

	return func(c *gin.Context) {
		ctx := prop.Extract(c.Request.Context(), &ginHeaderCarrier{c.Request.Header})
		spanName := c.Request.Method + " " + c.FullPath()
		if spanName == " " {
			spanName = c.Request.Method + " " + c.Request.URL.Path
		}

		ctx, span := tracer.Start(ctx, spanName)
		defer span.End()

		ctx = trace.ContextWithRequestID(ctx, span.SpanContext().TraceID().String())
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		status := c.Writer.Status()
		span.SetAttributes(
			attribute.Int("http.status_code", status),
			attribute.String("http.method", c.Request.Method),
			attribute.String("http.route", c.FullPath()),
		)
		if status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, strconv.Itoa(status))
		}
	}
}

// ginHeaderCarrier adapts http.Header to propagation.TextMapCarrier.
type ginHeaderCarrier struct {
	header http.Header
}

func (c *ginHeaderCarrier) Get(key string) string {
	return c.header.Get(key)
}

func (c *ginHeaderCarrier) Set(key, value string) {
	c.header.Set(key, value)
}

func (c *ginHeaderCarrier) Keys() []string {
	keys := make([]string, 0, len(c.header))
	for k := range c.header {
		keys = append(keys, k)
	}
	return keys
}
