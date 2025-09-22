package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/blackwhiser123/factorio-prometheus-exporter-go/internal/metrics"
	"github.com/blackwhiser123/factorio-prometheus-exporter-go/internal/parser"
	"github.com/blackwhiser123/factorio-prometheus-exporter-go/internal/watcher"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

func main() {
	// Command line flags
	var (
		statsFile = flag.String("stats-file", "/stats/stats.json", "Path to the Factorio stats JSON file")
		port      = flag.Int("port", 9090, "Port to serve metrics on")
		logLevel  = flag.String("log-level", "info", "Log level (debug, info, warn, error)")
		interval  = flag.Duration("interval", 30*time.Second, "Fallback interval to refresh metrics if file watching fails")
	)
	flag.Parse()

	// Setup logging
	level, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		logrus.WithError(err).Fatal("Invalid log level")
	}
	logrus.SetLevel(level)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	logrus.WithFields(logrus.Fields{
		"stats_file": *statsFile,
		"port":       *port,
		"log_level":  *logLevel,
		"interval":   *interval,
	}).Info("Starting Factorio Prometheus Exporter")

	// Initialize metrics
	factorioMetrics := metrics.NewFactorioMetrics()

	// Function to load and update metrics
	updateMetrics := func() {
		stats, err := parser.ParseStatsFile(*statsFile)
		if err != nil {
			logrus.WithError(err).Error("Failed to parse stats file")
			return
		}

		if err := parser.ValidateStats(stats); err != nil {
			logrus.WithError(err).Error("Invalid stats data")
			return
		}

		factorioMetrics.UpdateMetrics(stats)
	}

	// Initial metrics load
	updateMetrics()

	// Setup file watcher
	fileWatcher, err := watcher.NewFileWatcher(*statsFile, updateMetrics)
	if err != nil {
		logrus.WithError(err).Warn("Failed to setup file watcher, falling back to interval updates")
		fileWatcher = nil
	} else {
		fileWatcher.Start()
		defer fileWatcher.Stop()
	}

	// Setup interval updates as fallback
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			updateMetrics()
		}
	}()

	// Setup HTTP server
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", *port),
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		logrus.WithField("port", *port).Info("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithError(err).Fatal("HTTP server failed")
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logrus.Info("Shutting down gracefully...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logrus.WithError(err).Error("Failed to shutdown HTTP server gracefully")
	}

	logrus.Info("Exporter stopped")
}
