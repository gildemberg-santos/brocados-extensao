// Package webhook expõe a API HTTP que recebe os pedidos de envio.
package webhook

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"brocados-extensao/internal/phone"
	"brocados-extensao/internal/printing"
	"brocados-extensao/internal/whatsapp"

	"go.mau.fi/whatsmeow"
)

const maxBodyBytes = 1 << 20 // 1 MiB
const maxMessageRunes = 4096

// Sender é a parte do cliente WhatsApp usada pelo servidor HTTP.
// A interface permite testar o handler sem abrir conexão com o WhatsApp.
type Sender interface {
	Send(ctx context.Context, number, message string) (whatsmeow.SendResponse, error)
	Status() (connected, loggedIn bool)
}

// PrintService é a parte do serviço de impressão usada pelo servidor HTTP.
type PrintService interface {
	Print(ctx context.Context, content string) (printing.Result, error)
}

// Config contém as opções do servidor HTTP.
type Config struct {
	Addr      string
	Path      string
	PrintPath string
	Token     string
	Timeout   time.Duration
}

// Server é o servidor de webhooks.
type Server struct {
	cfg     Config
	sender  Sender
	printer PrintService
	log     *slog.Logger
	http    *http.Server
}

// New cria o servidor com as rotas já registradas.
func New(cfg Config, sender Sender, log *slog.Logger) *Server {
	s := &Server{cfg: cfg, sender: sender, log: log}
	s.http = &http.Server{
		Addr:              cfg.Addr,
		Handler:           s.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      cfg.Timeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return s
}

// SetPrinter registra o serviço de impressão (rota POST PrintPath).
func (s *Server) SetPrinter(p PrintService) {
	s.printer = p
	s.http.Handler = s.routes()
}

// ListenAndServe inicia a escuta HTTP (bloqueante).
func (s *Server) ListenAndServe() error {
	return s.http.ListenAndServe()
}

// Shutdown encerra o servidor aguardando as requisições em andamento.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

// Handler devolve o http.Handler (útil em testes e para embutir o servidor).
func (s *Server) Handler() http.Handler {
	return s.http.Handler
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST "+s.cfg.Path, s.handleSend)
	if s.cfg.PrintPath != "" {
		mux.HandleFunc("POST "+s.cfg.PrintPath, s.handlePrint)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case s.cfg.Path, s.cfg.PrintPath:
			if r.URL.Path == s.cfg.PrintPath && s.cfg.PrintPath == "" {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "rota não encontrada"})
				return
			}
			w.Header().Set("Allow", http.MethodPost)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "método não permitido"})
			return
		case "/health":
			w.Header().Set("Allow", http.MethodGet)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "método não permitido"})
			return
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "rota não encontrada"})
			return
		}
	})
	return mux
}

type printRequest struct {
	Content string `json:"content"`
	Text    string `json:"text"`
}

func (s *Server) handlePrint(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "não autorizado"})
		return
	}
	if s.printer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "serviço de impressão não configurado"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req printRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON inválido: " + err.Error()})
		return
	}
	// rejeita corpo com múltiplos objetos
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "corpo JSON deve conter apenas um objeto"})
		return
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		content = strings.TrimSpace(req.Text)
	}
	if content == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "content não pode ser vazio"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.Timeout)
	defer cancel()

	res, err := s.printer.Print(ctx, content)
	if err != nil {
		s.log.Error("falha ao imprimir", "erro", err)
		status := http.StatusBadGateway
		if errors.Is(err, printing.ErrEmptyContent) {
			status = http.StatusBadRequest
		} else if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		writeJSON(w, status, map[string]any{"error": "falha ao imprimir", "detail": err.Error()})
		return
	}

	s.log.Info("impressão enviada", "printer", res.Printer, "copies", res.Copies, "bytes", res.Bytes)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"printer": res.Printer,
		"copies":  res.Copies,
		"bytes":   res.Bytes,
		"at":      res.At,
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	connected, loggedIn := s.sender.Status()
	status := http.StatusOK
	state := "ok"
	if !connected || !loggedIn {
		status = http.StatusServiceUnavailable
		state = "indisponível"
	}
	writeJSON(w, status, map[string]any{
		"status":    state,
		"connected": connected,
		"logged_in": loggedIn,
	})
}

type sendRequest struct {
	Number      string `json:"number"`
	Phone       string `json:"phone"`
	To          string `json:"to"`
	StoreNumber string `json:"storeNumber"`
	StorePhone  string `json:"store_phone"`
	Message     string `json:"message"`
	Text        string `json:"text"`
}

// sendResult descreve o resultado de um dos destinatários.
type sendResult struct {
	To        string    `json:"to"`
	MessageID string    `json:"message_id"`
	Timestamp time.Time `json:"timestamp"`
}

