package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/validate"

	ordersv1connect "github.com/amir78729/connectrpc-playground/apps/api/gen/orders/v1/ordersv1connect"
	"github.com/amir78729/connectrpc-playground/apps/api/internal/auth"
	"github.com/amir78729/connectrpc-playground/apps/api/internal/orders"
	"github.com/amir78729/connectrpc-playground/apps/api/internal/rpc"
)

const demoUserID = "user_demo"

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	port := envOr("PORT", "8080")
	devToken := envOr("DEV_TOKEN", "dev-token")

	// appCtx is the parent of every request context, so SIGTERM cancels active
	// streams before Shutdown waits for them.
	appCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store := orders.NewStore()
	orders.SeedDemo(store, demoUserID)
	service := orders.NewService(store, logger, true)
	handler := orders.NewHandler(service, logger)

	// Interceptors run outside-in. Auth and validation both happen before the
	// handler, and none of them need the request body.
	server := connect.NewServer(
		rpc.Recovery(logger),
		rpc.Logging(logger),
		auth.Interceptor(devToken, demoUserID),
		validate.NewServerInterceptor(),
	)
	ordersv1connect.RegisterOrderServiceHandler(server, handler)

	mux := http.NewServeMux()
	connecthttp.Mount(mux, server,
		connecthttp.WithCompressMinBytes(1024),
		connecthttp.WithReadMaxBytes(4<<20),
	)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// No ReadTimeout or WriteTimeout: server streams are long-lived.
		BaseContext: func(net.Listener) context.Context { return appCtx },
	}

	// h2c lets gRPC clients use HTTP/2 without TLS in local development.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	httpServer.Protocols = protocols

	errCh := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", httpServer.Addr, "protocols", "connect, grpc, grpc-web")
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen: %w", err)
		}
	case <-appCtx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
	}
	return nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
