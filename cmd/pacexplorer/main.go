package main

import (
	"context"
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
	flag.Parse()

	server, err := web.New(pacdata.New(*pacdataURL))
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
