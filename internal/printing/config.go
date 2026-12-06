package printing

import (
	"fmt"
	"strings"
)

// Alignment representa o alinhamento padrão do texto.
type Alignment string

const (
	AlignLeft   Alignment = "left"
	AlignCenter Alignment = "center"
	AlignRight  Alignment = "right"
)

// Config define a impressora selecionada e o formato de impressão.
type Config struct {
	PrinterName  string    `json:"printerName"`
	PaperWidth   int       `json:"paperWidth"`   // colunas
	MarginLeft   int       `json:"marginLeft"`   // espaços
	MarginRight  int       `json:"marginRight"`  // espaços
	MarginTop    int       `json:"marginTop"`    // linhas em branco
	MarginBottom int       `json:"marginBottom"` // linhas em branco
	Alignment    Alignment `json:"alignment"`
	FontSize     string    `json:"fontSize"`    // small|normal|large (informativo/driver)
	LineSpacing  int       `json:"lineSpacing"` // linhas extras entre linhas
	Copies       int       `json:"copies"`
	Encoding     string    `json:"encoding"` // utf-8|cp850|cp860|cp437|windows-1252
}

// DefaultConfig retorna a configuração padrão.
func DefaultConfig() Config {
	return Config{
		PrinterName:  "",
		PaperWidth:   48,
		MarginLeft:   0,
		MarginRight:  0,
		MarginTop:    0,
		MarginBottom: 0,
		Alignment:    AlignLeft,
		FontSize:     "normal",
		LineSpacing:  0,
		Copies:       1,
		Encoding:     "cp860",
	}
}

// Normalize aplica defaults para campos vazios/invalidos e mantém valores válidos.
func (c Config) Normalize() Config {
	d := DefaultConfig()
	if strings.TrimSpace(c.PrinterName) != "" {
		d.PrinterName = strings.TrimSpace(c.PrinterName)
	}
	if c.PaperWidth > 0 {
		d.PaperWidth = c.PaperWidth
	}
	if c.MarginLeft >= 0 {
		d.MarginLeft = c.MarginLeft
	}
	if c.MarginRight >= 0 {
		d.MarginRight = c.MarginRight
	}
	if c.MarginTop >= 0 {
		d.MarginTop = c.MarginTop
	}
	if c.MarginBottom >= 0 {
		d.MarginBottom = c.MarginBottom
	}
	switch c.Alignment {
	case AlignLeft, AlignCenter, AlignRight:
		d.Alignment = c.Alignment
	}
	switch strings.ToLower(strings.TrimSpace(c.FontSize)) {
	case "small", "normal", "large":
		d.FontSize = strings.ToLower(strings.TrimSpace(c.FontSize))
	}
	if c.LineSpacing >= 0 {
		d.LineSpacing = c.LineSpacing
	}
	if c.Copies > 0 {
		d.Copies = c.Copies
	}
	if strings.TrimSpace(c.Encoding) != "" {
		d.Encoding = normalizeEncodingName(c.Encoding)
	}
	return d
}

// Validate retorna erro para valores inválidos.
func (c Config) Validate() error {
	if c.PaperWidth < 10 || c.PaperWidth > 200 {
		return fmt.Errorf("paperWidth deve estar entre 10 e 200")
	}
	if c.MarginLeft < 0 || c.MarginRight < 0 || c.MarginTop < 0 || c.MarginBottom < 0 {
		return fmt.Errorf("margens não podem ser negativas")
	}
	if c.MarginLeft+c.MarginRight >= c.PaperWidth {
		return fmt.Errorf("margens horizontais devem ser menores que paperWidth")
	}
	switch c.Alignment {
	case AlignLeft, AlignCenter, AlignRight:
	default:
		return fmt.Errorf("alignment inválido: %q", c.Alignment)
	}
	switch c.FontSize {
	case "small", "normal", "large":
	default:
		return fmt.Errorf("fontSize inválido: %q", c.FontSize)
	}
	if c.LineSpacing < 0 || c.LineSpacing > 10 {
		return fmt.Errorf("lineSpacing deve estar entre 0 e 10")
	}
	if c.Copies < 1 || c.Copies > 20 {
		return fmt.Errorf("copies deve estar entre 1 e 20")
	}
	if _, err := encodingForName(c.Encoding); err != nil {
		return err
	}
	return nil
}
