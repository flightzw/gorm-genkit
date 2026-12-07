package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestGenerateBoolColumns(t *testing.T) {
	for _, onlyModel := range []bool{true, false} {
		for _, pointers := range []bool{true, false} {
			t.Run(fmt.Sprintf("model=%t/pointers=%t", onlyModel, pointers), func(t *testing.T) {
				dir := t.TempDir()
				dsn := filepath.Join(dir, "schema.db")
				db, err := gorm.Open(sqlite.Open(dsn))
				if err != nil {
					if strings.Contains(err.Error(), "CGO_ENABLED=0") {
						t.Skip("SQLite integration requires CGO")
					}
					t.Fatal(err)
				}
				sqlDB, _ := db.DB()
				defer sqlDB.Close()
				for _, sql := range []string{
					"CREATE TABLE users (id integer PRIMARY KEY NOT NULL, active integer NOT NULL, optional integer, enabled integer NOT NULL DEFAULT 1, deleted_at datetime)",
					"CREATE TABLE others (id integer PRIMARY KEY NOT NULL, active integer NOT NULL)",
					"INSERT INTO users VALUES (1, 1, NULL, 0, NULL), (2, 0, 1, 1, NULL)",
				} {
					if err := db.Exec(sql).Error; err != nil {
						t.Fatal(err)
					}
				}
				for _, file := range []string{"go.mod", "go.sum"} {
					content, err := os.ReadFile(filepath.Join("..", "..", file))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(dir, file), strings.Replace(string(content), "module github.com/flightzw/gorm-genkit", "module example.com/generated", 1))
				}
				cfg := config.Config{
					DB: "sqlite", DSN: dsn, OnlyModel: onlyModel,
					OutPath: filepath.Join(dir, "query"), ModelPkgName: filepath.Join(dir, "model"),
					WithDefaultQuery: true, FieldNullable: pointers, FieldCoverable: pointers,
					DataTypeMap: map[string]string{"integer": "uint32"},
					BoolColumns: map[string][]string{"users": {"active", "optional", "enabled", "deleted_at"}},
				}
				generate := func() error {
					t.Helper()
					content, err := yaml.Marshal(config.YAMLConfig{Version: "1", Database: &cfg})
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(dir, "gen.yml")
					writeFile(t, path, string(content))
					return run([]string{"-envFile=", "-c", path})
				}
				if err := generate(); err != nil {
					t.Fatal(err)
				}
				content, err := os.ReadFile(filepath.Join(dir, "model", "users.gen.go"))
				if err != nil {
					t.Fatal(err)
				}
				optionalType := "bool"
				if pointers {
					optionalType = "*bool"
				}
				for field, typ := range map[string]string{"ID": "uint32", "Active": "bool", "Optional": optionalType, "Enabled": optionalType, "DeletedAt": optionalType} {
					if !regexp.MustCompile(`\b` + field + `\s+` + regexp.QuoteMeta(typ) + "\\s+`").Match(content) {
						t.Fatalf("expected %s %s:\n%s", field, typ, content)
					}
				}
				other, err := os.ReadFile(filepath.Join(dir, "model", "others.gen.go"))
				if err != nil || !regexp.MustCompile(`\bActive\s+uint32\s+`).Match(other) {
					t.Fatalf("unselected field changed: %s, %v", other, err)
				}

				if !onlyModel {
					writeFile(t, filepath.Join(dir, "bool_test.go"), fmt.Sprintf(`package generated_test
import (
 "context"
 "testing"
 "example.com/generated/query"
 "gorm.io/driver/sqlite"
 "gorm.io/gorm"
)
func TestBoolQuery(t *testing.T) {
 db, err := gorm.Open(sqlite.Open(%q))
 if err != nil { t.Fatal(err) }
 sqlDB, _ := db.DB()
 defer sqlDB.Close()
 users := query.Use(db).User
 for _, active := range []bool{true, false} {
  rows, err := users.WithContext(context.Background()).Select(users.Active).Where(users.Active.Eq(active)).Find()
  if err != nil || len(rows) != 1 || rows[0].Active != active { t.Fatalf("rows=%%v err=%%v", rows, err) }
 }
}
`, dsn))
				}
				cmd := exec.Command("go", "test", "-mod=readonly", "./...")
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOPROXY=off", "GOWORK=off")
				if output, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("generated code: %v\n%s", err, output)
				}
				// Invalid schema references must fail before writing output.
				for _, tc := range []struct {
					columns map[string][]string
					tables  []string
					want    string
				}{
					{map[string][]string{"missing": {"active"}}, nil, "generation scope"},
					{map[string][]string{"users": {"missing"}}, nil, "does not exist"},
					{map[string][]string{"users": {"active"}}, []string{"others"}, "generation scope"},
				} {
					cfg.BoolColumns, cfg.Tables = tc.columns, tc.tables
					cfg.OutPath = filepath.Join(dir, "invalid", "query")
					cfg.ModelPkgName = filepath.Join(dir, "invalid", "model")
					if err := generate(); err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("want %q, got %v", tc.want, err)
					}
					if _, err := os.Stat(filepath.Join(dir, "invalid", "model", "users.gen.go")); !os.IsNotExist(err) {
						t.Fatalf("invalid configuration wrote a model: %v", err)
					}
				}
			})
		}
	}
}
