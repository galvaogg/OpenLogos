package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "endereço de escuta")
	publicURL := flag.String("public-url", os.Getenv("OPENLOGOS_SHARE_URL"), "origem pública, incluindo o esquema")
	dataDir := flag.String("data-dir", "openlogos-shares", "diretório dos compartilhamentos")
	flag.Parse()

	handler, err := newShareServer(*publicURL, os.Getenv("OPENLOGOS_SHARE_TOKEN"), *dataDir)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              *listen,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	served := make(chan error, 1)
	go func() {
		log.Printf("OpenLogos Share escutando em %s", server.Addr)
		served <- server.ListenAndServe()
	}()
	select {
	case err := <-served:
		log.Fatal(err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}
}
