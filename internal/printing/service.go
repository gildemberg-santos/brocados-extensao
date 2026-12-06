package printing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

var ErrEmptyContent = errors.New("conteúdo da impressão não pode ser vazio")

// Result descreve o resultado de uma impressão.
type Result struct {
	Printer string    `json:"printer"`
	Copies  int       `json:"copies"`
	At      time.Time `json:"at"`
	Bytes   int       `json:"bytes"`
}

// Resolver localiza a impressora a partir da configuração.
type Resolver interface {
	Resolve(ctx context.Context, cfg Config) (Printer, error)
}

// Service orquestra a impressão de conteúdo.
type Service struct {
	store    *Store
	resolver Resolver
	log      *slog.Logger
}

func NewService(store *Store, manager *Manager, log *slog.Logger) *Service {
	return NewServiceWithResolver(store, manager, log)
}

func NewServiceWithResolver(store *Store, resolver Resolver, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{store: store, resolver: resolver, log: log}
}

func (s *Service) Store() *Store { return s.store }

// Print formata e envia o conteúdo para a impressora configurada.
func (s *Service) Print(ctx context.Context, content string) (Result, error) {
	if strings.TrimSpace(content) == "" {
		return Result{}, ErrEmptyContent
	}

	cfg, err := s.store.Load()
	if err != nil {
		s.log.Error("falha ao carregar configuração de impressão", "erro", err)
		return Result{}, fmt.Errorf("carregar configuração de impressão: %w", err)
	}

	printer, err := s.resolver.Resolve(ctx, cfg)
	if err != nil {
		s.log.Error("falha ao resolver impressora", "erro", err)
		return Result{}, fmt.Errorf("resolver impressora: %w", err)
	}

	formatted := FormatContent(content, cfg)
	data, err := encodeForPrinter(printer, formatted, cfg.Encoding, cfg.FontSize)
	if err != nil {
		s.log.Error("falha ao codificar conteúdo para impressão", "printer", printer.Name(), "encoding", cfg.Encoding, "erro", err)
		return Result{}, fmt.Errorf("codificar conteúdo: %w", err)
	}
	s.log.Info("enviando impressão", "printer", printer.Name(), "encoding", cfg.Encoding, "copies", cfg.Copies, "bytes", len(data))

	if err := printer.Print(ctx, data, cfg.Copies); err != nil {
		s.log.Error("falha na impressão", "printer", printer.Name(), "erro", err)
		return Result{}, fmt.Errorf("imprimir: %w", err)
	}

	res := Result{Printer: printer.Name(), Copies: cfg.Copies, At: time.Now(), Bytes: len(data)}
	s.log.Info("impressão concluída", "printer", res.Printer, "copies", res.Copies, "bytes", res.Bytes)
	return res, nil
}

func encodeForPrinter(p Printer, content, encodingName, fontSize string) ([]byte, error) {
	switch p.(type) {
	case *WindowsPrinter, *VirtualPrinter:
		// Caminho de texto/diagnóstico: mantém UTF-8.
		return []byte(content), nil
	default:
		// CUPS raw / USB: envia bytes no code page da impressora.
		data, err := EncodeContent(content, encodingName)
		if err != nil {
			return nil, err
		}
		return append(escposFontCommand(fontSize), data...), nil
	}
}

// TestPrint envia uma página de teste.
func (s *Service) TestPrint(ctx context.Context) (Result, error) {
	content := strings.Join([]string{
		"================================",
		"BROCADOS EXTENSAO - TESTE",
		"================================",
		"Se você está lendo isto,",
		"a impressora está funcionando.",
		"",
		"Data: " + time.Now().Format("02/01/2006 15:04:05"),
		"================================",
	}, "\n")
	return s.Print(ctx, content)
}
