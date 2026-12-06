// Package generate adapts database metadata and configuration to GORM Gen.
package generate

import (
	"fmt"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gorm.io/gen"
	"gorm.io/gorm"
)

// Generate validates settings and writes models and optional query code. It
// reads database metadata but does not migrate or create database constraints.
// The caller owns db and must keep it open for the duration of this call.
func Generate(db *gorm.DB, cfg config.Config) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("generate code: %v", value)
		}
	}()
	if db == nil {
		return fmt.Errorf("database cannot be nil")
	}
	cfg.ApplyDefaults()
	if err := cfg.Validate(); err != nil {
		return err
	}
	var generateMode gen.GenerateMode
	if cfg.WithDefaultQuery {
		generateMode |= gen.WithDefaultQuery
	}
	if cfg.WithoutContext {
		generateMode |= gen.WithoutContext
	}
	if cfg.WithQueryInterface {
		generateMode |= gen.WithQueryInterface
	}
	if cfg.WithGeneric {
		generateMode |= gen.WithGeneric
	}

	g := gen.NewGenerator(gen.Config{
		OutPath:             cfg.OutPath,
		OutFile:             cfg.OutFile,
		ModelPkgPath:        cfg.ModelPkgName,
		WithUnitTest:        cfg.WithUnitTest,
		UnitTestTemplate:    cfg.UnitTestTemplate,
		FieldNullable:       cfg.FieldNullable,
		FieldCoverable:      cfg.FieldCoverable,
		FieldWithIndexTag:   cfg.FieldWithIndexTag,
		FieldWithTypeTag:    cfg.FieldWithTypeTag,
		FieldWithDefaultTag: cfg.FieldWithDefaultTag,
		FieldSignable:       cfg.FieldSignable,
		UseAny:              cfg.UseAny,
		Mode:                generateMode,
	})

	g.UseDB(db)
	g.WithDataTypeMap(dataTypeMapping(cfg))
	g.WithImportPkgPath(cfg.ImportPkgPaths...)
	if cfg.SoftDelete != nil {
		g.WithOpts(gen.FieldModify(func(f gen.Field) gen.Field { return softDeleteField(cfg, f) }))
	}

	registry, err := generateModels(g, db, cfg)
	if err != nil {
		return fmt.Errorf("get table models: %w", err)
	}
	if len(cfg.Relations) > 0 {
		joins, err := readJoinSchemas(db, cfg.Relations)
		if err != nil {
			return err
		}
		plan, err := resolveRelations(cfg.Relations, registry.schema, joins)
		if err != nil {
			return err
		}
		registry.applyRelations(plan)
	}
	models := registry.models

	if !cfg.OnlyModel {
		g.ApplyBasic(models...)
	}

	g.Execute()
	return nil
}
