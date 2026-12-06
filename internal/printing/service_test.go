package printing

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
)

type fakePrinter struct {
	name    string
	content []byte
	copies  int
	err     error
}

func (f *fakePrinter) Name() string { return f.name }
func (f *fakePrinter) Print(_ context.Context, content []byte, copies int) error {
	f.content = append([]byte(nil), content...)
	f.copies = copies
	return f.err
}

type fakeManager struct {
	printer Printer
	err     error
}

func (m *fakeManager) Resolve(_ context.Context, _ Config) (Printer, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.printer, nil
}

func TestServicePrint(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	cfg := DefaultConfig()
	cfg.PrinterName = "fake"
	cfg.Copies = 2
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	fp := &fakePrinter{name: "fake"}
	// Service usa Manager concreto; para teste usamos um Manager fake via wrapper.
	svc := NewServiceWithResolver(store, &fakeManager{printer: fp}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	res, err := svc.Print(context.Background(), "Pedido #1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Printer != "fake" || res.Copies != 2 {
		t.Fatalf("res = %+v", res)
	}
	if fp.copies != 2 || len(fp.content) == 0 {
		t.Fatalf("printer got copies=%d content=%q", fp.copies, string(fp.content))
	}
}

func TestServicePrintEmpty(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	fp := &fakePrinter{name: "fake"}
	svc := NewServiceWithResolver(store, &fakeManager{printer: fp}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err := svc.Print(context.Background(), "  ")
	if !errors.Is(err, ErrEmptyContent) {
		t.Fatalf("err = %v", err)
	}
}

func TestServicePrintEncodesAccentsForRawPrinter(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	cfg := DefaultConfig()
	cfg.PrinterName = "fake"
	cfg.Encoding = "cp850"
	cfg.PaperWidth = 20
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	fp := &fakePrinter{name: "fake"}
	svc := NewServiceWithResolver(store, &fakeManager{printer: fp}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := svc.Print(context.Background(), "Atenção: pão, café")
	if err != nil {
		t.Fatal(err)
	}

	got := fp.content
	// "ç" em CP850 é 0x87, "ã" é 0xC6, "é" é 0x82. Em UTF-8 seriam sequências 0xC3 0xXX.
	wantBody := []byte("Aten\x87\xC6o: p\xC6o, caf\x82  \n") // 18 runes + 2 espaços (width 20)
	want := append([]byte{0x1B, 0x21, 0x00}, wantBody...)    // ESC ! 0 = Font A normal
	if !bytes.Equal(got, want) {
		t.Fatalf("conteúdo não foi codificado para CP850:\n got: % X\nwant: % X\n got string: %q", got, want, string(got))
	}
	// garante que não vazou UTF-8 multibyte para os acentos
	if bytes.Contains(got, []byte{0xC3, 0xA7}) { // 'ç' em UTF-8
		t.Fatalf("conteúdo ainda contém UTF-8 (ç): % X", got)
	}
}

func TestServicePrintUTF8EncodingPassthrough(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	cfg := DefaultConfig()
	cfg.PrinterName = "fake"
	cfg.Encoding = "utf-8"
	cfg.PaperWidth = 10
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	fp := &fakePrinter{name: "fake"}
	svc := NewServiceWithResolver(store, &fakeManager{printer: fp}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := svc.Print(context.Background(), "café")
	if err != nil {
		t.Fatal(err)
	}
	want := append([]byte{0x1B, 0x21, 0x00}, []byte("caf\xC3\xA9      \n")...) // ESC ! 0 + UTF-8 + padding
	if !bytes.Equal(fp.content, want) {
		t.Fatalf("got: % X want: % X", fp.content, want)
	}
}

func TestServicePrintSmallFontSendsESCPOSFontB(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "printer.json"))
	cfg := DefaultConfig()
	cfg.PrinterName = "fake"
	cfg.Encoding = "utf-8"
	cfg.FontSize = "small"
	cfg.PaperWidth = 10
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	fp := &fakePrinter{name: "fake"}
	svc := NewServiceWithResolver(store, &fakeManager{printer: fp}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := svc.Print(context.Background(), "oi"); err != nil {
		t.Fatal(err)
	}
	want := append([]byte{0x1B, 0x21, 0x01}, []byte("oi        \n")...) // ESC ! 1 = Font B
	if !bytes.Equal(fp.content, want) {
		t.Fatalf("got: % X want: % X", fp.content, want)
	}
}
