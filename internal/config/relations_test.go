package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
func TestRelationConfigValidation(t *testing.T) {
	for _, tc := range []struct{ name, relation, want string }{
		{"valid", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id]}`, ""},
		{"invalid type", `{table: orders, field: User, type: other, target: users, foreignKey: [user_id], references: [id]}`, ".type"},
		{"unexported", `{table: orders, field: user, type: belongsTo, target: users, foreignKey: [user_id], references: [id]}`, ".field"},
		{"empty table", `{field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id]}`, ".table"},
		{"empty target", `{table: orders, field: User, type: belongsTo, foreignKey: [user_id], references: [id]}`, ".target"},
		{"missing keys", `{table: orders, field: User, type: belongsTo, target: users}`, ".foreignKey"},
		{"duplicate key", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id, user_id], references: [id, id]}`, ".foreignKey"},
		{"length", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id, tenant_id]}`, "equal lengths"},
		{"unexpected join", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id], joinTable: other}`, "join options"},
		{"missing join", `{table: users, field: Roles, type: many2many, target: roles, foreignKey: [id], references: [id]}`, ".joinTable"},
		{"join lengths", `{table: users, field: Roles, type: many2many, target: roles, foreignKey: [id], references: [id], joinTable: user_roles, joinForeignKey: [tenant_id, user_id], joinReferences: [role_id]}`, "lengths"},
		{"unknown option", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id], typo: true}`, "field typo"},
		{"bad pointer", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id], pointer: unknown}`, "bool"},
		{"bad tag", `{table: orders, field: User, type: belongsTo, target: users, foreignKey: [user_id], references: [id], jsonTag: 'bad"tag'}`, ".jsonTag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "gen.yml")
			writeFile(t, path, "database:\n  relations:\n    - "+tc.relation+"\n")
			_, err := Load(path)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
	base := RelationConfig{Table: "users", Field: "Manager", Target: "users", Type: "belongsTo", ForeignKey: []string{"manager_id"}, References: []string{"id"}}
	if err := (&Config{Relations: []RelationConfig{base, base}}).validateRelations(); err == nil {
		t.Fatal("expected duplicate error")
	}
	value := false
	base.Pointer = &value
	if err := (&Config{Relations: []RelationConfig{base}}).validateRelations(); err == nil {
		t.Fatal("expected recursive value error")
	}
	other := base
	other.Table = "managers"
	other.Target = "users"
	base.Target = "managers"
	if err := (&Config{Relations: []RelationConfig{base, other}}).validateRelations(); err == nil {
		t.Fatal("expected indirect recursive value error")
	}
	other.Type = "hasMany"
	if err := (&Config{Relations: []RelationConfig{base, other}}).validateRelations(); err != nil {
		t.Fatal(err)
	}
}
