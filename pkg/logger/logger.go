package logger

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/TejendraSinghBhandari/loksewa/pkg/trace"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	logger ILogger
	once   sync.Once
)

type ILogger interface {
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Warn(ctx context.Context, msg string, fields ...zap.Field)
	Fatal(ctx context.Context, msg string, fields ...zap.Field)
	With(fields ...zap.Field) ILogger
}

type Logger struct {
	otel *otelzap.Logger
}

func (l *Logger) Info(ctx context.Context, msg string, fields ...zap.Field) {
	enriched := l.enrich(ctx, fields)
	l.otel.InfoContext(ctx, msg, enriched...)
	l.addSpanEvent(ctx, msg, enriched)
}

func (l *Logger) Error(ctx context.Context, msg string, fields ...zap.Field) {
	enriched := l.enrich(ctx, fields)
	l.otel.ErrorContext(ctx, msg, enriched...)
	l.addSpanEvent(ctx, msg, enriched)
}

func (l *Logger) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	enriched := l.enrich(ctx, fields)
	l.otel.DebugContext(ctx, msg, enriched...)
	l.addSpanEvent(ctx, msg, enriched)
}

func (l *Logger) Warn(ctx context.Context, msg string, fields ...zap.Field) {
	enriched := l.enrich(ctx, fields)
	l.otel.WarnContext(ctx, msg, enriched...)
	l.addSpanEvent(ctx, msg, enriched)
}

func (l *Logger) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	enriched := l.enrich(ctx, fields)
	l.otel.FatalContext(ctx, msg, enriched...)
	l.addSpanEvent(ctx, msg, enriched)
}

func (l *Logger) With(fields ...zap.Field) ILogger {
	base := l.otel.Logger.With(fields...)
	return &Logger{otel: otelzap.New(base)}
}

// addSpanEvent records the log message as an event on the current span so it shows up in the trace (Events).
// otelzap emits to the OTel Logs pipeline only; it does not add trace span events.
func (l *Logger) addSpanEvent(ctx context.Context, msg string, _ []zap.Field) {
	span := oteltrace.SpanFromContext(ctx)
	if !span.IsRecording() {
		return
	}
	span.AddEvent(msg)
}

// enrich adds request_id, trace_id, and span_id from context so every log line can be correlated.
func (l *Logger) enrich(ctx context.Context, fields []zap.Field) []zap.Field {
	if requestID := trace.RequestIDFromContext(ctx); requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}
	span := oteltrace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		fields = append(fields,
			zap.String("trace_id", span.SpanContext().TraceID().String()),
			zap.String("span_id", span.SpanContext().SpanID().String()))
	}
	return fields
}

func init() {
	once.Do(initializeLogger)
}

func initializeLogger() {
	stdout := zapcore.AddSync(os.Stdout)

	level := zap.InfoLevel
	if levelEnv := os.Getenv("LOG_LEVEL"); levelEnv != "" {
		if l, err := zapcore.ParseLevel(levelEnv); err == nil {
			level = l
		} else {
			log.Println(fmt.Errorf("invalid LOG_LEVEL %q, defaulting to INFO: %w", levelEnv, err))
		}
	}

	productionCfg := zap.NewProductionEncoderConfig()
	productionCfg.TimeKey = "timestamp"
	productionCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(productionCfg),
		stdout,
		zap.NewAtomicLevelAt(level),
	)

	zapLogger := zap.New(core)
	logger = &Logger{otel: otelzap.New(zapLogger)}
}

func Get() ILogger {
	return logger
}
