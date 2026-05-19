package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pingancoin/pacexplorer/internal/pacdata"
	"github.com/Pingancoin/pacexplorer/internal/web"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:9709", "HTTP listen address")
	pacdataURL := flag.String("pacdata", "http://127.0.0.1:9609", "pacdata base URL")
	cacheTTL := flag.Duration("cachettl", 5*time.Second, "in-memory cache TTL for pacdata-backed reads")
	labelsPath := flag.String("labels", "", "optional JSON file of address labels")
	flag.Parse()

	labels, err := loadLabels(*labelsPath)
	if err != nil {
		exit(err)
	}

	server, err := web.New(pacdata.New(*pacdataURL), web.Options{
		CacheTTL: *cacheTTL,
		Labels:   labels,
	})
	if err != nil {
		exit(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{
		Addr:              *listen,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("pacexplorer listening on http://%s", *listen)
		log.Printf("pacexplorer upstream pacdata %s", *pacdataURL)
		if *labelsPath != "" {
			log.Printf("pacexplorer labels %s", *labelsPath)
		}
		log.Printf("pacexplorer cache ttl %s", cacheTTL.String())
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-errCh:
		exit(err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		exit(err)
	}
}

func exit(err error) {
	fmt.Fprintln(os.Stderr, "pacexplorer:", err)
	os.Exit(1)
}

func loadLabels(path string) (map[string]string, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	labels := map[string]string{}
	if err := json.Unmarshal(data, &labels); err != nil {
		return nil, fmt.Errorf("labels %s: %w", path, err)
	}
	return labels, nil
}
