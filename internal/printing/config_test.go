package printing

import "testing"

func TestDefaultConfigValida(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default inválido: %v", err)
	}
}

func TestConfigValidate(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
	}{
		{"paperWidth pequeno", Config{PaperWidth: 5, MarginLeft: 0, MarginRight: 0, MarginTop: 0, MarginBottom: 0, Alignment: AlignLeft, FontSize: "normal", LineSpacing: 0, Copies: 1}},
		{"margem negativa", Config{PaperWidth: 48, MarginLeft: -1, MarginRight: 0, MarginTop: 0, MarginBottom: 0, Alignment: AlignLeft, FontSize: "normal", LineSpacing: 0, Copies: 1}},
		{"margens grandes", Config{PaperWidth: 20, MarginLeft: 10, MarginRight: 10, MarginTop: 0, MarginBottom: 0, Alignment: AlignLeft, FontSize: "normal", LineSpacing: 0, Copies: 1}},
		{"alignment invalido", Config{PaperWidth: 48, MarginLeft: 0, MarginRight: 0, MarginTop: 0, MarginBottom: 0, Alignment: "x", FontSize: "normal", LineSpacing: 0, Copies: 1}},
		{"fontSize invalido", Config{PaperWidth: 48, MarginLeft: 0, MarginRight: 0, MarginTop: 0, MarginBottom: 0, Alignment: AlignLeft, FontSize: "huge", LineSpacing: 0, Copies: 1}},
		{"copies zero", Config{PaperWidth: 48, MarginLeft: 0, MarginRight: 0, MarginTop: 0, MarginBottom: 0, Alignment: AlignLeft, FontSize: "normal", LineSpacing: 0, Copies: 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.cfg.Validate(); err == nil {
				t.Fatalf("esperava erro para %+v", tc.cfg)
			}
		})
	}
}

func TestFormatContent(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PaperWidth = 10
	cfg.MarginLeft = 1
	cfg.MarginRight = 1
	cfg.Alignment = AlignLeft

	got := FormatContent("Oi", cfg)
	want := " Oi       \n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestFormatContentCenter(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PaperWidth = 10
	cfg.Alignment = AlignCenter
	got := FormatContent("Oi", cfg)
	want := "    Oi    \n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
