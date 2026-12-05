// Package config carrega as opções da aplicação via flags de linha de comando,
// com fallback para variáveis de ambiente.
package config

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// Config contém todas as opções necessárias para executar a extensão.
type Config struct {
	Addr              string        // Endereço de escuta do servidor HTTP (ex: ":8080")
	DBPath            string        // Arquivo SQLite onde a sessão do WhatsApp é persistida
	Path              string        // Rota que recebe os webhooks de WhatsApp
	PrintPath         string        // Rota que recebe os webhooks de impressão
	PrinterConfigPath string        // Arquivo JSON com configuração da impressora
	Token             string        // Token opcional de autenticação Bearer/X-API-Key
	LogLevel          string        // debug, info, warn ou error
	SendTimeout       time.Duration // Timeout para aguardar a confirmação do envio
	NgrokURL          string        // URL/domínio reservado do ngrok (vazio desabilita)
	NgrokAuthtoken    string        // Token do ngrok (preferir env; nunca logar)
}

// Load interpreta os argumentos (normalmente os.Args[1:]) e retorna a configuração.
func Load(args []string) (Config, error) {
	var cfg Config

	fs := flag.NewFlagSet("brocados-extensao", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	fs.StringVar(&cfg.Addr, "addr", envOr("127.0.0.1:8080", "BROCADOS_EXTENSAO_ADDR", "BROCADOS_WHATSAPP_ADDR", "WHATSAPP_WEBHOOK_ADDR"), "endereço de escuta HTTP (padrão 127.0.0.1:8080)")
	fs.StringVar(&cfg.DBPath, "db", envOr("./session.db", "BROCADOS_EXTENSAO_DB", "BROCADOS_WHATSAPP_DB", "WHATSAPP_WEBHOOK_DB"), "arquivo da sessão SQLite")
	fs.StringVar(&cfg.Path, "path", envOr("/send", "BROCADOS_EXTENSAO_PATH", "BROCADOS_WHATSAPP_PATH", "WHATSAPP_WEBHOOK_PATH"), "rota do webhook de WhatsApp")
	fs.StringVar(&cfg.PrintPath, "print-path", envOr("/print", "BROCADOS_EXTENSAO_PRINT_PATH"), "rota do webhook de impressão")
	fs.StringVar(&cfg.PrinterConfigPath, "printer-config", envOr("./printer.json", "BROCADOS_EXTENSAO_PRINTER_CONFIG"), "arquivo JSON da configuração de impressora")
	fs.StringVar(&cfg.Token, "token", envOr("", "BROCADOS_EXTENSAO_TOKEN", "BROCADOS_WHATSAPP_TOKEN", "WHATSAPP_WEBHOOK_TOKEN"), "token opcional para autenticar o webhook")
	fs.StringVar(&cfg.LogLevel, "log-level", envOr("info", "BROCADOS_EXTENSAO_LOG", "BROCADOS_WHATSAPP_LOG", "WHATSAPP_WEBHOOK_LOG"), "nível de log: debug, info, warn ou error")
	fs.DurationVar(&cfg.SendTimeout, "send-timeout", envDurationOr(20*time.Second, "BROCADOS_EXTENSAO_SEND_TIMEOUT", "BROCADOS_WHATSAPP_SEND_TIMEOUT", "WHATSAPP_WEBHOOK_SEND_TIMEOUT"), "timeout do envio")
	fs.StringVar(&cfg.NgrokURL, "ngrok-url", envOr("", "BROCADOS_EXTENSAO_NGROK_URL"), "URL/domínio reservado do ngrok (vazio desabilita)")
	fs.StringVar(&cfg.NgrokAuthtoken, "ngrok-authtoken", envOr("", "BROCADOS_EXTENSAO_NGROK_AUTHTOKEN", "NGROK_AUTHTOKEN"), "token do ngrok (preferir env NGROK_AUTHTOKEN)")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("argumento inesperado: %q", fs.Arg(0))
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return fmt.Errorf("-addr não pode ser vazio")
	}
	if strings.TrimSpace(c.DBPath) == "" {
		return fmt.Errorf("-db não pode ser vazio")
	}
	if !strings.HasPrefix(c.Path, "/") {
		return fmt.Errorf("-path deve começar com / (recebido %q)", c.Path)
	}
	if !strings.HasPrefix(c.PrintPath, "/") {
		return fmt.Errorf("-print-path deve começar com / (recebido %q)", c.PrintPath)
	}
	if c.PrintPath == c.Path {
		return fmt.Errorf("-print-path não pode ser igual a -path (%q)", c.Path)
	}
	if strings.TrimSpace(c.PrinterConfigPath) == "" {
		return fmt.Errorf("-printer-config não pode ser vazio")
	}
	switch strings.ToLower(c.LogLevel) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("nível de log inválido %q (use debug, info, warn ou error)", c.LogLevel)
	}
	if c.SendTimeout <= 0 {
		return fmt.Errorf("-send-timeout deve ser maior que zero")
	}
	if strings.TrimSpace(c.NgrokURL) != "" && strings.TrimSpace(c.NgrokAuthtoken) == "" {
		return fmt.Errorf("-ngrok-url definido, mas token do ngrok ausente: defina BROCADOS_EXTENSAO_NGROK_AUTHTOKEN ou NGROK_AUTHTOKEN")
	}
	if strings.TrimSpace(c.NgrokURL) != "" && c.Token == "" {
		return fmt.Errorf("recusando expor webhook via ngrok sem autenticação: defina -token (ou BROCADOS_EXTENSAO_TOKEN)")
	}
	if c.Token == "" && !isLoopback(c.Addr) {
		return fmt.Errorf("recusando expor o webhook sem autenticação em %q: defina -token (ou BROCADOS_EXTENSAO_TOKEN) ou use um endereço loopback", c.Addr)
	}
	return nil
}

// isLoopback considera apenas endereços explicitamente locais como seguros.
// ":8080" e "0.0.0.0:8080" escutam em todas as interfaces e não são loopback.
func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func envOr(fallback string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return fallback
}

func envDurationOr(fallback time.Duration, keys ...string) time.Duration {
	for _, k := range keys {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		d, err := time.ParseDuration(v)
		if err != nil {
			return fallback
		}
		return d
	}
	return fallback
}
