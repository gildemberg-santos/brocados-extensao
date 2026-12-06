package printing

import (
	"fmt"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

func normalizeEncodingName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "_", "-")
	switch name {
	case "", "utf8":
		if name == "" {
			return "cp860"
		}
		return "utf-8"
	case "win1252", "cp-1252", "windows1252":
		return "windows-1252"
	default:
		return name
	}
}

func encodingForName(name string) (encoding.Encoding, error) {
	switch normalizeEncodingName(name) {
	case "utf-8":
		return nil, nil // nil = sem conversão (UTF-8 nativo)
	case "cp850", "pc850":
		return charmap.CodePage850, nil
	case "cp860", "pc860":
		return charmap.CodePage860, nil
	case "cp437", "pc437":
		return charmap.CodePage437, nil
	case "windows-1252":
		return charmap.Windows1252, nil
	case "iso-8859-1", "latin1":
		return charmap.ISO8859_1, nil
	default:
		return nil, fmt.Errorf("encoding inválido: %q (use utf-8, cp850, cp860, cp437, windows-1252 ou iso-8859-1)", name)
	}
}

// EncodeContent converte o texto para o encoding configurado da impressora.
// Para utf-8, retorna os bytes originais sem conversão.
// Caracteres sem representação no encoding de destino são substituídos.
func EncodeContent(content string, name string) ([]byte, error) {
	enc, err := encodingForName(name)
	if err != nil {
		return nil, err
	}
	if enc == nil {
		return []byte(content), nil
	}
	encoded, err := encoding.ReplaceUnsupported(enc.NewEncoder()).Bytes([]byte(content))
	if err != nil {
		return nil, fmt.Errorf("codificar conteúdo para %s: %w", normalizeEncodingName(name), err)
	}
	return encoded, nil
}

func escposFontCommand(fontSize string) []byte {
	switch strings.ToLower(strings.TrimSpace(fontSize)) {
	case "small":
		// ESC ! 0x01 = Font B (condensada/menor)
		return []byte{0x1B, 0x21, 0x01}
	case "large":
		// ESC ! 0x30 = dupla altura + dupla largura
		return []byte{0x1B, 0x21, 0x30}
	default:
		// ESC ! 0x00 = Font A (normal)
		return []byte{0x1B, 0x21, 0x00}
	}
}
