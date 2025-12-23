package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"pos-application/internal/invoice"
	"pos-application/internal/product"
	"pos-application/internal/shared"
	"pos-application/internal/shared/config"
	"syscall"
	"time"
)

func main() {
	cfg := config.NewConfig()
	log, closeLog, err := shared.NewLogger(*cfg)
	if err != nil {
		panic(err)
	}
	defer closeLog()
	db, err := shared.NewDatabase(cfg)

	if err != nil {
		log.Error("failed to connect to database", "err", err)
		return
	}

	defer db.Close()

	productHandler := product.NewHandler(db, log)
	invoiceHandler := invoice.NewHandler(db)
	router := NewRouter(invoiceHandler, productHandler)

	srv := &http.Server{
		Addr:    cfg.AppPort,
		Handler: router,
	}

	go func() {
		log.Info("http server started", "addr", srv.Addr)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Info("http server started", "addr", srv.Addr)
		}
	}()

	waitForShutdown(srv, log)
}

func waitForShutdown(srv *http.Server, log *slog.Logger) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server shutdown failed", "err", err)
	} else {
		log.Info("server stopped gracefully")
	}
}
