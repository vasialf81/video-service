package main

import (
	"context"
	"net"
	"os"
	"runtime/debug"
	pb "video-platform/video-service/internals/api/grpc/pb"
	"video-platform/video-service/internals/di"

	"video-platform/video-service/internals/api/grpc/interceptor"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type ServiceHook struct {
	ServiceName string
}

func (h *ServiceHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *ServiceHook) Fire(entry *logrus.Entry) error {
	entry.Data["service"] = h.ServiceName
	return nil
}

func initLog(isDev bool) {
	logrus.SetOutput(os.Stdout)
	logrus.AddHook(&ServiceHook{
		ServiceName: "video-platform/video-service",
	})

	logrus.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: isDev,
	})

	if isDev {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Debug("Log initialized in development mode")
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
}

func main() {
	isDev := os.Getenv("GO_MODE") == "development"
	ctx := context.Background()

	// Global panic handler
	defer func() {
		if r := recover(); r != nil {
			logrus.WithFields(logrus.Fields{
				"panic": r,
				"stack": string(debug.Stack()),
			}).Fatal("Fatal panic during service setup")
		}
	}()

	initLog(isDev)

	// Listen on port 50051
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		logrus.WithError(err).Fatal("Failed to start TCP listener")
	}

	// Create gRPC service
	videoService := di.GetGRPCVideoService(ctx, isDev)
	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(interceptor.LogInterceptor(isDev)))
	pb.RegisterVideoServiceServer(grpcServer, videoService)

	// add a reflection thus development can be much easier
	if isDev {
		reflection.Register(grpcServer)
	}

	logrus.Info("gRPC server running on :3000")
	if err := grpcServer.Serve(listener); err != nil {
		logrus.WithError(err).Fatal("Failed to serve gRPC")
	}
}
