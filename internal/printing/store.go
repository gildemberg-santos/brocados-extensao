package printing

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Store persiste a configuração de impressão em arquivo JSON.
type Store struct {
	path string
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Path() string { return s.path }

// Load carrega a configuração. Se o arquivo não existir, retorna defaults.
func (s *Store) Load() (Config, error) {
	b, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return Config{}, fmt.Errorf("ler configuração de impressão: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("decodificar configuração de impressão: %w", err)
	}
	cfg = cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("configuração de impressão inválida: %w", err)
	}
	return cfg, nil
}

// Save valida e salva a configuração.
func (s *Store) Save(cfg Config) error {
	cfg = cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("criar diretório da configuração: %w", err)
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("serializar configuração de impressão: %w", err)
	}
	b = append(b, '\n')
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return fmt.Errorf("salvar configuração de impressão: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("confirmar configuração de impressão: %w", err)
	}
	return nil
}

// Reset restaura a configuração padrão.
func (s *Store) Reset() (Config, error) {
	cfg := DefaultConfig()
	if err := s.Save(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
