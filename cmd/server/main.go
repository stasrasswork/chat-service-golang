package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chat_service/internal/config"
	"chat_service/internal/repository"
	"chat_service/internal/repository/redisclient"
	"chat_service/internal/service"
	grpcTransport "chat_service/internal/transport/grpc"
	httpTransport "chat_service/internal/transport/http"
	chatpb "chat_service/pkg/api/chatpb/api"
	"chat_service/pkg/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx := context.Background()

	ctx, err := logger.New(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	lg := logger.GetLoggerFromContext(ctx)

	cfg, err := config.New(ctx)
	if err != nil {
		lg.Error(ctx, "Failed to load configuration", "error", err)
		os.Exit(1)
	}

	db, err := repository.New(&cfg.Config)
	if err != nil {
		lg.Error(ctx, "Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	lg.Info(ctx, "Database connected successfully")

	cache := redisclient.NewCache(
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
		cfg.CacheTTL,
	)
	defer cache.Client.Close()
	lg.Info(ctx, "Redis cache initialized", "addr", cfg.RedisAddr, "db", cfg.RedisDB)

	pubsub := redisclient.NewPubSub(cache.Client)
	lg.Info(ctx, "Redis PubSub initialized")

	roomRepo := repository.NewRoomRepository(db.Pool, cache)
	messageRepo := repository.NewMessageRepository(db.Pool, cache)
	memberRepo := repository.NewMemberRepository(db.Pool, cache)

	roomService := service.NewRoomService(roomRepo)
	memberService := service.NewMemberService(memberRepo, roomRepo)
	messageService := service.NewMessageService(messageRepo, roomRepo, memberRepo)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(logger.GRPCLoggerInterceptor),
		grpc.StreamInterceptor(logger.GRPCStreamLoggerInterceptor),
	)
	chatService := grpcTransport.NewChatGRPCServer(
		roomService,
		memberService,
		messageService,
		pubsub,
	)
	chatpb.RegisterChatServiceServer(grpcServer, chatService)
	reflection.Register(grpcServer)

	grpcAddr := fmt.Sprintf(":%d", cfg.GRPCPort)
	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		lg.Error(ctx, "Failed to listen on gRPC port", "port", cfg.GRPCPort, "error", err)
		os.Exit(1)
	}

	go func() {
		lg.Info(ctx, "Starting gRPC server", "addr", grpcAddr)
		if err := grpcServer.Serve(grpcListener); err != nil {
			lg.Error(ctx, "gRPC server failed", "error", err)
		}
	}()

	gatewayAddr := fmt.Sprintf("localhost:%d", cfg.GRPCPort)
	gateway, err := httpTransport.NewGateway(ctx, gatewayAddr)
	if err != nil {
		lg.Error(ctx, "Failed to create HTTP gateway", "error", err)
		os.Exit(1)
	}

	httpMux := http.NewServeMux()
	httpMux.Handle("/", gateway)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      httpMux,
		ReadTimeout:  cfg.HTTPTimeout,
		WriteTimeout: cfg.HTTPTimeout,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		lg.Info(ctx, "Starting HTTP server", "addr", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Error(ctx, "HTTP server failed", "error", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	lg.Info(ctx, "Shutting down servers...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		lg.Error(ctx, "HTTP server shutdown error", "error", err)
	}

	grpcServer.GracefulStop()

	lg.Info(ctx, "Servers shut down successfully")
}
