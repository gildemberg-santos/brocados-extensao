package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"brocados-extensao/internal/printing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

type sendCall struct {
	number  string
	message string
}

type fakeSender struct {
	connected    bool
	loggedIn     bool
	resp         whatsmeow.SendResponse
	err          error
	errByNumber  map[string]error
	respByNumber map[string]whatsmeow.SendResponse
	number       string // último destinatário
	message      string
	calls        []sendCall
}

func (f *fakeSender) Status() (bool, bool) { return f.connected, f.loggedIn }

func (f *fakeSender) Send(_ context.Context, number, message string) (whatsmeow.SendResponse, error) {
	f.number, f.message = number, message
	f.calls = append(f.calls, sendCall{number: number, message: message})
	if err, ok := f.errByNumber[number]; ok {
		return whatsmeow.SendResponse{}, err
	}
	if resp, ok := f.respByNumber[number]; ok {
		return resp, nil
	}
	return f.resp, f.err
}

func newServer(sender Sender, token string) *Server {
	return New(Config{
		Addr:      ":0",
		Path:      "/send",
		PrintPath: "/print",
		Token:     token,
		Timeout:   2 * time.Second,
	}, sender, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func request(h http.Handler, method, path, body, contentType, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSendSucesso(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true, resp: whatsmeow.SendResponse{ID: types.MessageID("ABC123")}}
	h := newServer(sender, "").Handler()

	rec := request(h, http.MethodPost, "/send",
		`{"number":"+55 (11) 99999-1234","message":"Olá!"}`, "application/json", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, corpo = %s", rec.Code, rec.Body.String())
	}
	if sender.number != "5511999991234" || sender.message != "Olá!" {
		t.Fatalf("enviado para %q com texto %q", sender.number, sender.message)
	}
	var out struct {
		OK        bool   `json:"ok"`
		MessageID string `json:"message_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.MessageID != "ABC123" {
		t.Fatalf("resposta inesperada: %+v", out)
	}
}

func TestSendAceitaFormUrlEncodedEAliases(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	h := newServer(sender, "").Handler()

	rec := request(h, http.MethodPost, "/send",
		"phone=5511999991234&text=Teste", "application/x-www-form-urlencoded", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, corpo = %s", rec.Code, rec.Body.String())
	}
	if sender.number != "5511999991234" || sender.message != "Teste" {
		t.Fatalf("enviado para %q com texto %q", sender.number, sender.message)
	}
}

func TestSendValidacoes(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	h := newServer(sender, "").Handler()

	cases := []struct {
		name string
		body string
	}{
		{"número inválido", `{"number":"123","message":"oi"}`},
		{"mensagem vazia", `{"number":"5511999991234","message":"  "}`},
		{"json inválido", `{`},
		{"corpo vazio", ``},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := request(h, http.MethodPost, "/send", tc.body, "application/json", "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, esperado 400; corpo = %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestSendSemConexao(t *testing.T) {
	h := newServer(&fakeSender{connected: false, loggedIn: false}, "").Handler()
	rec := request(h, http.MethodPost, "/send", `{"number":"5511999991234","message":"oi"}`, "application/json", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, esperado 503; corpo = %s", rec.Code, rec.Body.String())
	}
}

func TestSendAutenticacao(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	h := newServer(sender, "segredo123").Handler()
	body := `{"number":"5511999991234","message":"oi"}`

	if rec := request(h, http.MethodPost, "/send", body, "application/json", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token: status = %d, esperado 401", rec.Code)
	}
	if rec := request(h, http.MethodPost, "/send", body, "application/json", "Bearer segredo123"); rec.Code != http.StatusOK {
		t.Fatalf("com token: status = %d, esperado 200", rec.Code)
	}

	req := httptest.NewRequest(http.MethodPost, "/send", strings.NewReader(body))
	req.Header.Set("X-API-Key", "segredo123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("com X-API-Key: status = %d, esperado 200", rec.Code)
	}
}

func TestMetodoERota(t *testing.T) {
	h := newServer(&fakeSender{}, "").Handler()
	if rec := request(h, http.MethodGet, "/send", "", "", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /send: status = %d, esperado 405", rec.Code)
	}
	if rec := request(h, http.MethodGet, "/outra", "", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /outra: status = %d, esperado 404", rec.Code)
	}
}

func TestMapeamentoDeErrosDoEnvio(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"desconectado", whatsmeow.ErrNotConnected, http.StatusServiceUnavailable},
		{"sem sessão", whatsmeow.ErrNotLoggedIn, http.StatusServiceUnavailable},
		{"timeout do whatsmeow", whatsmeow.ErrMessageTimedOut, http.StatusGatewayTimeout},
		{"falha genérica", errors.New("erro do servidor"), http.StatusBadGateway},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newServer(&fakeSender{connected: true, loggedIn: true, err: tc.err}, "").Handler()
			rec := request(h, http.MethodPost, "/send", `{"number":"5511999991234","message":"oi"}`, "application/json", "")
			if rec.Code != tc.want {
				t.Fatalf("status = %d, esperado %d; corpo = %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestSendComStoreNumber(t *testing.T) {
	sender := &fakeSender{
		connected: true,
		loggedIn:  true,
		respByNumber: map[string]whatsmeow.SendResponse{
			"5511999991234": {ID: types.MessageID("ID-CLIENTE")},
			"5511888888888": {ID: types.MessageID("ID-LOJA")},
		},
	}
	h := newServer(sender, "").Handler()

	rec := request(h, http.MethodPost, "/send",
		`{"number":"+55 11 99999-1234","storeNumber":"+55 (11) 88888-8888","message":"Olá!"}`,
		"application/json", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, corpo = %s", rec.Code, rec.Body.String())
	}
	if len(sender.calls) != 2 {
		t.Fatalf("esperados 2 envios, obtidos %d: %+v", len(sender.calls), sender.calls)
	}
	if sender.calls[0].number != "5511999991234" || sender.calls[1].number != "5511888888888" {
		t.Fatalf("destinatários = %+v", sender.calls)
	}
	if sender.calls[0].message != "Olá!" || sender.calls[1].message != "Olá!" {
		t.Fatalf("mensagens divergentes: %+v", sender.calls)
	}

	var out struct {
		OK        bool   `json:"ok"`
		MessageID string `json:"message_id"`
		Store     *struct {
			To        string `json:"to"`
			MessageID string `json:"message_id"`
		} `json:"store"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.MessageID != "ID-CLIENTE" || out.Store == nil {
		t.Fatalf("resposta inesperada: %+v", out)
	}
	if out.Store.To != "5511888888888" || out.Store.MessageID != "ID-LOJA" {
		t.Fatalf("store inesperado: %+v", out.Store)
	}
}

func TestStoreNumberInvalido(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	h := newServer(sender, "").Handler()
	rec := request(h, http.MethodPost, "/send",
		`{"number":"5511999991234","storeNumber":"123","message":"oi"}`, "application/json", "")

	if rec.Code != http.StatusBadRequest || len(sender.calls) != 0 {
		t.Fatalf("status = %d, envios = %d, corpo = %s", rec.Code, len(sender.calls), rec.Body.String())
	}
}

func TestFalhaNoEnvioDaLoja(t *testing.T) {
	sender := &fakeSender{
		connected: true,
		loggedIn:  true,
		resp:      whatsmeow.SendResponse{ID: types.MessageID("ID-CLIENTE")},
		errByNumber: map[string]error{
			"5511888888888": whatsmeow.ErrMessageTimedOut,
		},
	}
	h := newServer(sender, "").Handler()
	rec := request(h, http.MethodPost, "/send",
		`{"number":"5511999991234","storeNumber":"5511888888888","message":"oi"}`, "application/json", "")

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, esperado 504; corpo = %s", rec.Code, rec.Body.String())
	}
	if len(sender.calls) != 2 {
		t.Fatalf("esperados 2 envios, obtidos %d", len(sender.calls))
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["message_id"] != "ID-CLIENTE" || out["store_number"] != "5511888888888" {
		t.Fatalf("resposta parcial incorreta: %+v", out)
	}
}

func TestStoreNumberIgualAoNumberEnviaUmaVez(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true, resp: whatsmeow.SendResponse{ID: types.MessageID("UNICO")}}
	h := newServer(sender, "").Handler()
	rec := request(h, http.MethodPost, "/send",
		`{"number":"5511999991234","storeNumber":"5511999991234","message":"oi"}`, "application/json", "")

	if rec.Code != http.StatusOK || len(sender.calls) != 1 {
		t.Fatalf("status = %d, envios = %d", rec.Code, len(sender.calls))
	}
	if !strings.Contains(rec.Body.String(), `"store"`) {
		t.Fatalf("resposta deveria incluir store: %s", rec.Body.String())
	}
}

func TestStoreNumberViaFormulario(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	h := newServer(sender, "").Handler()
	rec := request(h, http.MethodPost, "/send",
		"number=5511999991234&storeNumber=5511888888888&message=Teste", "application/x-www-form-urlencoded", "")

	if rec.Code != http.StatusOK || len(sender.calls) != 2 {
		t.Fatalf("status = %d, envios = %d, corpo = %s", rec.Code, len(sender.calls), rec.Body.String())
	}
}

func TestJSONComConteudoExtra(t *testing.T) {
	h := newServer(&fakeSender{connected: true, loggedIn: true}, "").Handler()
	rec := request(h, http.MethodPost, "/send",
		`{"number":"5511999991234","message":"oi"} {"extra":1}`, "application/json", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperado 400; corpo = %s", rec.Code, rec.Body.String())
	}
}

func TestHealth(t *testing.T) {
	h := newServer(&fakeSender{connected: true, loggedIn: true}, "").Handler()
	if rec := request(h, http.MethodGet, "/health", "", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", rec.Code)
	}

	h = newServer(&fakeSender{}, "").Handler()
	if rec := request(h, http.MethodGet, "/health", "", "", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, esperado 503", rec.Code)
	}
}

type fakePrinter struct {
	result  printing.Result
	err     error
	content string
}

func (f *fakePrinter) Print(_ context.Context, content string) (printing.Result, error) {
	f.content = content
	return f.result, f.err
}

func TestPrintSucesso(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	srv := newServer(sender, "")
	srv.SetPrinter(&fakePrinter{result: printing.Result{Printer: "virtual", Copies: 1}})
	h := srv.Handler()

	rec := request(h, http.MethodPost, "/print", `{"content":"Pedido #123\nTotal: R$ 59,90"}`, "application/json", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["ok"] != true || out["printer"] != "virtual" {
		t.Fatalf("resposta = %+v", out)
	}
}

func TestPrintValidacao(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	srv := newServer(sender, "")
	srv.SetPrinter(&fakePrinter{result: printing.Result{Printer: "virtual", Copies: 1}})
	h := srv.Handler()

	rec := request(h, http.MethodPost, "/print", `{"content":"   "}`, "application/json", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}

func TestPrintSemServico(t *testing.T) {
	sender := &fakeSender{connected: true, loggedIn: true}
	h := newServer(sender, "").Handler() // sem SetPrinter
	rec := request(h, http.MethodPost, "/print", `{"content":"x"}`, "application/json", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}
