package generate

import (
	"reflect"
	"strings"

	"github.com/flightzw/gorm-genkit/internal/config"
	"gorm.io/gen"
	"gorm.io/gen/field"
)

// Derive promoted method names from Gen's actual method sets, so upgrades do
// not silently make the hand-maintained list incomplete. The remaining names
// belong to generated query structs or their embedded fields.
var reservedQueryNames = func() map[string]bool {
	names := map[string]bool{
		"ALL": true, "GetFieldByName": true, "Table": true, "Hints": true,
		"UnderlyingDO": true, "DO": true, "IWithDO": true, "WithDO": true,
	}
	for _, typ := range []reflect.Type{reflect.TypeFor[*gen.DO](), reflect.TypeFor[gen.IGenericsDo[any, any]]()} {
		for i := 0; i < typ.NumMethod(); i++ {
			names[typ.Method(i).Name] = true
		}
	}
	return names
}()

func reservedRelationField(name string) bool { return reservedQueryNames[name] }

// ApplyBasic always escapes these three names. WithoutContext's larger set is
// handled by Gen's public ReviseFieldName before this function is called.
func escapeQueryField(name string) string {
	switch name {
	case "Alias", "TableName", "WithContext":
		return name + "_"
	}
	return name
}

func genRelationType(kind config.RelationType) field.RelationshipType {
	switch kind {
	case config.BelongsTo:
		return field.BelongsTo
	case config.HasOne:
		return field.HasOne
	case config.HasMany:
		return field.HasMany
	case config.Many2Many:
		return field.Many2Many
	default:
		panic("unvalidated relationship type")
	}
}

func relateConfig(plan relationPlan) *field.RelateConfig {
	tags := field.GormTag{
		"foreignKey": {strings.Join(plan.foreignKey, ",")},
		"references": {strings.Join(plan.references, ",")},
	}
	if plan.kind == config.Many2Many {
		tags["many2many"] = []string{plan.joinTable}
		tags["joinForeignKey"] = []string{strings.Join(plan.joinForeignKey, ",")}
		tags["joinReferences"] = []string{strings.Join(plan.joinReferences, ",")}
	}
	cfg := &field.RelateConfig{GORMTag: tags, JSONTag: plan.jsonTag}
	if plan.kind == config.HasMany || plan.kind == config.Many2Many {
		cfg.RelateSlicePointer = plan.pointer
		cfg.RelateSlice = !plan.pointer
	} else {
		cfg.RelatePointer = plan.pointer
	}
	return cfg
}

type genModel struct {
	create func(relationPlan) gen.Field
	append func(gen.Field)
}

type modelRegistry struct {
	models  []interface{}
	entries map[string]genModel
	schema  map[string]modelSchema
}

func (r *modelRegistry) applyRelations(plan []relationPlan) {
	// Build all direct fields against the base models before attaching any. This
	// avoids copying child relations in an order-dependent way for cyclic graphs.
	fields := make([]gen.Field, len(plan))
	for i, relation := range plan {
		fields[i] = r.entries[relation.target].create(relation)
	}
	for i, relation := range plan {
		r.entries[relation.source].append(fields[i])
	}
}
