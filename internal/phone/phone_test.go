package phone

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"formato brasileiro", "+55 (11) 99999-1234", "5511999991234", false},
		{"somente dígitos", "5511999991234", "5511999991234", false},
		{"com espaços", " 55 11 9999 1234 ", "551199991234", false},
		{"muito curto", "12345", "", true},
		{"zero inicial", "05511999991234", "", true},
		{"vazio", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Normalize(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Normalize(%q) erro = %v, wantErr = %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("Normalize(%q) = %q, esperado %q", tt.input, got, tt.want)
			}
		})
	}
}
