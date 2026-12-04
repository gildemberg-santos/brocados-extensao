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
	"brocados-extensao/internal/printing"
	"brocados-extensao/internal/webhook"
	wa "brocados-extensao/internal/whatsapp"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "serve", "run":
			return runServe(args[1:])
		case "printer":
			return runPrinter(args[1:])
		case "help", "-h", "--help":
			printUsage()
			return nil
		default:
			// compat: flags antigas do servidor (ex.: -addr ...)
			if strings.HasPrefix(args[0], "-") {
				return runServe(args)
			}
			_, _ = fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n", args[0])
			printUsage()
			return fmt.Errorf("comando desconhecido: %s", args[0])
		}
	}
	return runServe(args)
}

func printUsage() {
	_, _ = fmt.Fprintln(os.Stdout, `brocados-extensao - extensão local do Brocados Lanches

Uso:
  brocados-extensao [serve] [flags]          Inicia o servidor de webhooks
  brocados-extensao printer list              Lista impressoras disponíveis
  brocados-extensao printer show              Mostra configuração atual
  brocados-extensao printer select <nome>     Seleciona impressora padrão
  brocados-extensao printer test              Envia impressão de teste
  brocados-extensao printer validate          Valida impressora configurada
  brocados-extensao printer config [flags]    Atualiza configuração de impressão
  brocados-extensao printer reset             Restaura configuração padrão

Use "brocados-extensao serve -h" ou "brocados-extensao printer config -h" para ver flags.`)
}

func runServe(args []string) error {
	cfg, err := config.Load(args)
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
		Addr:      cfg.Addr,
		Path:      cfg.Path,
		PrintPath: cfg.PrintPath,
		Token:     cfg.Token,
		Timeout:   cfg.SendTimeout,
	}, client, log)

	printStore := printing.NewStore(cfg.PrinterConfigPath)
	printService := printing.NewService(printStore, printing.NewManager(), log)
	srv.SetPrinter(printService)

	serveErr := make(chan error, 1)
	go func() {
		log.Info("servidor HTTP pronto", "addr", cfg.Addr, "whatsapp", "POST "+cfg.Path, "print", "POST "+cfg.PrintPath)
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
