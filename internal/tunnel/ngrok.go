package tunnel

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strings"

	ngrok "golang.ngrok.com/ngrok/v2"
)

// Config define as opções do túnel ngrok.
type Config struct {
	Authtoken string
	URL       string
	Addr      string // endereço local do servidor (host:port)
}

// Tunnel representa um túnel ngrok ativo.
type Tunnel struct {
	agent   ngrok.Agent
	forward ngrok.EndpointForwarder
	log     *slog.Logger
}

// Start inicia um túnel ngrok encaminhando para o endereço local configurado.
// Retorna erro se a configuração for inválida ou se o ngrok não conectar.
func Start(ctx context.Context, cfg Config, log *slog.Logger) (*Tunnel, error) {
	if strings.TrimSpace(cfg.URL) == "" {
		return nil, fmt.Errorf("ngrok url vazia")
	}
	if strings.TrimSpace(cfg.Authtoken) == "" {
		return nil, fmt.Errorf("ngrok authtoken vazio")
	}
	upstream, err := UpstreamURL(cfg.Addr)
	if err != nil {
		return nil, err
	}
	endpointURL := NormalizeEndpointURL(cfg.URL)

	agent, err := ngrok.NewAgent(
		ngrok.WithAuthtoken(cfg.Authtoken),
		ngrok.WithEventHandler(eventLogger(log)),
	)
	if err != nil {
		return nil, fmt.Errorf("criar agente ngrok: %w", err)
	}

	// O contexto controla a sessão e o ciclo de vida do túnel; ele deve viver
	// até o shutdown (cancelar depois do Connect derruba a sessão).
	if err := agent.Connect(ctx); err != nil {
		_ = agent.Disconnect()
		return nil, fmt.Errorf("conectar agente ngrok: %w", err)
	}

	fwd, err := agent.Forward(ctx, ngrok.WithUpstream(upstream), ngrok.WithURL(endpointURL))
	if err != nil {
		_ = agent.Disconnect()
		return nil, fmt.Errorf("iniciar túnel ngrok: %w", err)
	}

	log.Info("túnel ngrok ativo", "url", fwd.URL().String(), "upstream", upstream)
	return &Tunnel{agent: agent, forward: fwd, log: log}, nil
}

func eventLogger(log *slog.Logger) func(ngrok.Event) {
	return func(evt ngrok.Event) {
		switch evt.EventType() {
		case ngrok.EventTypeAgentConnectSucceeded:
			log.Info("ngrok conectado")
		case ngrok.EventTypeAgentDisconnected:
			log.Warn("ngrok desconectado")
		case ngrok.EventTypeAgentHeartbeatReceived:
			log.Debug("ngrok heartbeat")
		}
	}
}

// URL retorna a URL pública do túnel.
func (t *Tunnel) URL() string {
	if t == nil || t.forward == nil {
		return ""
	}
	return t.forward.URL().String()
}

// Close encerra o túnel e desconecta o agente.
func (t *Tunnel) Close() error {
	if t == nil {
		return nil
	}
	var firstErr error
	if t.forward != nil {
		if err := t.forward.Close(); err != nil {
			firstErr = fmt.Errorf("fechar forward ngrok: %w", err)
		}
	}
	if t.agent != nil {
		if err := t.agent.Disconnect(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("desconectar agente ngrok: %w", err)
		}
	}
	if firstErr == nil {
		t.log.Info("túnel ngrok encerrado")
	}
	return firstErr
}

// UpstreamURL monta a URL local de upstream a partir do endereço de escuta.
func UpstreamURL(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", fmt.Errorf("endereço local vazio para ngrok upstream")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("endereço local inválido para ngrok upstream %q: %w", addr, err)
	}
	if host == "" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port), nil
}

// NormalizeEndpointURL normaliza a URL/domínio do endpoint ngrok.
// Aceita domínio puro ou URL completa (https://...) e devolve o domínio.
func NormalizeEndpointURL(raw string) string {
	u := strings.TrimSpace(raw)
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	u = strings.TrimRight(u, "/")
	return u
}
