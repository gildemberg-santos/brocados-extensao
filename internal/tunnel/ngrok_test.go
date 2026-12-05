package tunnel

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestUpstreamURL(t *testing.T) {
	cases := []struct {
		name    string
		addr    string
		want    string
		wantErr string
	}{
		{name: "host e porta", addr: "127.0.0.1:18177", want: "http://127.0.0.1:18177"},
		{name: "porta em todas interfaces usa loopback", addr: ":8080", want: "http://127.0.0.1:8080"},
		{name: "localhost", addr: "localhost:9090", want: "http://localhost:9090"},
		{name: "ipv6 loopback", addr: "[::1]:8080", want: "http://[::1]:8080"},
		{name: "vazio", addr: "", wantErr: "endereço local vazio"},
		{name: "invalido", addr: "sem-porta", wantErr: "endereço local inválido"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := UpstreamURL(tc.addr)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("erro = %v, esperado conter %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStartValidacao(t *testing.T) {
	ctx := context.Background()
	log := testLogger()

	_, err := Start(ctx, Config{Authtoken: "tok", Addr: "127.0.0.1:8080"}, log)
	if err == nil || !strings.Contains(err.Error(), "ngrok url vazia") {
		t.Fatalf("erro = %v, esperado url vazia", err)
	}

	_, err = Start(ctx, Config{URL: "https://example.ngrok-free.dev", Addr: "127.0.0.1:8080"}, log)
	if err == nil || !strings.Contains(err.Error(), "ngrok authtoken vazio") {
		t.Fatalf("erro = %v, esperado authtoken vazio", err)
	}

	_, err = Start(ctx, Config{URL: "https://example.ngrok-free.dev", Authtoken: "tok", Addr: "invalido"}, log)
	if err == nil || !strings.Contains(err.Error(), "endereço local inválido") {
		t.Fatalf("erro = %v, esperado endereço inválido", err)
	}
}

func TestTunnelCloseNil(t *testing.T) {
	var tun *Tunnel
	if err := tun.Close(); err != nil {
		t.Fatalf("Close nil tunnel: %v", err)
	}
	if got := tun.URL(); got != "" {
		t.Fatalf("URL nil tunnel = %q", got)
	}
}

func TestNormalizeEndpointURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: "https://overhelpful-readily-lynell.ngrok-free.dev", want: "overhelpful-readily-lynell.ngrok-free.dev"},
		{in: "http://overhelpful-readily-lynell.ngrok-free.dev/", want: "overhelpful-readily-lynell.ngrok-free.dev"},
		{in: "overhelpful-readily-lynell.ngrok-free.dev", want: "overhelpful-readily-lynell.ngrok-free.dev"},
		{in: "  https://example.ngrok.app/  ", want: "example.ngrok.app"},
		{in: "   ", want: ""},
	}
	for _, tc := range cases {
		if got := NormalizeEndpointURL(tc.in); got != tc.want {
			t.Fatalf("NormalizeEndpointURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
