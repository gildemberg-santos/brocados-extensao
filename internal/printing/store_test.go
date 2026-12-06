package printing

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreLoadDefaultWhenMissing(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg != DefaultConfig() {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestStoreSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "printer.json")
	store := NewStore(path)
	cfg := DefaultConfig()
	cfg.PrinterName = "EPSON"
	cfg.PaperWidth = 42
	cfg.Alignment = AlignCenter
	cfg.Copies = 2
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.PrinterName != "EPSON" || got.PaperWidth != 42 || got.Alignment != AlignCenter || got.Copies != 2 {
		t.Fatalf("got = %+v", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("arquivo não salvo: %v", err)
	}
}

func TestStoreReset(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	cfg := DefaultConfig()
	cfg.PrinterName = "X"
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := store.Reset()
	if err != nil {
		t.Fatal(err)
	}
	if got != DefaultConfig() {
		t.Fatalf("got = %+v", got)
	}
}

func TestStoreLoadOldConfigWithoutEncoding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "printer.json")
	// config antiga sem campo encoding
	old := `{"printerName":"EPSON","paperWidth":48,"marginLeft":0,"marginRight":0,"marginTop":0,"marginBottom":0,"alignment":"left","fontSize":"normal","lineSpacing":0,"copies":1}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path)
	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Encoding != "cp860" {
		t.Fatalf("encoding padrão esperado cp860, got %q", cfg.Encoding)
	}
}
