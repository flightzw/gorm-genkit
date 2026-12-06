package generate

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/flightzw/gorm-genkit/internal/config"
)

// These snapshots contain only the information needed to resolve associations.
// Resolution does not read the database or modify generator metadata.
type modelSchema struct {
	columns map[string]string
	fields  map[string]bool
}

type joinColumn struct {
	field      string
	roundTrips bool
}

type joinSchema map[string]joinColumn

type relationPlan struct {
	source, target, field          string
	kind                           config.RelationType
	pointer                        bool
	jsonTag                        string
	foreignKey, references         []string
	joinTable                      string
	joinForeignKey, joinReferences []string
}

func resolveRelationKeys(path, table string, columns []string, names map[string]string) ([]string, error) {
	result := make([]string, len(columns))
	for i, column := range columns {
		name, ok := names[column]
		if !ok {
			return nil, fmt.Errorf("%s: column %q does not exist in table %q", path, column, table)
		}
		if !token.IsIdentifier(name) || !ast.IsExported(name) {
			return nil, fmt.Errorf("%s: column %q resolves to invalid Go field %q", path, column, name)
		}
		result[i] = name
	}
	return result, nil
}

func resolveJoinKeys(path, table string, columns []string, shape joinSchema) ([]string, error) {
	names := make(map[string]string, len(columns))
	for _, column := range columns {
		value, ok := shape[column]
		if !ok {
			return nil, fmt.Errorf("%s: column %q does not exist in table %q", path, column, table)
		}
		if !value.roundTrips {
			return nil, fmt.Errorf("%s: column %q cannot be represented by GORM's implicit join model", path, column)
		}
		names[column] = value.field
	}
	return resolveRelationKeys(path, table, columns, names)
}

// resolveRelations accepts statically validated configuration and immutable
// schema snapshots, returning a complete plan before any model is modified.
func resolveRelations(relations []config.RelationConfig, models map[string]modelSchema, joins map[string]joinSchema) ([]relationPlan, error) {
	plan := make([]relationPlan, 0, len(relations))
	for i, r := range relations {
		path := fmt.Sprintf("database.relations[%d]", i)
		source, ok := models[r.Table]
		if !ok {
			return nil, fmt.Errorf("%s.table: table %q is outside the generation scope", path, r.Table)
		}
		if _, ok := models[r.Target]; !ok {
			return nil, fmt.Errorf("%s.target: table %q is outside the generation scope", path, r.Target)
		}
		if source.fields[r.Field] || reservedRelationField(r.Field) {
			return nil, fmt.Errorf("%s.field: %q conflicts with an existing model or query member", path, r.Field)
		}
		foreignTable, referenceTable := r.Table, r.Target
		if r.Type == config.HasOne || r.Type == config.HasMany {
			foreignTable, referenceTable = r.Target, r.Table
		}
		fk, err := resolveRelationKeys(path+".foreignKey", foreignTable, r.ForeignKey, models[foreignTable].columns)
		if err != nil {
			return nil, err
		}
		refs, err := resolveRelationKeys(path+".references", referenceTable, r.References, models[referenceTable].columns)
		if err != nil {
			return nil, err
		}
		resolved := relationPlan{source: r.Table, target: r.Target, field: r.Field, kind: r.Type, pointer: r.PointerEnabled(), jsonTag: r.JSONTag, foreignKey: fk, references: refs, joinTable: r.JoinTable}
		if r.Type == config.Many2Many {
			shape, ok := joins[r.JoinTable]
			if !ok {
				return nil, fmt.Errorf("%s.joinTable: missing schema for table %q", path, r.JoinTable)
			}
			resolved.joinForeignKey, err = resolveJoinKeys(path+".joinForeignKey", r.JoinTable, r.JoinForeignKey, shape)
			if err != nil {
				return nil, err
			}
			resolved.joinReferences, err = resolveJoinKeys(path+".joinReferences", r.JoinTable, r.JoinReferences, shape)
			if err != nil {
				return nil, err
			}
		}
		plan = append(plan, resolved)
	}
	return plan, nil
}
