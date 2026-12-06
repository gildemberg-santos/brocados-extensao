package printing

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Printer envia conteúdo para um destino de impressão.
type Printer interface {
	Print(ctx context.Context, content []byte, copies int) error
	Name() string
}

// Info descreve uma impressora disponível.
type Info struct {
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault,omitempty"`
	Source    string `json:"source,omitempty"` // cups|windows|usb|virtual
}

// Manager descobre impressoras e cria printers.
type Manager struct {
	run func(ctx context.Context, name string, args ...string) ([]byte, error)
}

func NewManager() *Manager {
	return &Manager{run: runCommand}
}

func runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	return cmd.Output()
}

// List retorna impressoras disponíveis no sistema.
func (m *Manager) List(ctx context.Context) ([]Info, error) {
	switch runtime.GOOS {
	case "windows":
		return m.listWindows(ctx)
	default: // linux, darwin, etc.
		return m.listCUPS(ctx)
	}
}

func (m *Manager) listCUPS(ctx context.Context) ([]Info, error) {
	out, err := m.run(ctx, "lpstat", "-e")
	if err != nil {
		return nil, fmt.Errorf("listar impressoras (lpstat -e): %w", err)
	}
	defOut, _ := m.run(ctx, "lpstat", "-d")
	defaultName := parseCUPSDefault(string(defOut))

	var infos []Info
	for _, line := range strings.Split(string(out), "\n") {
		name := strings.TrimSpace(line)
		if name == "" || name == "no system default destination" {
			continue
		}
		infos = append(infos, Info{Name: name, IsDefault: name == defaultName, Source: "cups"})
	}
	return infos, nil
}

func parseCUPSDefault(out string) string {
	// "system default destination: NAME"
	const prefix = "system default destination:"
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), prefix) {
			return strings.TrimSpace(line[len(prefix):])
		}
	}
	return ""
}

func (m *Manager) listWindows(ctx context.Context) ([]Info, error) {
	// Usa PowerShell para listar impressoras.
	script := `Get-Printer | ForEach-Object { $d = if ($_.Default) { '1' } else { '0' }; "$($_.Name)|$d" }`
	out, err := m.run(ctx, "powershell", "-NoProfile", "-Command", script)
	if err != nil {
		// fallback: wmic
		out, err = m.run(ctx, "wmic", "printer", "get", "Name,Default")
		if err != nil {
			return nil, fmt.Errorf("listar impressoras no Windows: %w", err)
		}
		return parseWMICPrinters(string(out)), nil
	}
	var infos []Info
	for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		name := strings.TrimSpace(parts[0])
		def := len(parts) == 2 && strings.TrimSpace(parts[1]) == "1"
		if name != "" {
			infos = append(infos, Info{Name: name, IsDefault: def, Source: "windows"})
		}
	}
	return infos, nil
}

func parseWMICPrinters(out string) []Info {
	var infos []Info
	for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.EqualFold(line, "Default  Name") || strings.EqualFold(line, "Name") {
			continue
		}
		// WMIC output is inconsistent; best effort: look for TRUE/FALSE prefix
		lower := strings.ToLower(line)
		isDef := strings.HasPrefix(lower, "true")
		name := line
		name = strings.TrimPrefix(name, "TRUE")
		name = strings.TrimPrefix(name, "FALSE")
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		infos = append(infos, Info{Name: name, IsDefault: isDef, Source: "windows"})
	}
	return infos
}

// Resolve retorna a impressora a ser usada para a config.
// Se houver nome configurado, valida existência (quando possível).
func (m *Manager) Resolve(ctx context.Context, cfg Config) (Printer, error) {
	name := strings.TrimSpace(cfg.PrinterName)
	if strings.EqualFold(name, "virtual") {
		return &VirtualPrinter{}, nil
	}
	if name != "" {
		return m.printerForName(name), nil
	}
	// sem configuração: tenta padrão do sistema
	infos, err := m.List(ctx)
	if err == nil {
		for _, p := range infos {
			if p.IsDefault {
				return m.printerForName(p.Name), nil
			}
		}
		if len(infos) > 0 {
			return m.printerForName(infos[0].Name), nil
		}
	}
	// fallback USB linux
	if runtime.GOOS == "linux" {
		if _, err := os.Stat("/dev/usb/lp0"); err == nil {
			return &USBPrinter{Device: "/dev/usb/lp0"}, nil
		}
	}
	return &VirtualPrinter{}, nil
}

func (m *Manager) printerForName(name string) Printer {
	if runtime.GOOS == "windows" {
		return &WindowsPrinter{PrinterName: name}
	}
	return &CUPSPrinter{PrinterName: name}
}

// Validate verifica se a impressora configurada está acessível.
func (m *Manager) Validate(ctx context.Context, cfg Config) error {
	name := strings.TrimSpace(cfg.PrinterName)
	if name == "" {
		return fmt.Errorf("nenhuma impressora configurada")
	}
	if strings.EqualFold(name, "virtual") {
		return nil
	}
	infos, err := m.List(ctx)
	if err != nil {
		// Se não conseguimos listar (ex.: lpstat ausente), tentamos um check direto no CUPS.
		if runtime.GOOS != "windows" {
			if _, cerr := m.run(ctx, "lpstat", "-p", name); cerr == nil {
				return nil
			}
		}
		return fmt.Errorf("não foi possível validar impressora %q: %w", name, err)
	}
	for _, p := range infos {
		if strings.EqualFold(p.Name, name) {
			return nil
		}
	}
	return fmt.Errorf("impressora %q não encontrada no sistema", name)
}
