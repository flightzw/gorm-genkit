package generate

import (
	"testing"

	"github.com/flightzw/gorm-genkit/internal/config"
)

func TestDialector(t *testing.T) {
	for _, db := range []config.DBType{config.MySQL, config.Postgres, config.SQLite, config.SQLServer, config.ClickHouse} {
		if _, err := dialectorFor(db, "test"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := dialectorFor("unknown", "test"); err == nil {
		t.Fatal("expected unsupported driver error")
	}
	if _, err := dialectorFor(config.SQLite, ""); err == nil {
		t.Fatal("expected empty DSN error")
	}
}
