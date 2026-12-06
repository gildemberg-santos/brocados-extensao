package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"brocados-extensao/internal/printing"
)

func runPrinter(args []string) error {
	if len(args) == 0 {
		printPrinterUsage()
		return nil
	}
	switch args[0] {
	case "list":
		return printerList(args[1:])
	case "show":
		return printerShow(args[1:])
	case "select":
		return printerSelect(args[1:])
	case "test":
		return printerTest(args[1:])
	case "validate":
		return printerValidate(args[1:])
	case "config":
		return printerConfig(args[1:])
	case "reset":
		return printerReset(args[1:])
	case "help", "-h", "--help":
		printPrinterUsage()
		return nil
	default:
		printPrinterUsage()
		return fmt.Errorf("subcomando desconhecido: printer %s", args[0])
	}
}

func printPrinterUsage() {
	_, _ = fmt.Fprintln(os.Stdout, `Uso:
  brocados-extensao printer list [--config arquivo]
  brocados-extensao printer show [--config arquivo]
  brocados-extensao printer select <nome> [--config arquivo]
  brocados-extensao printer test [--config arquivo]
  brocados-extensao printer validate [--config arquivo]
  brocados-extensao printer reset [--config arquivo]
  brocados-extensao printer config [--config arquivo] [opções]`)
}

