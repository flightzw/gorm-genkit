package generate

import (
	"go/ast"
	"go/parser"
	"strings"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gorm.io/gen"
	"gorm.io/gorm"
)

// A custom type can implement integer/flag soft deletion, so only the built-in
// time-based type requires this check. Unresolved custom types stay explicit.
func isGormDeletedAt(goType string) bool {
	expr, err := parser.ParseExpr(goType)
	if err != nil {
		return false
	}
	for {
		switch node := expr.(type) {
		case *ast.ParenExpr:
			expr = node.X
		case *ast.StarExpr:
			expr = node.X
		default:
			selector, ok := expr.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			pkg, ok := selector.X.(*ast.Ident)
			return ok && pkg.Name == "gorm" && selector.Sel.Name == "DeletedAt"
		}
	}
}

// Use the native database type, before any dataTypeMap conversion. SQL Server's
// timestamp is a binary rowversion, and SQL TIME lacks the date needed here.
func isTimeColumn(db config.DBType, databaseType string) bool {
	name := strings.ToLower(strings.TrimSpace(databaseType))
	if strings.Contains(name, "[") {
		return false
	}
	if db == config.ClickHouse {
		for {
			if (strings.HasPrefix(name, "nullable(") || strings.HasPrefix(name, "lowcardinality(")) && strings.HasSuffix(name, ")") {
				name = strings.TrimSpace(name[strings.IndexByte(name, '(')+1 : len(name)-1])
			} else {
				break
			}
		}
	}
	if i := strings.IndexByte(name, '('); i >= 0 {
		name = strings.TrimSpace(name[:i])
	}
	switch db {
	case config.MySQL, config.SQLite:
		return name == "date" || name == "datetime" || name == "timestamp"
	case config.Postgres:
		return name == "date" || name == "timestamp" || name == "timestamptz" || name == "timestamp with time zone" || name == "timestamp without time zone"
	case config.SQLServer:
		return name == "date" || name == "datetime" || name == "datetime2" || name == "smalldatetime" || name == "datetimeoffset"
	case config.ClickHouse:
		return name == "date" || name == "date32" || name == "datetime" || name == "datetime64"
	default:
		return false
	}
}

func softDeleteField(c config.Config, field gen.Field) gen.Field {
	if c.SoftDelete == nil || field.ColumnName != c.SoftDelete.ColumnName() {
		return field
	}
	if isGormDeletedAt(c.SoftDelete.Type) && (field.Column == nil || !isTimeColumn(config.DBType(c.DB), field.Column.DatabaseTypeName())) {
		if field.Column != nil && field.Type == "gorm.DeletedAt" {
			// Gen itself promotes deleted_at + time.Time to gorm.DeletedAt
			// before field options run. Recompute only the fallback type with
			// that name-based special case disabled, retaining map and pointer rules.
			column := *field.Column
			column.ColumnType = regularColumn{column.ColumnType}
			field.Type = column.ToField(c.FieldNullable, c.FieldCoverable, c.FieldSignable, c.FieldWithDefaultTag).Type
		}
		return field
	}
	field.Type = c.SoftDelete.Type
	return field
}

type columnMetadata = gorm.ColumnType

type regularColumn struct{ columnMetadata }

func (regularColumn) Name() string { return "__genkit_regular_column" }

func dataTypeMapping(c config.Config) map[string]func(gorm.ColumnType) string {
	mapping := make(map[string]func(gorm.ColumnType) string, len(c.DataTypeMap))
	for dbType, goType := range c.DataTypeMap {
		mapping[dbType] = func(gorm.ColumnType) string { return goType }
	}
	return mapping
}
