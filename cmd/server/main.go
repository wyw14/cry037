package main

import (
	"context"
	"errors"
	"github.com/wyw14/cry037/internal/application"
	"github.com/wyw14/cry037/internal/config"
	"github.com/wyw14/cry037/internal/repository"
	studiohttp "github.com/wyw14/cry037/internal/transport/http"
	"go.uber.org/zap"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Read()
	log, _ := zap.NewProduction()
	defer log.Sync()
	intake := application.NewIntake(repository.NewEquipmentMemory())
	srv := &http.Server{Addr: cfg.Address, Handler: studiohttp.Router(intake, log), ReadHeaderTimeout: 4 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("serve", zap.Error(err))
		}
	}()
	<-ctx.Done()
	end, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = srv.Shutdown(end)
}
