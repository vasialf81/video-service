package interceptor

import (
	"context"
	"runtime/debug"
	"time"

	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func LogInterceptor(isDev bool) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		start := time.Now()

		defer func() {
			if r := recover(); r != nil {
				stack := string(debug.Stack())

				log.WithFields(log.Fields{
					"grpc_method": info.FullMethod,
					"panic":       r,
					"stack":       stack,
					"duration_ms": time.Since(start).Milliseconds(),
				}).Error("panic recovered in gRPC handler")

				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()

		resp, err = handler(ctx, req)

		logFields := log.Fields{
			"grpc_method": info.FullMethod,
			"error":       err,
			"duration_ms": time.Since(start).Milliseconds(),
		}

		if err == nil {
			log.WithFields(logFields).Info("gRPC request finished")
		} else {
			log.WithFields(logFields).WithError(err).Error("gRPC request error")
		}

		return resp, err
	}
}