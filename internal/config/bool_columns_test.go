package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBoolColumnsConfig(t *testing.T) {
	for _, tc := range []struct{ name, value, want string }{
		{"valid", "{users: [is_active, is_admin]}", ""},
		{"empty", "{}", ""},
		{"null", "null", ""},
		{"empty table", "{'': [active]}", "table"},
		{"table spaces", "{' users': [active]}", "table"},
		{"empty list", "{users: []}", "at least one"},
		{"empty column", "{users: ['']}", "column"},
		{"column spaces", "{users: ['active ']}", "column"},
		{"duplicate column", "{users: [active, active]}", "duplicate column"},
		{"wrong type", "{users: active}", "unmarshal"},
		{"duplicate table", "{users: [active], users: [admin]}", "already defined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "gen.yml")
			writeFile(t, path, "database:\n  boolColumns: "+tc.value+"\n")
			cfg, err := Load(path)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("want %q, got %v", tc.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "valid" && strings.Join(cfg.BoolColumns["users"], ",") != "is_active,is_admin" {
				t.Fatalf("unexpected mapping: %v", cfg.BoolColumns)
			}
		})
	}
}
