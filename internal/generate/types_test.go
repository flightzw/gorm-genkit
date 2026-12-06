package generate

import (
	"testing"

	"github.com/flightzw/gorm-genkit/internal/config"
)

func TestTimeColumn(t *testing.T) {
	for _, tc := range []struct {
		db   config.DBType
		typ  string
		want bool
	}{
		{config.MySQL, "DATETIME(6)", true},
		{config.MySQL, "timestamp", true},
		{config.MySQL, "DATE", true},
		{config.MySQL, "TIME", false},
		{config.MySQL, "bigint", false},
		{config.MySQL, "varchar(255)", false},
		{config.Postgres, "timestamptz", true},
		{config.Postgres, "timestamp with time zone", true},
		{config.Postgres, "timestamp(6) without time zone", true},
		{config.Postgres, "timetz", false},
		{config.Postgres, "timestamp[]", false},
		{config.Postgres, "timestamp(6)[]", false},
		{config.SQLServer, "datetime2(7)", true},
		{config.SQLServer, "smalldatetime", true},
		{config.SQLServer, "datetimeoffset", true},
		{config.SQLServer, "timestamp", false},
		{config.SQLServer, "rowversion", false},
		{config.SQLite, "datetime", true},
		{config.SQLite, "integer", false},
		{config.SQLite, "text", false},
		{config.ClickHouse, "Nullable(DateTime64(3, 'UTC'))", true},
		{config.ClickHouse, "LowCardinality(Nullable(Date32))", true},
		{config.ClickHouse, "UInt64", false},
		{config.ClickHouse, "Array(DateTime)", false},
		{config.ClickHouse, "Nullable(UInt64)", false},
		{config.MySQL, "unknown", false},
	} {
		t.Run(string(tc.db)+"/"+tc.typ, func(t *testing.T) {
			if got := isTimeColumn(tc.db, tc.typ); got != tc.want {
				t.Fatalf("isTimeColumn(%q, %q) = %v, want %v", tc.db, tc.typ, got, tc.want)
			}
		})
	}
}
