package config

import (
	"strings"
	"testing"
	"time"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"BROCADOS_EXTENSAO_ADDR",
		"BROCADOS_EXTENSAO_DB",
		"BROCADOS_EXTENSAO_PATH",
		"BROCADOS_EXTENSAO_TOKEN",
		"BROCADOS_EXTENSAO_LOG",
		"BROCADOS_EXTENSAO_SEND_TIMEOUT",
		"BROCADOS_EXTENSAO_PRINT_PATH",
		"BROCADOS_EXTENSAO_PRINTER_CONFIG",
		"BROCADOS_EXTENSAO_NGROK_URL",
		"BROCADOS_EXTENSAO_NGROK_AUTHTOKEN",
		"NGROK_AUTHTOKEN",
		"BROCADOS_WHATSAPP_ADDR",
		"BROCADOS_WHATSAPP_DB",
		"BROCADOS_WHATSAPP_PATH",
		"BROCADOS_WHATSAPP_TOKEN",
		"BROCADOS_WHATSAPP_LOG",
		"BROCADOS_WHATSAPP_SEND_TIMEOUT",
		"WHATSAPP_WEBHOOK_ADDR",
		"WHATSAPP_WEBHOOK_DB",
		"WHATSAPP_WEBHOOK_PATH",
		"WHATSAPP_WEBHOOK_TOKEN",
		"WHATSAPP_WEBHOOK_LOG",
		"WHATSAPP_WEBHOOK_SEND_TIMEOUT",
	} {
		t.Setenv(key, "")
	}
}

func TestDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:8080" || cfg.DBPath != "./session.db" || cfg.Path != "/send" {
		t.Fatalf("defaults inesperados: %+v", cfg)
	}
	if cfg.PrintPath != "/print" || cfg.PrinterConfigPath != "./printer.json" {
		t.Fatalf("defaults de impressão inesperados: %+v", cfg)
	}
	if cfg.LogLevel != "info" || cfg.SendTimeout != 20*time.Second || cfg.Token != "" {
		t.Fatalf("defaults inesperados: %+v", cfg)
	}
	if cfg.NgrokURL != "" || cfg.NgrokAuthtoken != "" {
		t.Fatalf("ngrok deve vir desabilitado por padrão: %+v", cfg)
	}
}

func TestEnvEFlags(t *testing.T) {
	clearEnv(t)
	t.Setenv("BROCADOS_EXTENSAO_ADDR", "127.0.0.1:9000")
	t.Setenv("BROCADOS_EXTENSAO_TOKEN", "do-env")
	t.Setenv("BROCADOS_EXTENSAO_SEND_TIMEOUT", "7s")

	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:9000" || cfg.Token != "do-env" || cfg.SendTimeout != 7*time.Second {
		t.Fatalf("env não aplicado: %+v", cfg)
	}

	cfg, err = Load([]string{"-token", "da-flag", "-send-timeout", "3s"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "da-flag" || cfg.SendTimeout != 3*time.Second {
		t.Fatalf("flag não sobrepôs env: %+v", cfg)
	}
}

func TestEnvLegado(t *testing.T) {
	clearEnv(t)
	t.Setenv("WHATSAPP_WEBHOOK_ADDR", "127.0.0.1:9090")
	t.Setenv("WHATSAPP_WEBHOOK_TOKEN", "legado")
	t.Setenv("WHATSAPP_WEBHOOK_SEND_TIMEOUT", "9s")

	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:9090" || cfg.Token != "legado" || cfg.SendTimeout != 9*time.Second {
		t.Fatalf("env legado não aplicado: %+v", cfg)
	}
}

func TestEnvNovoPrecedeLegado(t *testing.T) {
	clearEnv(t)
	t.Setenv("WHATSAPP_WEBHOOK_TOKEN", "legado")
	t.Setenv("BROCADOS_WHATSAPP_TOKEN", "intermediario")
	t.Setenv("BROCADOS_EXTENSAO_TOKEN", "novo")

	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "novo" {
		t.Fatalf("token = %q, esperado novo", cfg.Token)
	}
}

func TestValidacoes(t *testing.T) {
	clearEnv(t)

	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"path inválido", []string{"-path", "send"}, "-path deve começar com /"},
		{"log inválido", []string{"-log-level", "trace"}, "nível de log inválido"},
		{"timeout zero", []string{"-send-timeout", "0s"}, "-send-timeout deve ser maior que zero"},
		{"argumento extra", []string{"extra"}, "argumento inesperado"},
		{"sem token em todas as interfaces", []string{"-addr", ":8080"}, "recusando expor o webhook sem autenticação"},
		{"sem token em 0.0.0.0", []string{"-addr", "0.0.0.0:8080"}, "recusando expor o webhook sem autenticação"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("erro = %v, esperado conter %q", err, tc.wantErr)
			}
		})
	}

	ok := [][]string{
		{"-addr", ":8080", "-token", "segredo"},
		{"-addr", "localhost:8080"},
		{"-addr", "127.0.0.1:8080"},
		{"-addr", "[::1]:8080"},
	}
	for _, args := range ok {
		if _, err := Load(args); err != nil {
			t.Fatalf("Load(%v) falhou: %v", args, err)
		}
	}
}

func TestEnvDurationInvalidoUsaPadrao(t *testing.T) {
	clearEnv(t)
	t.Setenv("BROCADOS_EXTENSAO_SEND_TIMEOUT", "não-é-duração")
	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SendTimeout != 20*time.Second {
		t.Fatalf("timeout = %v, esperado 20s", cfg.SendTimeout)
	}
}

func TestNgrokConfig(t *testing.T) {
	clearEnv(t)

	t.Run("url sem authtoken falha", func(t *testing.T) {
		clearEnv(t)
		_, err := Load([]string{"-ngrok-url", "https://example.ngrok-free.dev", "-token", "segredo"})
		if err == nil || !strings.Contains(err.Error(), "token do ngrok ausente") {
			t.Fatalf("erro = %v, esperado token do ngrok ausente", err)
		}
	})

	t.Run("url sem token do webhook falha", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("NGROK_AUTHTOKEN", "ngrok-token")
		_, err := Load([]string{"-ngrok-url", "https://example.ngrok-free.dev"})
		if err == nil || !strings.Contains(err.Error(), "recusando expor webhook via ngrok sem autenticação") {
			t.Fatalf("erro = %v, esperado erro de autenticação do webhook", err)
		}
	})

	t.Run("config completa por env", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("BROCADOS_EXTENSAO_NGROK_URL", "https://example.ngrok-free.dev")
		t.Setenv("NGROK_AUTHTOKEN", "ngrok-token")
		t.Setenv("BROCADOS_EXTENSAO_TOKEN", "segredo")
		cfg, err := Load(nil)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.NgrokURL != "https://example.ngrok-free.dev" || cfg.NgrokAuthtoken != "ngrok-token" {
			t.Fatalf("ngrok config inesperada: %+v", cfg)
		}
	})

	t.Run("authtoken especifico precede NGROK_AUTHTOKEN", func(t *testing.T) {
		clearEnv(t)
		t.Setenv("NGROK_AUTHTOKEN", "generico")
		t.Setenv("BROCADOS_EXTENSAO_NGROK_AUTHTOKEN", "especifico")
		t.Setenv("BROCADOS_EXTENSAO_NGROK_URL", "https://example.ngrok-free.dev")
		t.Setenv("BROCADOS_EXTENSAO_TOKEN", "segredo")
		cfg, err := Load(nil)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.NgrokAuthtoken != "especifico" {
			t.Fatalf("authtoken = %q, esperado especifico", cfg.NgrokAuthtoken)
		}
	})
}
