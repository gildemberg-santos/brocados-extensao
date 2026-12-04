// brocados-extensao é a extensão local do Brocados Lanches.
// Recebe webhooks do projeto principal e executa integrações locais.
// Integração atual: envio de mensagens por WhatsApp.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"brocados-extensao/internal/config"
	"brocados-extensao/internal/webhook"
	wa "brocados-extensao/internal/whatsapp"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return fmt.Errorf("configuração inválida: %w", err)
	}

	level := slog.LevelInfo
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := wa.New(ctx, wa.Config{DBPath: cfg.DBPath, LogLevel: cfg.LogLevel}, log)
	if err != nil {
		return fmt.Errorf("iniciar cliente WhatsApp: %w", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Warn("erro ao fechar sessão", "erro", err)
		}
	}()

	if err := client.Connect(ctx); err != nil {
		return fmt.Errorf("conectar ao WhatsApp: %w", err)
	}

	srv := webhook.New(webhook.Config{
		Addr:    cfg.Addr,
		Path:    cfg.Path,
		Token:   cfg.Token,
		Timeout: cfg.SendTimeout,
	}, client, log)

	serveErr := make(chan error, 1)
	go func() {
		log.Info("servidor HTTP pronto", "addr", cfg.Addr, "rota", "POST "+cfg.Path)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Info("encerrando...")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("servidor HTTP falhou: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Warn("erro no shutdown do servidor HTTP", "erro", err)
	}
	return nil
}
