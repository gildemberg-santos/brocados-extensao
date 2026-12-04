package printing

import (
	"context"
	"fmt"
	"os"
)

// USBPrinter escreve diretamente em dispositivo USB (Linux).
type USBPrinter struct {
	Device string
}

func (p *USBPrinter) Name() string { return "USB:" + p.Device }

func (p *USBPrinter) Print(_ context.Context, content string, copies int) error {
	if copies < 1 {
		copies = 1
	}
	f, err := os.OpenFile(p.Device, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("abrir dispositivo %s: %w", p.Device, err)
	}
	defer func() { _ = f.Close() }()
	data := []byte(content)
	for i := 0; i < copies; i++ {
		if _, err := f.Write(data); err != nil {
			return fmt.Errorf("escrever em %s: %w", p.Device, err)
		}
		if _, err := f.Write([]byte("\n\n")); err != nil {
			return fmt.Errorf("finalizar impressão em %s: %w", p.Device, err)
		}
	}
	return nil
}
