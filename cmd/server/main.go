package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"pos-application/internal/config"
	"pos-application/internal/invoice"
	"pos-application/internal/product"
	"pos-application/internal/shared"
	"syscall"
	"time"
)

func main() {
	cfg := config.NewConfig()
	db, err := shared.NewDatabase(cfg)

	if err != nil {
		log.Printf("failed to connect to database: %v", err)
		return
	}

	defer db.Close()

	productHandler := product.NewHandler(db)
	invoiceHandler := invoice.NewHandler(db)
	router := NewRouter(invoiceHandler, productHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http server error: %v", err)
		}
	}()

	waitForShutdown(srv)
}

func waitForShutdown(srv *http.Server) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
