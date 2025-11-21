package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/julienschmidt/httprouter"

    "library/backend/internal/api"
    "library/backend/internal/config"
    dbconn "library/backend/internal/db"
)

func main() {
    cfg := config.FromEnv()

    router := httprouter.New()
    router.GET("/healthz", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("ok"))
    })

    // DB
    pool, err := dbconn.Connect(cfg.DBDsn)
    if err != nil {
        log.Fatalf("db connect error: %v", err)
    }
    defer pool.Close()

    // Ensure admin user exists if provided via env
    if err := dbconn.EnsureAdmin(pool, os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD")); err != nil {
        log.Printf("ensure admin failed: %v", err)
    }

    // Mount API
    apiSvc := api.New(pool, cfg.JWTSecret)
    apiSvc.RegisterRoutes(router)

    srv := &http.Server{
        Addr:              ":" + cfg.Port,
        Handler:           api.CorsMiddleware(router),
        ReadTimeout:       10 * time.Second,
        ReadHeaderTimeout: 10 * time.Second,
        WriteTimeout:      15 * time.Second,
        IdleTimeout:       60 * time.Second,
    }

    go func() {
        log.Printf("server listening on :%s", cfg.Port)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("listen: %v", err)
        }
    }()

    // handle graceful shutdown
    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
    <-stop
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    _ = srv.Shutdown(ctx)
}

