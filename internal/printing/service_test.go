package printing

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
)

type fakePrinter struct {
	name    string
	content string
	copies  int
	err     error
}

func (f *fakePrinter) Name() string { return f.name }
func (f *fakePrinter) Print(_ context.Context, content string, copies int) error {
	f.content = content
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
	if fp.copies != 2 || fp.content == "" {
		t.Fatalf("printer got copies=%d content=%q", fp.copies, fp.content)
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
