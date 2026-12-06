package config

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

// RelationConfig declares one directed association. Keys are database column
// names; only Field is a Go identifier. No database constraint is required.
type RelationConfig struct {
	Table          string       `yaml:"table"`
	Field          string       `yaml:"field"`
	Type           RelationType `yaml:"type"`
	Target         string       `yaml:"target"`
	ForeignKey     []string     `yaml:"foreignKey"`
	References     []string     `yaml:"references"`
	Pointer        *bool        `yaml:"pointer,omitempty"`
	JSONTag        string       `yaml:"jsonTag,omitempty"`
	JoinTable      string       `yaml:"joinTable,omitempty"`
	JoinForeignKey []string     `yaml:"joinForeignKey,omitempty"`
	JoinReferences []string     `yaml:"joinReferences,omitempty"`
}

// RelationType identifies a directed model association.
type RelationType string

const (
	BelongsTo RelationType = "belongsTo"
	HasOne    RelationType = "hasOne"
	HasMany   RelationType = "hasMany"
	Many2Many RelationType = "many2many"
)

func (r RelationConfig) PointerEnabled() bool { return r.Pointer == nil || *r.Pointer }

func (c *Config) validateRelations() error {
	seen := map[string]bool{}
	for i, r := range c.Relations {
		path := fmt.Sprintf("database.relations[%d]", i)
		for _, pair := range []struct{ name, value string }{{"table", r.Table}, {"target", r.Target}} {
			if pair.value == "" || strings.TrimSpace(pair.value) != pair.value {
				return fmt.Errorf("%s.%s: must be nonempty without surrounding whitespace", path, pair.name)
			}
		}
		if !token.IsIdentifier(r.Field) || !ast.IsExported(r.Field) {
			return fmt.Errorf("%s.field: %q must be an exported Go identifier", path, r.Field)
		}
		key := r.Table + "\x00" + r.Field
		if seen[key] {
			return fmt.Errorf("%s.field: duplicate association %s.%s", path, r.Table, r.Field)
		}
		seen[key] = true
		if r.Type != BelongsTo && r.Type != HasOne && r.Type != HasMany && r.Type != Many2Many {
			return fmt.Errorf("%s.type: unsupported relationship %q", path, r.Type)
		}
		type keyColumns struct {
			name    string
			columns []string
		}
		keys := []keyColumns{{"foreignKey", r.ForeignKey}, {"references", r.References}}
		if r.Type == Many2Many {
			if r.JoinTable == "" || strings.TrimSpace(r.JoinTable) != r.JoinTable || strings.ContainsAny(r.JoinTable, ";\"`\r\n\\") {
				return fmt.Errorf("%s.joinTable: a valid nonempty join table is required", path)
			}
			keys = append(keys, keyColumns{"joinForeignKey", r.JoinForeignKey}, keyColumns{"joinReferences", r.JoinReferences})
			if len(r.ForeignKey) != len(r.JoinForeignKey) || len(r.References) != len(r.JoinReferences) {
				return fmt.Errorf("%s: join key lengths must match their respective source and target keys", path)
			}
		} else {
			if r.JoinTable != "" || len(r.JoinForeignKey) > 0 || len(r.JoinReferences) > 0 {
				return fmt.Errorf("%s: join options require type many2many", path)
			}
			if len(r.ForeignKey) != len(r.References) {
				return fmt.Errorf("%s: foreignKey and references must have equal lengths", path)
			}
		}
		for _, k := range keys {
			if len(k.columns) == 0 {
				return fmt.Errorf("%s.%s: at least one column is required", path, k.name)
			}
			seenColumns := map[string]bool{}
			for _, column := range k.columns {
				if column == "" || strings.TrimSpace(column) != column || seenColumns[column] {
					return fmt.Errorf("%s.%s: empty, whitespace-padded or duplicate column %q", path, k.name, column)
				}
				seenColumns[column] = true
			}
		}
		// Gen writes tag values into Go struct literals without escaping them.
		if strings.ContainsAny(r.JSONTag, "\"`\r\n\\") {
			return fmt.Errorf("%s.jsonTag: invalid struct tag characters", path)
		}
	}
	return validateValueRelationCycles(c.Relations)
}

func validateValueRelationCycles(relations []RelationConfig) error {
	edges := map[string][]string{}
	for _, r := range relations {
		if !r.PointerEnabled() && (r.Type == HasOne || r.Type == BelongsTo) {
			edges[r.Table] = append(edges[r.Table], r.Target)
		}
	}
	state := map[string]int{}
	var visit func(string) error
	visit = func(table string) error {
		if state[table] == 1 {
			return fmt.Errorf("database.relations: recursive value associations involving %q; use pointer: true", table)
		}
		if state[table] == 2 {
			return nil
		}
		state[table] = 1
		for _, target := range edges[table] {
			if err := visit(target); err != nil {
				return err
			}
		}
		state[table] = 2
		return nil
	}
	for _, r := range relations {
		if err := visit(r.Table); err != nil {
			return err
		}
	}
	return nil
}