func (s *Server) handleSend(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "não autorizado"})
		return
	}

	req, err := decodeRequest(w, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	number := firstNonEmpty(req.Number, req.Phone, req.To)
	number, err = phone.Normalize(number)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	storeRaw := firstNonEmpty(req.StoreNumber, req.StorePhone)
	var storeNumber string
	if storeRaw != "" {
		storeNumber, err = phone.Normalize(storeRaw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "storeNumber inválido: " + err.Error()})
			return
		}
	}

	text := strings.TrimSpace(firstNonEmpty(req.Message, req.Text))
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "mensagem não pode ser vazia"})
		return
	}
	if len([]rune(text)) > maxMessageRunes {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": fmt.Sprintf("mensagem muito longa (máximo %d caracteres)", maxMessageRunes),
		})
		return
	}

	if connected, loggedIn := s.sender.Status(); !connected || !loggedIn {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"error":     "WhatsApp indisponível no momento",
			"connected": connected,
			"logged_in": loggedIn,
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.Timeout)
	defer cancel()

	resp, err := s.sender.Send(ctx, number, text)
	if err != nil {
		s.log.Error("falha ao enviar mensagem", "para", number, "erro", err)
		writeJSON(w, sendErrorStatus(err, ctx), map[string]any{
			"error":  "falha ao enviar mensagem ao destinatário",
			"detail": err.Error(),
		})
		return
	}

	s.log.Info("mensagem enviada", "para", number, "id", resp.ID)
	out := map[string]any{
		"ok":         true,
		"to":         number,
		"message_id": resp.ID,
		"timestamp":  resp.Timestamp,
	}

	if storeNumber == "" {
		writeJSON(w, http.StatusOK, out)
		return
	}

	// Evita entregar duas mensagens iguais quando os números são o mesmo.
	if storeNumber == number {
		s.log.Info("storeNumber igual a number; enviado apenas uma vez", "numero", number)
		out["store"] = sendResult{To: storeNumber, MessageID: resp.ID, Timestamp: resp.Timestamp}
		writeJSON(w, http.StatusOK, out)
		return
	}

	storeResp, err := s.sender.Send(ctx, storeNumber, text)
	if err != nil {
		s.log.Error("falha ao enviar mensagem para a loja", "para", storeNumber, "erro", err)
		out["ok"] = false
		out["error"] = "falha ao enviar mensagem para a loja"
		out["detail"] = err.Error()
		out["store_number"] = storeNumber
		writeJSON(w, sendErrorStatus(err, ctx), out)
		return
	}

	s.log.Info("mensagem enviada para a loja", "para", storeNumber, "id", storeResp.ID)
	out["store"] = sendResult{To: storeNumber, MessageID: storeResp.ID, Timestamp: storeResp.Timestamp}
	writeJSON(w, http.StatusOK, out)
}

// sendErrorStatus é a única fonte de mapeamento de erros de envio para HTTP.
func sendErrorStatus(err error, ctx context.Context) int {
	switch {
	case errors.Is(err, whatsapp.ErrNotReady),
		errors.Is(err, whatsmeow.ErrNotConnected),
		errors.Is(err, whatsmeow.ErrNotLoggedIn):
		return http.StatusServiceUnavailable
	case errors.Is(err, whatsmeow.ErrMessageTimedOut),
		errors.Is(ctx.Err(), context.DeadlineExceeded):
		return http.StatusGatewayTimeout
	default:
		return http.StatusBadGateway
	}
}

func decodeRequest(w http.ResponseWriter, r *http.Request) (sendRequest, error) {
	var req sendRequest
	contentType := r.Header.Get("Content-Type")
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		if err := r.ParseForm(); err != nil {
			return req, fmt.Errorf("formulário inválido: %w", err)
		}
		req.Number = r.PostForm.Get("number")
		req.Phone = r.PostForm.Get("phone")
		req.To = r.PostForm.Get("to")
		req.StoreNumber = r.PostForm.Get("storeNumber")
		req.StorePhone = r.PostForm.Get("store_phone")
		req.Message = r.PostForm.Get("message")
		req.Text = r.PostForm.Get("text")
		return req, nil
	}

	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		if err == io.EOF {
			return req, fmt.Errorf("corpo da requisição vazio")
		}
		return req, fmt.Errorf("JSON inválido: %w", err)
	}
	// Rejeita lixo depois do primeiro objeto (ex.: dois JSONs colados).
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return req, fmt.Errorf("JSON inválido: corpo contém mais de um objeto")
		}
		return req, fmt.Errorf("JSON inválido: %w", err)
	}
	return req, nil
}

func (s *Server) authorized(r *http.Request) bool {
	if s.cfg.Token == "" {
		return true
	}

	got := r.Header.Get("Authorization")
	if strings.HasPrefix(got, "Bearer ") {
		got = strings.TrimSpace(strings.TrimPrefix(got, "Bearer "))
	}
	if got == "" {
		got = r.Header.Get("X-API-Key")
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.Token)) == 1
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
