// Command region-adapter is the Region-side adapter that reads pre-aggregated
// monitoring metrics from the Region unified monitoring query layer, converts
// them into the Global metric contract, and exposes them on /metrics.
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

	"github.com/Gentleelephant/global-support/region-adapter/internal/client"
	"github.com/Gentleelephant/global-support/region-adapter/internal/collector"
	"github.com/Gentleelephant/global-support/region-adapter/internal/config"
	"github.com/Gentleelephant/global-support/region-adapter/internal/exporter"
	"github.com/Gentleelephant/global-support/region-adapter/internal/health"
	"github.com/Gentleelephant/global-support/region-adapter/internal/scheduler"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
	"github.com/Gentleelephant/global-support/region-adapter/internal/transformer"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	configPath := flag.String("config", "", "path to region-adapter config file")
	flag.Parse()
	if *configPath == "" {
		*configPath = os.Getenv("REGION_ADAPTER_CONFIG")
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if cfg.QueryBackendType != "" && cfg.QueryBackendType != "kubesphere-global-monitoring" {
		log.Fatalf("unsupported query_backend_type %q; phase 1 only supports kubesphere-global-monitoring", cfg.QueryBackendType)
	}

	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, cfg.Region)

	exp := exporter.New(reg, sm, cfg.Region)
	hlth := health.New(cfg, sm)

	pc := client.New(cfg.PrometheusBaseURL, cfg.QueryTimeout)
	xt := transformer.New(cfg.Region)
	groups := collector.SelectGroups(collector.DefaultMetricGroups(), cfg.MetricGroups)
	if len(groups) == 0 {
		log.Fatalf("no metric groups selected")
	}
	log.Printf("region-adapter configured metric_groups: %v", groupNames(groups))
	query := collector.NewGroupCollector(pc, xt, groups)
	cycle := collector.NewCycle(query, exp, sm, cfg.Region)
	sched := scheduler.New(cycle, cfg.CollectInterval, cfg.QueryTimeout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go sched.Run(ctx)

	mux := http.NewServeMux()
	mux.Handle(cfg.MetricsPath, promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg}))
	hlth.RegisterOn(mux)

	srv := &http.Server{
		Addr:    cfg.ListenAddress,
		Handler: mux,
	}

	go func() {
		log.Printf("region-adapter listening on %s", cfg.ListenAddress)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	sm.SetUp(0)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func groupNames(groups []collector.MetricGroup) []string {
	names := make([]string, 0, len(groups))
	for _, g := range groups {
		names = append(names, g.Name)
	}
	return names
}