func printerConfigPath(args []string) (string, []string) {
	fs := flag.NewFlagSet("printer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	path := fs.String("config", envOrDefault("BROCADOS_EXTENSAO_PRINTER_CONFIG", "./printer.json"), "arquivo JSON da configuração de impressora")
	// parse only known -config flag; keep rest
	_ = fs.Parse(args)
	return *path, fs.Args()
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func printerList(args []string) error {
	cfgPath, _ := printerConfigPath(args)
	store := printing.NewStore(cfgPath)
	cfg, _ := store.Load()
	manager := printing.NewManager()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	infos, err := manager.List(ctx)
	if err != nil {
		return fmt.Errorf("listar impressoras: %w", err)
	}
	if len(infos) == 0 {
		_, _ = fmt.Fprintln(os.Stdout, "Nenhuma impressora encontrada.")
		_, _ = fmt.Fprintln(os.Stdout, "Dica: no Linux/macOS verifique o CUPS (lpstat -e). No Windows, verifique Get-Printer.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(w, "NOME\tORIGEM\tPADRÃO SO\tSELECIONADA")
	for _, p := range infos {
		def := ""
		if p.IsDefault {
			def = "sim"
		}
		sel := ""
		if strings.EqualFold(cfg.PrinterName, p.Name) {
			sel = "sim"
		}
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, p.Source, def, sel)
	}
	return w.Flush()
}

func printerShow(args []string) error {
	cfgPath, _ := printerConfigPath(args)
	store := printing.NewStore(cfgPath)
	cfg, err := store.Load()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(os.Stdout, string(b))
	_, _ = fmt.Fprintf(os.Stdout, "\nArquivo: %s\n", store.Path())
	return nil
}

func printerSelect(args []string) error {
	configPath := envOrDefault("BROCADOS_EXTENSAO_PRINTER_CONFIG", "./printer.json")
	var nameParts []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--config" && i+1 < len(args):
			configPath = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--config="):
			configPath = strings.TrimPrefix(args[i], "--config=")
		case args[i] == "-h" || args[i] == "--help":
			_, _ = fmt.Fprintln(os.Stdout, "Uso: brocados-extensao printer select <nome> [--config arquivo]")
			return nil
		default:
			nameParts = append(nameParts, args[i])
		}
	}
	if len(nameParts) < 1 {
		return fmt.Errorf("informe o nome da impressora: brocados-extensao printer select <nome>")
	}
	name := strings.TrimSpace(strings.Join(nameParts, " "))
	store := printing.NewStore(configPath)
	cfg, err := store.Load()
	if err != nil {
		return err
	}
	cfg.PrinterName = name
	if err := store.Save(cfg); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(os.Stdout, "Impressora padrão atualizada: %s\n", name)
	return nil
}

func printerTest(args []string) error {
	cfgPath, _ := printerConfigPath(args)
	store := printing.NewStore(cfgPath)
	svc := printing.NewService(store, printing.NewManager(), nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := svc.TestPrint(ctx)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(os.Stdout, "Impressão de teste enviada. impressora=%s copies=%d bytes=%d\n", res.Printer, res.Copies, res.Bytes)
	return nil
}

func printerValidate(args []string) error {
	cfgPath, _ := printerConfigPath(args)
	store := printing.NewStore(cfgPath)
	cfg, err := store.Load()
	if err != nil {
		return err
	}
	manager := printing.NewManager()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := manager.Validate(ctx, cfg); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(os.Stdout, "Impressora acessível: %s\n", cfg.PrinterName)
	return nil
}

func printerReset(args []string) error {
	cfgPath, _ := printerConfigPath(args)
	store := printing.NewStore(cfgPath)
	cfg, err := store.Reset()
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	_, _ = fmt.Fprintln(os.Stdout, "Configuração restaurada para o padrão:")
	_, _ = fmt.Fprintln(os.Stdout, string(b))
	return nil
}

func printerConfig(args []string) error {
	fs := flag.NewFlagSet("printer config", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", envOrDefault("BROCADOS_EXTENSAO_PRINTER_CONFIG", "./printer.json"), "arquivo JSON da configuração de impressora")
	printerName := fs.String("name", "", "nome da impressora")
	paperWidth := fs.Int("paper-width", -1, "largura do papel (colunas)")
	marginLeft := fs.Int("margin-left", -1, "margem esquerda")
	marginRight := fs.Int("margin-right", -1, "margem direita")
	marginTop := fs.Int("margin-top", -1, "margem superior (linhas)")
	marginBottom := fs.Int("margin-bottom", -1, "margem inferior (linhas)")
	alignment := fs.String("align", "", "alinhamento: left|center|right")
	fontSize := fs.String("font-size", "", "tamanho da fonte: small|normal|large")
	lineSpacing := fs.Int("line-spacing", -1, "espaçamento entre linhas")
	copies := fs.Int("copies", -1, "quantidade de cópias")
	encoding := fs.String("encoding", "", "encoding da impressora: utf-8|cp850|cp860|cp437|windows-1252|iso-8859-1")
	show := fs.Bool("show", false, "apenas mostra a configuração")
	if err := fs.Parse(args); err != nil {
		return err
	}

	store := printing.NewStore(*configPath)
	cfg, err := store.Load()
	if err != nil {
		return err
	}
	if *show {
		b, _ := json.MarshalIndent(cfg, "", "  ")
		_, _ = fmt.Fprintln(os.Stdout, string(b))
		return nil
	}

	changed := false
	if *printerName != "" {
		cfg.PrinterName = *printerName
		changed = true
	}
	if *paperWidth >= 0 {
		cfg.PaperWidth = *paperWidth
		changed = true
	}
	if *marginLeft >= 0 {
		cfg.MarginLeft = *marginLeft
		changed = true
	}
	if *marginRight >= 0 {
		cfg.MarginRight = *marginRight
		changed = true
	}
	if *marginTop >= 0 {
		cfg.MarginTop = *marginTop
		changed = true
	}
	if *marginBottom >= 0 {
		cfg.MarginBottom = *marginBottom
		changed = true
	}
	if *alignment != "" {
		cfg.Alignment = printing.Alignment(strings.ToLower(*alignment))
		changed = true
	}
	if *fontSize != "" {
		cfg.FontSize = strings.ToLower(*fontSize)
		changed = true
	}
	if *lineSpacing >= 0 {
		cfg.LineSpacing = *lineSpacing
		changed = true
	}
	if *copies >= 0 {
		cfg.Copies = *copies
		changed = true
	}
	if *encoding != "" {
		cfg.Encoding = *encoding
		changed = true
	}

	if !changed {
		b, _ := json.MarshalIndent(cfg, "", "  ")
		_, _ = fmt.Fprintln(os.Stdout, string(b))
		_, _ = fmt.Fprintln(os.Stderr, "\nNenhuma alteração informada. Use flags como --paper-width, --align, --copies etc.")
		return nil
	}

	cfg = cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("configuração inválida: %w", err)
	}
	if err := store.Save(cfg); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	_, _ = fmt.Fprintln(os.Stdout, "Configuração salva:")
	_, _ = fmt.Fprintln(os.Stdout, string(b))
	return nil
}
