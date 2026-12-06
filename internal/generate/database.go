package generate

import (
	"fmt"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gorm.io/driver/clickhouse"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func dialectorFor(t config.DBType, dsn string) (gorm.Dialector, error) {
	if dsn == "" {
		return nil, fmt.Errorf("dsn cannot be empty")
	}

	switch t {
	case config.MySQL:
		return mysql.Open(dsn), nil
	case config.Postgres:
		return postgres.Open(dsn), nil
	case config.SQLite:
		return sqlite.Open(dsn), nil
	case config.SQLServer:
		return sqlserver.Open(dsn), nil
	case config.ClickHouse:
		return clickhouse.Open(dsn), nil
	default:
		return nil, fmt.Errorf("unknown db %q (supported: mysql, postgres, sqlite, sqlserver, clickhouse)", t)
	}
}

// Open connects to a supported database. The caller owns the connection lifetime.
func Open(t config.DBType, dsn string) (*gorm.DB, error) {
	dialector, err := dialectorFor(t, dsn)
	if err != nil {
		return nil, err
	}
	return gorm.Open(dialector)
}
