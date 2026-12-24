// Command server runs the budget manager. "server adduser NAME DISPLAY_NAME" creates a
// user, reading the password from standard input.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // time zones for images that lack them

	"budget-manager/internal/httpapi"
	"budget-manager/internal/postgres"
	"budget-manager/internal/service"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// databasePatience covers a first install, when PostgreSQL is still being downloaded and set up.
const databasePatience = 90 * time.Second

func main() {
	log := slog.New(httpapi.LogHandler{Handler: slog.NewJSONHandler(os.Stdout, nil)})
	if err := run(log, os.Args[1:]); err != nil {
		log.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	store, err := postgres.Open(ctx, url, databasePatience)
	if err != nil {
		return err
	}
	auth, err := service.NewAuth(store, service.PasswordCost)
	if err != nil {
		return errors.Join(err, store.Close())
	}
	switch {
	case len(args) == 0:
		err = serve(ctx, log, store, auth)
	case len(args) == 3 && args[0] == "adduser":
		err = addUser(ctx, auth, args[1], args[2])
	default:
		err = errors.New("usage: server [adduser NAME DISPLAY_NAME]")
	}
	return errors.Join(err, store.Close())
}

func addUser(ctx context.Context, auth *service.Auth, username, displayName string) error {
	password, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && password == "" {
		return fmt.Errorf("read password from standard input: %w", err)
	}
	return auth.Register(ctx, username, displayName, strings.TrimRight(password, "\r\n"))
}

// processRecurring posts due items at startup and then every hour, until ctx ends.
func processRecurring(ctx context.Context, log *slog.Logger, recurring *service.Recurring, lastRun prometheus.Gauge) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := recurring.ProcessDue(ctx); err == nil {
			lastRun.SetToCurrentTime()
		} else if ctx.Err() == nil {
			log.ErrorContext(ctx, "recurring items failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func serve(ctx context.Context, log *slog.Logger, store *postgres.Store, auth *service.Auth) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), store.Collector())

	admin := http.NewServeMux()
	admin.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	admin.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	admin.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := store.Ping(ctx); err != nil {
			log.WarnContext(ctx, "not ready", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})

	zone, err := time.LoadLocation(env("TIMEZONE", "Asia/Kolkata"))
	if err != nil {
		return err
	}
	var web fs.FS
	if dir := os.Getenv("WEB_DIR"); dir != "" {
		web = os.DirFS(dir)
	}
	today := service.ClockIn(zone, time.Now)
	ledger := service.NewLedger(store, today)
	recurring := service.NewRecurring(store, ledger, today)
	lastRun := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "budget_recurring_last_success_timestamp_seconds",
		Help: "When recurring items were last processed without an error.",
	})
	registry.MustRegister(lastRun)
	jobDone := make(chan struct{})
	go func() {
		defer close(jobDone)
		processRecurring(ctx, log, recurring, lastRun)
	}()

	servers := []*http.Server{
		newServer(env("LISTEN_ADDR", ":8080"), httpapi.New(auth, ledger, recurring, service.NewSavings(store, today), service.NewLoans(store, today), log, registry, web)),
		newServer(env("ADMIN_ADDR", ":9090"), admin),
	}
	failed := make(chan error, len(servers))
	for _, server := range servers {
		log.Info("listening", "address", server.Addr)
		go func() { failed <- server.ListenAndServe() }()
	}

	select {
	case <-ctx.Done():
		log.Info("shutting down")
	case err = <-failed:
	}
	stop() // also ends the recurring job when a server fails
	// The signal context is already cancelled, so shutdown gets a fresh deadline.
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	for _, server := range servers {
		err = errors.Join(err, server.Shutdown(shutdown))
	}
	<-jobDone
	return err
}

func newServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr: address, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute,
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
