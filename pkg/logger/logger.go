package logger

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type ctxKey string

const (
	Key       ctxKey = "logger"
	RequestID ctxKey = "request_id"
)

type Logger struct {
	logger *zap.SugaredLogger
}

func New(ctx context.Context) (context.Context, error) {
	base, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}
	sugar := base.Sugar()

	return context.WithValue(ctx, Key, &Logger{logger: sugar}), nil
}

func GetLoggerFromContext(ctx context.Context) *Logger {
	logger, ok := ctx.Value(Key).(*Logger)
	if !ok || logger == nil || logger.logger == nil {
		return &Logger{logger: zap.NewNop().Sugar()}
	}
	return logger
}

func (l *Logger) Info(ctx context.Context, msg string, keysAndValues ...interface{}) {
	if l == nil || l.logger == nil {
		return
	}
	kv := addRequestID(ctx, keysAndValues)
	l.logger.Infow(msg, kv...)
}

func (l *Logger) Debug(ctx context.Context, msg string, keysAndValues ...interface{}) {
	if l == nil || l.logger == nil {
		return
	}
	kv := addRequestID(ctx, keysAndValues)
	l.logger.Debugw(msg, kv...)
}

func (l *Logger) Error(ctx context.Context, msg string, keysAndValues ...interface{}) {
	if l == nil || l.logger == nil {
		return
	}

	kv := addRequestID(ctx, keysAndValues)

	if err := ctx.Err(); err != nil {
		kv = append(kv, "context_error", err.Error())
	}

	l.logger.Errorw(msg, kv...)
}

func (l *Logger) Warn(ctx context.Context, msg string, keysAndValues ...interface{}) {
	if l == nil || l.logger == nil {
		return
	}
	kv := addRequestID(ctx, keysAndValues)
	l.logger.Warnw(msg, kv...)
}

func WithRequestID(ctx context.Context, rid string) context.Context {
	return context.WithValue(ctx, RequestID, rid)
}

func addRequestID(ctx context.Context, kv []interface{}) []interface{} {
	if rid, ok := ctx.Value(RequestID).(string); ok {
		return append(kv, "request_id", rid)
	}
	return kv
}

func GRPCLoggerInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	guid := uuid.New().String()
	ctx = context.WithValue(ctx, RequestID, guid)

	start := time.Now()
	GetLoggerFromContext(ctx).Info(ctx, "request started",
		"method", info.FullMethod,
		"start_time", start,
		"request_id", guid,
	)

	resp, err := next(ctx, req)

	duration := time.Since(start)
	if err != nil {
		GetLoggerFromContext(ctx).Error(ctx, "request failed",
			"method", info.FullMethod,
			"request_id", guid,
			"duration", duration,
			"error", err,
		)
	} else {
		GetLoggerFromContext(ctx).Info(ctx, "request completed",
			"method", info.FullMethod,
			"request_id", guid,
			"duration", duration,
		)
	}

	return resp, err
}

func GRPCStreamLoggerInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	guid := uuid.New().String()
	ctx := context.WithValue(ss.Context(), RequestID, guid)

	start := time.Now()
	GetLoggerFromContext(ctx).Info(ctx, "stream started",
		"method", info.FullMethod,
		"is_client_stream", info.IsClientStream,
		"is_server_stream", info.IsServerStream,
		"request_id", guid,
		"start_time", start,
	)

	wrapped := &wrappedServerStream{
		ServerStream: ss,
		ctx:          ctx,
	}

	err := handler(srv, wrapped)

	duration := time.Since(start)
	if err != nil {
		GetLoggerFromContext(ctx).Error(ctx, "stream failed",
			"method", info.FullMethod,
			"request_id", guid,
			"duration", duration,
			"error", err,
		)
	} else {
		GetLoggerFromContext(ctx).Info(ctx, "stream completed",
			"method", info.FullMethod,
			"request_id", guid,
			"duration", duration,
		)
	}

	return err
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}
