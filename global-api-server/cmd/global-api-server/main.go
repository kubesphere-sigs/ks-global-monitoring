// Command global-api-server is the Global API Server that proxies federated
// monitoring queries to Region adapters and exposes a unified API for global
// metrics, health, and metadata.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fmt"

	"github.com/Gentleelephant/global-support/global-api-server/internal/auth"
	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-api-server/internal/server"
)

func buildAuthenticator(cfg *config.Config) (auth.Authenticator, error) {
	switch cfg.AuthMode {
	case "noop":
		return auth.NewNoop(), nil
	case "header":
		return auth.NewHeader(
			cfg.AuthHeaderUser,
			cfg.AuthHeaderRegions,
			cfg.AuthHeaderWorkspaces,
			cfg.AuthHeaderNamespaces,
			cfg.AuthHeaderDelimiter,
		), nil
	default:
		return nil, fmt.Errorf("unsupported auth_mode %q", cfg.AuthMode)
	}
}

func main() {
	configPath := flag.String("config", "", "path to global-api-server config file")
	flag.Parse()
	if *configPath == "" {
		*configPath = os.Getenv("GLOBAL_API_SERVER_CONFIG")
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	client, err := prometheus.NewClient(cfg)
	if err != nil {
		log.Fatalf("failed to create prometheus client: %v", err)
	}

	authenticator, err := buildAuthenticator(cfg)
	if err != nil {
		log.Fatalf("failed to create authenticator: %v", err)
	}

	srv, err := server.New(cfg, client, authenticator)
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpSrv := &http.Server{
		Addr:    cfg.ListenAddress,
		Handler: srv.Handler(),
	}

	go func() {
		log.Printf("global-api-server listening on %s", cfg.ListenAddress)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}
}
