// Package phone normaliza números de telefone para o formato usado pelo WhatsApp.
package phone

import (
	"fmt"
	"strings"
)

// Normalize remove formatação e devolve apenas os dígitos no padrão
// internacional (ex.: "+55 (11) 99999-1234" -> "5511999991234").
func Normalize(raw string) (string, error) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}

	digits := b.String()
	if len(digits) < 8 || len(digits) > 15 {
		return "", fmt.Errorf("número inválido: informe entre 8 e 15 dígitos (com DDI)")
	}
	if strings.HasPrefix(digits, "0") {
		return "", fmt.Errorf("número inválido: use o formato internacional sem o zero inicial")
	}
	return digits, nil
}
