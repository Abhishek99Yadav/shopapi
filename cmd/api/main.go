package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Abhishek99Yadav/shopapi/internal/httpx"
	"github.com/Abhishek99Yadav/shopapi/internal/inventory"
	"github.com/Abhishek99Yadav/shopapi/internal/product"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	mux := http.NewServeMux()
	product.NewHandler(product.NewMemStore()).Register(mux)

	inv := inventory.NewService(
		inventory.FakeChecker{Delay: 80 * time.Millisecond, PerWH: 7},
		[]string{"noida", "mumbai", "bengaluru"},
		500*time.Millisecond,
	)
	inventory.NewHandler(inv).Register(mux)

	handler := httpx.Chain(mux,
		httpx.RequestID,
		httpx.Logger(log),
		httpx.Recover(log),
		httpx.CORS("http://localhost:5173"),
	)

	srv := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Info("stopped")
}
