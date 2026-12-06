package printing

import (
	"bytes"
	"testing"
)

func TestEncodeContent_CP850(t *testing.T) {
	got, err := EncodeContent("Atenção: pão, café", "cp850")
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("Aten\x87\xC6o: p\xC6o, caf\x82")
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X want % X", got, want)
	}
}

func TestEncodeContent_UTF8(t *testing.T) {
	got, err := EncodeContent("café", "utf-8")
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("caf\xC3\xA9")
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X want % X", got, want)
	}
}

func TestEncodeContent_Invalid(t *testing.T) {
	_, err := EncodeContent("oi", "xpto")
	if err == nil {
		t.Fatal("esperava erro")
	}
}

func TestEncodeContent_UnsupportedCharReplaced(t *testing.T) {
	got, err := EncodeContent("ok™", "cp850")
	if err != nil {
		t.Fatal(err)
	}
	// ™ não existe em CP850; deve ser substituído (não falhar).
	if len(got) == 0 || got[0] != 'o' || got[1] != 'k' {
		t.Fatalf("got %q (% X)", string(got), got)
	}
	if bytes.Equal(got, []byte("ok™")) {
		t.Fatalf("não deveria manter UTF-8 para encoding cp850: % X", got)
	}
}
