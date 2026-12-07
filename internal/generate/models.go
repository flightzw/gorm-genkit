package generate

import (
	"fmt"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func generateModels(g *gen.Generator, db *gorm.DB, cfg config.Config) (*modelRegistry, error) {
	tables := cfg.Tables
	if len(tables) == 0 {
		var err error
		tables, err = db.Migrator().GetTables()
		if err != nil {
			return nil, fmt.Errorf("GORM migrator get all tables fail: %w", err)
		}
	}
	registry := &modelRegistry{
		models:  make([]interface{}, 0, len(tables)),
		entries: make(map[string]genModel, len(tables)),
		schema:  make(map[string]modelSchema, len(tables)),
	}
	modelNames := make(map[string]string, len(tables))
	for table := range cfg.BoolColumns {
		found := false
		for _, selected := range tables {
			if selected == table {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("boolColumns[%q]: table is not in the generation scope", table)
		}
	}
	for _, table := range tables {
		meta := g.GenerateModel(table)
		if meta == nil {
			return nil, fmt.Errorf("table %q produced no model", table)
		}
		for _, column := range cfg.BoolColumns[table] {
			found := false
			for _, f := range meta.Fields {
				if f.ColumnName == column && f.Column != nil {
					// Recompute from the database column so pointer rules do not
					// depend on an earlier custom or soft-delete type mapping.
					boolColumn := *f.Column
					boolColumn.SetDataTypeMap(map[string]func(gorm.ColumnType) string{
						boolColumn.DatabaseTypeName(): func(gorm.ColumnType) string { return "bool" },
					})
					f.Type = boolColumn.ToField(cfg.FieldNullable, cfg.FieldCoverable, cfg.FieldSignable, cfg.FieldWithDefaultTag).Type
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("boolColumns[%q]: column %q does not exist", table, column)
			}
		}
		if previous, exists := modelNames[meta.ModelStructName]; exists {
			return nil, fmt.Errorf("tables %q and %q generate the same model %q", previous, table, meta.ModelStructName)
		}
		modelNames[meta.ModelStructName] = table
		registry.models = append(registry.models, meta)
		if len(cfg.Relations) == 0 {
			continue
		}
		// Normalize before resolving column references so tags contain final names.
		if !cfg.OnlyModel {
			if cfg.WithoutContext {
				meta.ReviseFieldName()
			}
			for _, f := range meta.Fields {
				f.Name = escapeQueryField(f.Name)
			}
		}
		shape := modelSchema{columns: map[string]string{}, fields: map[string]bool{}}
		for _, f := range meta.Fields {
			if f.ColumnName != "" {
				shape.columns[f.ColumnName] = f.Name
			}
			shape.fields[f.Name] = true
		}
		registry.schema[table] = shape
		// Gen returns a type in its internal package. Inferred types and callbacks
		// keep that dependency encapsulated without importing forbidden packages.
		registry.entries[table] = genModel{
			create: func(plan relationPlan) gen.Field {
				return gen.FieldRelate(genRelationType(plan.kind), plan.field, meta, relateConfig(plan))(nil)
			},
			append: func(f gen.Field) { meta.Fields = append(meta.Fields, f) },
		}
	}
	return registry, nil
}
