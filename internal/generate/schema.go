package generate

import (
	"fmt"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gorm.io/gorm"
)

func readJoinSchemas(db *gorm.DB, relations []config.RelationConfig) (map[string]joinSchema, error) {
	result := map[string]joinSchema{}
	for i, r := range relations {
		if r.Type != config.Many2Many {
			continue
		}
		if _, exists := result[r.JoinTable]; exists {
			continue
		}
		columns, err := db.Migrator().ColumnTypes(r.JoinTable)
		if err != nil {
			return nil, fmt.Errorf("database.relations[%d].joinTable: read table %q: %w", i, r.JoinTable, err)
		}
		shape := joinSchema{}
		used := map[string]string{}
		for _, column := range columns {
			name := db.NamingStrategy.SchemaName(column.Name())
			if previous, exists := used[name]; exists {
				return nil, fmt.Errorf("database.relations[%d].joinTable: columns %q and %q resolve to the same Go field %q", i, previous, column.Name(), name)
			}
			shape[column.Name()] = joinColumn{field: name, roundTrips: db.NamingStrategy.ColumnName(r.JoinTable, name) == column.Name()}
			used[name] = column.Name()
		}
		result[r.JoinTable] = shape
	}
	return result, nil
}
