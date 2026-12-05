// Package banner imprime a identidade visual da CLI no terminal.
package banner

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

// Version é a versão exibida no banner.
const Version = "0.1.0"

const (
	reset  = "\x1b[0m"
	bold   = "\x1b[1m"
	dim    = "\x1b[2m"
	cyan   = "\x1b[38;5;51m"
	accent = "\x1b[38;5;45m"
	blue   = "\x1b[38;5;39m"
	blue2  = "\x1b[38;5;27m"
	white  = "\x1b[97m"
	green  = "\x1b[38;5;42m"
	yellow = "\x1b[38;5;220m"
	red    = "\x1b[38;5;196m"
	gray   = "\x1b[38;5;244m"
)

// Options controla a renderização do banner.
type Options struct {
	Version string
	Color   bool
	Width   int // largura do terminal; 0 usa o banner completo
}

// ForFile descobre cor e largura a partir do terminal.
func ForFile(f *os.File) Options {
	opts := Options{Version: Version}
	if f == nil {
		return opts
	}
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return opts
	}
	opts.Color = os.Getenv("NO_COLOR") == ""
	if w, _, err := term.GetSize(int(f.Fd())); err == nil {
		opts.Width = w
	}
	return opts
}

// Print escreve o banner no writer.
func Print(w io.Writer, opts Options) error {
	_, err := io.WriteString(w, Render(opts))
	return err
}

// Render devolve o banner pronto para impressão.
func Render(opts Options) string {
	version := strings.TrimSpace(opts.Version)
	if version == "" {
		version = Version
	}
	if opts.Width > 0 && opts.Width < 80 {
		return renderCompact(version, opts.Color)
	}
	return renderWide(version, opts.Color)
}

func renderWide(version string, color bool) string {
	art := []string{
		"██████╗ ██████╗  ██████╗  ██████╗ █████╗ ██████╗  ██████╗ ███████╗",
		"██╔══██╗██╔══██╗██╔═══██╗██╔════╝██╔══██╗██╔══██╗██╔═══██╗██╔════╝",
		"██████╔╝██████╔╝██║   ██║██║     ███████║██║  ██║██║   ██║███████╗",
		"██╔══██╗██╔══██╗██║   ██║██║     ██╔══██║██║  ██║██║   ██║╚════██║",
		"██████╔╝██║  ██║╚██████╔╝╚██████╗██║  ██║██████╔╝╚██████╔╝███████║",
		"╚═════╝ ╚═╝  ╚═╝ ╚═════╝  ╚═════╝╚═╝  ╚═╝╚═════╝  ╚═════╝ ╚══════╝",
	}
	palette := []string{cyan, accent, blue, blue2, blue2, blue}

	var b strings.Builder
	b.WriteString("\n")
	for i, line := range art {
		if color {
			fmt.Fprintf(&b, "  %s%s%s\n", palette[i], line, reset)
		} else {
			fmt.Fprintf(&b, "  %s\n", line)
		}
	}
	b.WriteString("\n")
	if color {
		fmt.Fprintf(&b, "  %s%sEXTENSÃO%s  %s·%s  %sIntegrações locais do Brocados Lanches%s\n",
			bold, white, reset, dim, reset, dim, reset)
		fmt.Fprintf(&b, "  %sWhatsApp%s  %s·%s  %sImpressão%s  %s·%s  %sv%s%s\n\n",
			accent, reset, dim, reset, accent, reset, dim, reset, dim, version, reset)
	} else {
		b.WriteString("  EXTENSÃO · Integrações locais do Brocados Lanches\n")
		fmt.Fprintf(&b, "  WhatsApp · Impressão · v%s\n\n", version)
	}
	return b.String()
}

