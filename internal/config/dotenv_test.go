package config

import (
	"os"
	"path/filepath"
	"testing"
)

const dotEnvTestKey = "BROCADOS_EXTENSAO_TESTE_DOTENV"

func writeEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
}

func TestLoadEnvFile(t *testing.T) {
	t.Run("arquivo ausente é ignorado", func(t *testing.T) {
		t.Setenv(dotEnvTestKey, "original")

		if err := LoadEnvFile(filepath.Join(t.TempDir(), "inexistente.env")); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if got := os.Getenv(dotEnvTestKey); got != "original" {
			t.Fatalf("%s = %q, esperado original", dotEnvTestKey, got)
		}
	})

	t.Run("carrega variáveis do arquivo", func(t *testing.T) {
		unsetEnv(t, dotEnvTestKey)
		path := writeEnvFile(t, dotEnvTestKey+"=do-arquivo\n")

		if err := LoadEnvFile(path); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv(dotEnvTestKey); got != "do-arquivo" {
			t.Fatalf("%s = %q, esperado do-arquivo", dotEnvTestKey, got)
		}
	})

	t.Run("ambiente real tem precedência", func(t *testing.T) {
		t.Setenv(dotEnvTestKey, "do-ambiente")
		path := writeEnvFile(t, dotEnvTestKey+"=do-arquivo\n")

		if err := LoadEnvFile(path); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv(dotEnvTestKey); got != "do-ambiente" {
			t.Fatalf("%s = %q, esperado do-ambiente", dotEnvTestKey, got)
		}
	})

	t.Run("erro de leitura é retornado", func(t *testing.T) {
		if err := LoadEnvFile(t.TempDir()); err == nil {
			t.Fatal("esperava erro ao carregar um diretório como .env")
		}
	})
}

func TestLoadEnvFileAlimentaConfig(t *testing.T) {
	clearEnv(t)
	unsetEnv(t, "BROCADOS_EXTENSAO_TOKEN")
	path := writeEnvFile(t, "BROCADOS_EXTENSAO_TOKEN=do-dotenv\n")

	if err := LoadEnvFile(path); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "do-dotenv" {
		t.Fatalf("token = %q, esperado do-dotenv", cfg.Token)
	}
}
