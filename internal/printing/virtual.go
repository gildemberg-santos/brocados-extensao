package printing

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type VirtualJob struct {
	At      time.Time `json:"at"`
	Content string    `json:"content"`
	Copies  int       `json:"copies"`
}

// VirtualPrinter registra impressões em memória (desenvolvimento/teste).
type VirtualPrinter struct {
	mu   sync.Mutex
	jobs []VirtualJob
}

func (p *VirtualPrinter) Name() string { return "virtual" }

func (p *VirtualPrinter) Print(_ context.Context, content []byte, copies int) error {
	if copies < 1 {
		copies = 1
	}
	p.mu.Lock()
	p.jobs = append(p.jobs, VirtualJob{At: time.Now(), Content: string(content), Copies: copies})
	if len(p.jobs) > 200 {
		p.jobs = p.jobs[len(p.jobs)-200:]
	}
	p.mu.Unlock()
	slog.Info("impressão virtual registrada", "bytes", len(content), "copies", copies)
	return nil
}

func (p *VirtualPrinter) Jobs() []VirtualJob {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]VirtualJob, len(p.jobs))
	copy(out, p.jobs)
	return out
}

func (p *VirtualPrinter) Clear() {
	p.mu.Lock()
	p.jobs = nil
	p.mu.Unlock()
}

// FormatContent aplica largura, margens, alinhamento e espaçamento.
func FormatContent(content string, cfg Config) string {
	cfg = cfg.Normalize()
	width := cfg.PaperWidth - cfg.MarginLeft - cfg.MarginRight
	if width < 1 {
		width = 1
	}
	leftPad := stringsRepeat(" ", cfg.MarginLeft)
	rightPad := stringsRepeat(" ", cfg.MarginRight)
	lineBreak := "\n"
	extra := stringsRepeat(lineBreak, cfg.LineSpacing)

	// normaliza quebras
	text := strings.ReplaceAll(content, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")

	var out strings.Builder
	for i := 0; i < cfg.MarginTop; i++ {
		out.WriteString(lineBreak)
	}
	for i, line := range lines {
		for _, wrapped := range wrapLine(line, width) {
			out.WriteString(leftPad)
			out.WriteString(alignLine(wrapped, width, cfg.Alignment))
			out.WriteString(rightPad)
			out.WriteString(lineBreak)
		}
		if cfg.LineSpacing > 0 && i < len(lines)-1 {
			out.WriteString(extra)
		}
	}
	for i := 0; i < cfg.MarginBottom; i++ {
		out.WriteString(lineBreak)
	}
	// garantia de fim de linha
	res := out.String()
	if !strings.HasSuffix(res, "\n") {
		res += "\n"
	}
	return res
}

func wrapLine(line string, width int) []string {
	if width < 1 {
		width = 1
	}
	runes := []rune(line)
	if len(runes) == 0 {
		return []string{""}
	}
	var parts []string
	for len(runes) > width {
		// tenta quebrar no espaço
		cut := width
		for i := width; i > 0; i-- {
			if runes[i-1] == ' ' {
				cut = i
				break
			}
		}
		part := strings.TrimRight(string(runes[:cut]), " ")
		parts = append(parts, part)
		runes = []rune(strings.TrimLeft(string(runes[cut:]), " "))
	}
	parts = append(parts, string(runes))
	return parts
}

func alignLine(line string, width int, align Alignment) string {
	runes := []rune(line)
	if len(runes) >= width {
		return string(runes[:width])
	}
	pad := width - len(runes)
	switch align {
	case AlignRight:
		return stringsRepeat(" ", pad) + line
	case AlignCenter:
		left := pad / 2
		right := pad - left
		return stringsRepeat(" ", left) + line + stringsRepeat(" ", right)
	default:
		return line + stringsRepeat(" ", pad)
	}
}

func stringsRepeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}
