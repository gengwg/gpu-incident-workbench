package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"gpu-incident-workbench/internal/httpapi"
	"gpu-incident-workbench/internal/incident"
	"gpu-incident-workbench/web"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	address := flag.String("addr", "127.0.0.1:8080", "loopback HTTP listen address")
	input := flag.String("input", "examples/incidents.json", "validated incident JSON bundle")
	flag.Parse()
	if err := validateListenAddress(*address); err != nil {
		return err
	}
	bundle, err := loadBundle(*input)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: *address, Handler: applicationHandler(bundle),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return err
	}
	serveErrors := make(chan error, 1)
	go func() { serveErrors <- server.Serve(listener) }()
	log.Printf("GPU Incident Workbench listening on %s with read-only synthetic evidence", server.Addr)

	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serveErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-signalContext.Done():
	}
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownContext)
}

func loadBundle(path string) (*incident.Bundle, error) {
	input, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open incident bundle: %w", err)
	}
	defer input.Close()
	bundle, err := incident.Load(input)
	if err != nil {
		return nil, fmt.Errorf("load incident bundle: %w", err)
	}
	return bundle, nil
}

func applicationHandler(bundle *incident.Bundle) http.Handler {
	return httpapi.New(bundle, web.Assets(), time.Now)
}

func validateListenAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid listen address: %w", err)
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("listen address must use localhost or a loopback IP, not %q", host)
	}
	return nil
}
