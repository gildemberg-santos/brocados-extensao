package printing

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// CUPSPrinter imprime via comando lp (Linux/macOS).
type CUPSPrinter struct {
	PrinterName string
}

func (p *CUPSPrinter) Name() string { return p.PrinterName }

func (p *CUPSPrinter) Print(ctx context.Context, content []byte, copies int) error {
	if copies < 1 {
		copies = 1
	}
	args := []string{"-d", p.PrinterName, "-o", "raw"}
	if copies > 1 {
		args = append(args, "-n", fmt.Sprintf("%d", copies))
	}
	cmd := exec.CommandContext(ctx, "lp", args...)
	cmd.Stdin = bytes.NewReader(content)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("imprimir via CUPS (%s): %s", p.PrinterName, msg)
	}
	return nil
}