func renderCompact(version string, color bool) string {
	const inner = 42
	lines := []string{
		"  Brocados Extensão",
		"  WhatsApp · Impressão · v" + version,
	}

	var b strings.Builder
	b.WriteString("\n")
	writeBorder := func(left, right string) {
		if color {
			fmt.Fprintf(&b, "  %s%s%s%s%s\n", accent, left, strings.Repeat("─", inner), right, reset)
		} else {
			fmt.Fprintf(&b, "  %s%s%s\n", left, strings.Repeat("─", inner), right)
		}
	}
	writeBorder("╭", "╮")
	for i, line := range lines {
		padded := padRight(line, inner)
		if color {
			content := dim + padded + reset
			if i == 0 {
				content = bold + white + padded + reset
			}
			fmt.Fprintf(&b, "  %s│%s%s%s│%s\n", accent, reset, content, accent, reset)
		} else {
			fmt.Fprintf(&b, "  │%s│\n", padded)
		}
	}
	writeBorder("╰", "╯")
	b.WriteString("\n")
	return b.String()
}

func padRight(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

// Status resume o estado do serviço para exibição no terminal.
type Status struct {
	LocalURL   string
	NgrokURL   string
	SendPath   string
	PrintPath  string
	WhatsApp   string
	WhatsAppOK bool
	Printer    string
	Token      string // token de autenticação dos webhooks (vazio = sem auth)
	Color      bool
}

// PrintStatus escreve o painel de status no writer.
func PrintStatus(w io.Writer, s Status) error {
	_, err := io.WriteString(w, RenderStatus(s))
	return err
}

// RenderStatus monta o painel de status com URLs e estado das integrações.
func RenderStatus(s Status) string {
	localURL := strings.TrimRight(strings.TrimSpace(s.LocalURL), "/")
	ngrokURL := strings.TrimRight(strings.TrimSpace(s.NgrokURL), "/")
	base := ngrokURL
	if base == "" {
		base = localURL
	}

	paint := func(color, text string) string {
		if !s.Color {
			return text
		}
		return color + text + reset
	}

	const labelWidth = len("POST /print")
	type line struct {
		label string
		value string
		color string
	}
	tokenValue := strings.TrimSpace(s.Token)
	tokenColor := green
	if tokenValue == "" {
		tokenValue = "não configurado"
		tokenColor = yellow
	}

	lines := []line{
		{"WhatsApp", statusDot(s.WhatsAppOK) + " " + s.WhatsApp, statusColor(s.WhatsAppOK, s.WhatsApp)},
		{"Impressão", statusDot(s.Printer != "") + " " + s.Printer, statusColor(s.Printer != "", s.Printer)},
		{"ngrok", statusDot(ngrokURL != "") + " " + ngrokValue(ngrokURL), statusColor(ngrokURL != "", "ngrok")},
		{"Local", localURL, white},
		{"Token", tokenValue, tokenColor},
		{"", "", ""},
		{"Webhooks", "", bold + white},
		{"POST " + s.SendPath, base + s.SendPath, cyan},
		{"POST " + s.PrintPath, base + s.PrintPath, cyan},
	}

	inner := 0
	for _, l := range lines {
		n := 2 + utf8.RuneCountInString(l.label)
		if l.value != "" {
			n = 2 + labelWidth + 2 + utf8.RuneCountInString(l.value)
		}
		if n > inner {
			inner = n
		}
	}
	inner += 2

	var b strings.Builder
	b.WriteString("\n")
	border := func(left, right string) {
		fmt.Fprintf(&b, "  %s\n", paint(accent, left+strings.Repeat("─", inner)+right))
	}
	border("╭", "╮")
	for _, l := range lines {
		plain := "  "
		if l.label != "" {
			plain += padRight(l.label, labelWidth)
			if l.value != "" {
				plain += "  " + l.value
			}
		}
		plain = padRight(plain, inner)
		color := l.color
		if color == "" {
			color = white
		}
		fmt.Fprintf(&b, "  %s%s%s\n", paint(accent, "│"), paint(color, plain), paint(accent, "│"))
	}
	border("╰", "╯")
	b.WriteString("\n")
	return b.String()
}

func ngrokValue(url string) string {
	if url == "" {
		return "desativado"
	}
	return url
}

func statusDot(ok bool) string {
	if ok {
		return "●"
	}
	return "○"
}

func statusColor(ok bool, value string) string {
	if ok {
		return green
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "desconectado":
		return red
	case "aguardando pareamento":
		return yellow
	default:
		return gray
	}
}
