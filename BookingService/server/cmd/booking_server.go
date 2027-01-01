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

	"github.com/m/internal"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	mux := http.NewServeMux()
	classrooms, err := internal.Init("./internal/booking.db", "Classrooms")
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		return
	}
	hosts, err := internal.Init("./internal/booking.db", "Hosts")
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		return
	}
	handler := internal.Handler{
		Classrooms: classrooms,
		Hosts:      hosts,
	}
	mux.HandleFunc("GET /health", internal.ErrorMiddleware(handler.Healthz, log))
	mux.HandleFunc("GET /classrooms", internal.ErrorMiddleware(handler.GetClassrooms, log))
	mux.HandleFunc("GET /classrooms/{room}", internal.ErrorMiddleware(handler.GetClassroom, log))
	mux.HandleFunc("POST /classrooms", internal.ErrorMiddleware(handler.AddClassroom, log))
	mux.HandleFunc("POST /classrooms/{room}", internal.ErrorMiddleware(handler.DeleteClassroom, log))
	mux.HandleFunc("GET /hosts", internal.ErrorMiddleware(handler.GetHosts, log))
	mux.HandleFunc("GET /classrooms/{room}/hosts", internal.ErrorMiddleware(handler.GetHost, log))
	mux.HandleFunc("GET /web", internal.ErrorMiddleware(handler.HomePage, log))
	mux.HandleFunc("GET /web/classrooms", internal.ErrorMiddleware(handler.HtmlClassrooms, log))
	mux.HandleFunc("GET /web/hosts", internal.ErrorMiddleware(handler.HtmlHosts, log))
	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err = <-serverErr:
		if err != nil && errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			return
		}
	case <-ctx.Done():
		log.Info("shut down server")
	}
	shutDownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = server.Shutdown(shutDownCtx); err != nil {
		log.Error("failed to shut down server", "error", err)
		server.Close()
	}
	log.Info("Server closed")
}
