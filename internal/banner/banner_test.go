package banner

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderWide(t *testing.T) {
	out := Render(Options{Version: "1.2.3"})
	for _, want := range []string{"EXTENSÃO", "Brocados", "v1.2.3", "WhatsApp", "Impressão"} {
		if !strings.Contains(out, want) {
			t.Fatalf("banner wide não contém %q:\n%s", want, out)
		}
	}
}

func TestRenderCompact(t *testing.T) {
	out := Render(Options{Version: "1.2.3", Width: 60})
	for _, want := range []string{"Brocados Extensão", "v1.2.3", "WhatsApp"} {
		if !strings.Contains(out, want) {
			t.Fatalf("banner compact não contém %q:\n%s", want, out)
		}
	}
}

func TestRenderSemCor(t *testing.T) {
	out := Render(Options{Color: false})
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("banner sem cor contém escape ANSI:\n%q", out)
	}
}

func TestRenderComCor(t *testing.T) {
	out := Render(Options{Color: true})
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("banner com cor deveria conter escape ANSI:\n%q", out)
	}
}

func TestPrint(t *testing.T) {
	var buf bytes.Buffer
	if err := Print(&buf, Options{Version: "9.9.9"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "v9.9.9") {
		t.Fatalf("Print não escreveu o banner:\n%s", buf.String())
	}
}

func TestForFileNil(t *testing.T) {
	opts := ForFile(nil)
	if opts.Color {
		t.Fatal("ForFile(nil) não deveria habilitar cor")
	}
}

func TestRenderStatus(t *testing.T) {
	out := RenderStatus(Status{
		LocalURL:   "http://127.0.0.1:18177",
		NgrokURL:   "https://overhelpful-readily-lynell.ngrok-free.dev",
		SendPath:   "/send",
		PrintPath:  "/print",
		WhatsApp:   "conectado",
		WhatsAppOK: true,
		Printer:    "virtual",
		Token:      "meu-token-secreto",
	})
	for _, want := range []string{
		"https://overhelpful-readily-lynell.ngrok-free.dev",
		"https://overhelpful-readily-lynell.ngrok-free.dev/send",
		"https://overhelpful-readily-lynell.ngrok-free.dev/print",
		"http://127.0.0.1:18177",
		"WhatsApp",
		"conectado",
		"virtual",
		"Token",
		"meu-token-secreto",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("status não contém %q:\n%s", want, out)
		}
	}
}

func TestRenderStatusSemNgrok(t *testing.T) {
	out := RenderStatus(Status{
		LocalURL:  "http://127.0.0.1:8080",
		SendPath:  "/send",
		PrintPath: "/print",
		WhatsApp:  "desconectado",
		Printer:   "virtual",
	})
	if !strings.Contains(out, "desativado") {
		t.Fatalf("status deveria indicar ngrok desativado:\n%s", out)
	}
	if !strings.Contains(out, "http://127.0.0.1:8080/send") {
		t.Fatalf("status deveria usar base local para webhooks:\n%s", out)
	}
	if !strings.Contains(out, "não configurado") {
		t.Fatalf("status deveria indicar token não configurado:\n%s", out)
	}
}

func TestRenderStatusSemCor(t *testing.T) {
	out := RenderStatus(Status{WhatsApp: "conectado", WhatsAppOK: true, Printer: "virtual"})
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("status sem cor contém escape ANSI:\n%q", out)
	}
}
