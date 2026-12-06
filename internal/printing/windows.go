package printing

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WindowsPrinter imprime no Windows usando PowerShell Out-Printer.
type WindowsPrinter struct {
	PrinterName string
}

func (p *WindowsPrinter) Name() string { return p.PrinterName }

func (p *WindowsPrinter) Print(ctx context.Context, content []byte, copies int) error {
	if copies < 1 {
		copies = 1
	}
	tmp, err := os.CreateTemp("", "brocados-print-*.txt")
	if err != nil {
		return fmt.Errorf("criar arquivo temporário de impressão: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("escrever arquivo temporário de impressão: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("fechar arquivo temporário de impressão: %w", err)
	}

	// Out-Printer lida com impressoras nomeadas no Windows.
	// O conteúdo chega em UTF-8; -Encoding UTF8 garante leitura correta dos acentos.
	escapedPath := strings.ReplaceAll(filepath.Clean(tmpName), "'", "''")
	escapedPrinter := strings.ReplaceAll(p.PrinterName, "'", "''")
	for i := 0; i < copies; i++ {
		script := fmt.Sprintf("Get-Content -LiteralPath '%s' -Raw -Encoding UTF8 | Out-Printer -Name '%s'", escapedPath, escapedPrinter)
		cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			return fmt.Errorf("imprimir no Windows (%s): %s", p.PrinterName, msg)
		}
	}
	return nil
}
