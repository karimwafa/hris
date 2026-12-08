package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/factory-payroll/backend/internal/auth"
	"github.com/factory-payroll/backend/internal/config"
	"github.com/factory-payroll/backend/internal/database"
	"github.com/factory-payroll/backend/internal/repository"
	"github.com/factory-payroll/backend/internal/service"
	"github.com/factory-payroll/backend/internal/storage"
	httptransport "github.com/factory-payroll/backend/internal/transport/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	objStore, err := storage.NewLocalStorage("./uploads", "/uploads")
	if err != nil {
		log.Fatalf("init storage: %v", err)
	}

	tokenMgr := auth.NewTokenManager(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)
	authRepo := repository.NewAuthRepository(pool)
	masterRepo := repository.NewMasterRepository(pool)
	workflowRepo := repository.NewWorkflowRepository(pool)
	attRepo := repository.NewAttendanceRepository(pool)
	payRepo := repository.NewPayrollRepository(pool)
	payRunner := service.NewPayrollRunner(payRepo)

	handlers := httptransport.NewHandlers(
		pool, tokenMgr, objStore, cfg.Timezone,
		authRepo, masterRepo, workflowRepo, attRepo, payRepo, payRunner,
	)
	router := httptransport.NewRouter(handlers, tokenMgr)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	go func() {
		log.Printf("factory-payroll API listening on :%s (%s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
	log.Println("server stopped")
}
