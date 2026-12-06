package generate

import (
	"reflect"
	"strings"
	"testing"

	"github.com/flightzw/gorm-genkit/internal/config"
)

func TestResolveRelations(t *testing.T) {
	// Names deliberately differ from GORM's defaults: resolution must use actual
	// model metadata rather than assuming a Go spelling for a database column.
	models := map[string]modelSchema{
		"users":  {columns: map[string]string{"id": "Key", "tenant_id": "TenantKey"}, fields: map[string]bool{"Key": true, "TenantKey": true}},
		"orders": {columns: map[string]string{"id": "ID", "user_id": "PurchaserID", "tenant_id": "TenantKey"}, fields: map[string]bool{"ID": true, "PurchaserID": true, "TenantKey": true}},
	}
	for _, kind := range []config.RelationType{config.HasOne, config.HasMany, config.BelongsTo} {
		t.Run(string(kind), func(t *testing.T) {
			r := config.RelationConfig{Table: "users", Field: "Orders", Type: kind, Target: "orders", ForeignKey: []string{"tenant_id", "user_id"}, References: []string{"tenant_id", "id"}}
			if kind == config.BelongsTo {
				r.Table, r.Target = "orders", "users"
				r.Field = "Buyer"
			}
			cfg := config.Config{Relations: []config.RelationConfig{r}}
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			plan, err := resolveRelations(cfg.Relations, models, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(plan) != 1 || !reflect.DeepEqual(plan[0].foreignKey, []string{"TenantKey", "PurchaserID"}) || !reflect.DeepEqual(plan[0].references, []string{"TenantKey", "Key"}) || !plan[0].pointer {
				t.Fatalf("unexpected plan: %+v", plan)
			}
			again, err := resolveRelations(cfg.Relations, models, nil)
			if err != nil || !reflect.DeepEqual(plan, again) {
				t.Fatalf("resolution changed its inputs: %+v %v", again, err)
			}
		})
	}
	// Each side of a many-to-many relation may have a different key arity.
	r := config.RelationConfig{Table: "users", Field: "Orders", Type: config.Many2Many, Target: "orders", ForeignKey: []string{"tenant_id", "id"}, References: []string{"id"}, JoinTable: "user_orders", JoinForeignKey: []string{"tenant_id", "user_id"}, JoinReferences: []string{"order_id"}}
	joins := map[string]joinSchema{"user_orders": {"tenant_id": {field: "TenantID", roundTrips: true}, "user_id": {field: "UserID", roundTrips: true}, "order_id": {field: "OrderID", roundTrips: true}}}
	cfg := config.Config{Relations: []config.RelationConfig{r}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	plan, err := resolveRelations(cfg.Relations, models, joins)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plan[0].joinForeignKey, []string{"TenantID", "UserID"}) || !reflect.DeepEqual(plan[0].joinReferences, []string{"OrderID"}) {
		t.Fatalf("unexpected join plan: %+v", plan)
	}
	for _, tc := range []struct {
		name   string
		modify func(*config.RelationConfig)
		want   string
	}{
		{"source", func(r *config.RelationConfig) { r.Table = "missing" }, ".table"},
		{"target", func(r *config.RelationConfig) { r.Target = "missing" }, ".target"},
		{"field", func(r *config.RelationConfig) { r.Field = "Key" }, ".field"},
		{"reserved", func(r *config.RelationConfig) { r.Field = "ALL" }, ".field"},
		{"foreign key", func(r *config.RelationConfig) { r.ForeignKey = []string{"absent"} }, ".foreignKey"},
		{"reference", func(r *config.RelationConfig) { r.References = []string{"absent"} }, ".references"},
		{"join", func(r *config.RelationConfig) { r.JoinTable = "absent" }, ".joinTable"},
		{"join column", func(r *config.RelationConfig) { r.JoinReferences = []string{"absent"} }, ".joinReferences"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := r
			tc.modify(&bad)
			_, err := resolveRelations([]config.RelationConfig{bad}, models, joins)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
	joins["user_orders"]["order_id"] = joinColumn{field: "OrderID", roundTrips: false}
	if _, err := resolveRelations(cfg.Relations, models, joins); err == nil || !strings.Contains(err.Error(), "cannot be represented") {
		t.Fatalf("expected join round-trip error: %v", err)
	}
}
