package config

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joho/godotenv"
)

// LoadEnvFile carrega variáveis de ambiente de um arquivo .env.
// Variáveis já definidas no ambiente têm precedência e não são sobrescritas.
// Arquivo inexistente é ignorado; outros erros (permissão, sintaxe) são retornados.
func LoadEnvFile(path string) error {
	if err := godotenv.Load(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("carregar %s: %w", path, err)
	}
	return nil
}
