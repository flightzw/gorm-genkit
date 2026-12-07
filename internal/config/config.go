// Package config loads and validates generator settings independently of GORM.
package config

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// DBType database type
type DBType string

const (
	// MySQL Gorm Drivers mysql || postgres || sqlite || sqlserver
	MySQL      DBType = "mysql"
	Postgres   DBType = "postgres"
	SQLite     DBType = "sqlite"
	SQLServer  DBType = "sqlserver"
	ClickHouse DBType = "clickhouse"
)
const (
	DefaultQueryPath = "./dao/query"
)

// Config contains settings shared by YAML and command-line input.
type Config struct {
	// These extensions are loaded exclusively from YAML; no flags are registered.
	Relations           []RelationConfig    `yaml:"relations"`
	BoolColumns         map[string][]string `yaml:"boolColumns"`
	DataTypeMap         map[string]string   `yaml:"dataTypeMap"`
	SoftDelete          *SoftDeleteConfig   `yaml:"softDelete"`
	ImportPkgPaths      []string            `yaml:"importPkgPaths"`
	DSN                 string              `yaml:"dsn"`          // consult[https://gorm.io/docs/connecting_to_the_database.html]"
	DB                  string              `yaml:"db"`           // input mysql or postgres or sqlite or sqlserver. consult[https://gorm.io/docs/connecting_to_the_database.html]
	Tables              []string            `yaml:"tables"`       // enter the required data table or leave it blank
	OnlyModel           bool                `yaml:"onlyModel"`    // only generate model
	OutPath             string              `yaml:"outPath"`      // specify a directory for output
	OutFile             string              `yaml:"outFile"`      // query code file name, default: gen.go
	WithUnitTest        bool                `yaml:"withUnitTest"` // generate unit test for query code
	UnitTestTemplate    string              `yaml:"unitTestTemplate"`
	ModelPkgName        string              `yaml:"modelPkgName"`        // generated model code's package name
	FieldNullable       bool                `yaml:"fieldNullable"`       // generate with pointer when field is nullable
	FieldCoverable      bool                `yaml:"fieldCoverable"`      // generate with pointer when field has default value
	FieldWithIndexTag   bool                `yaml:"fieldWithIndexTag"`   // generate field with gorm index tag
	FieldWithTypeTag    bool                `yaml:"fieldWithTypeTag"`    // generate field with gorm column type tag
	FieldWithDefaultTag bool                `yaml:"fieldWithDefaultTag"` // generate field with gorm default tag
	FieldSignable       bool                `yaml:"fieldSignable"`       // detect integer field's unsigned type, adjust generated data type
	WithDefaultQuery    bool                `yaml:"withDefaultQuery"`    // create default query in generated code
	WithoutContext      bool                `yaml:"withoutContext"`      // generate code without context constrain
	WithQueryInterface  bool                `yaml:"withQueryInterface"`  // generate code with exported interface object
	WithGeneric         bool                `yaml:"withGeneric"`         // generate code with generic
	UseAny              bool                `yaml:"useAny"`              // emit "any" instead of "interface{}" in generated code (requires Go 1.18+)
}

func (c *Config) ApplyDefaults() {
	if c == nil {
		return
	}
	if c.DB == "" {
		c.DB = string(MySQL)
	}
	if c.OutPath == "" {
		c.OutPath = DefaultQueryPath
	}
	if c.SoftDelete == nil {
		c.SoftDelete = &SoftDeleteConfig{Column: "deleted_at", Type: "gorm.DeletedAt"}
	}
	if len(c.Tables) == 0 {
		return
	}

	tableList := make([]string, 0, len(c.Tables))
	for _, tableName := range c.Tables {
		_tableName := strings.TrimSpace(tableName) // trim leading and trailing space in tableName
		if _tableName == "" {                      // skip empty tableName
			continue
		}
		tableList = append(tableList, _tableName)
	}
	c.Tables = tableList
	return
}

// YAMLConfig is yaml config struct
type YAMLConfig struct {
	Version  string  `yaml:"version"`  //
	Database *Config `yaml:"database"` //
}

// SoftDeleteConfig overrides a database column's final generated Go type.
type SoftDeleteConfig struct {
	Column string `yaml:"column"`
	Type   string `yaml:"type"`
}

func (c *SoftDeleteConfig) ColumnName() string {
	if c.Column == "" {
		return "deleted_at"
	}
	return c.Column
}

func validateGoType(name, goType string) error {
	// Parsing a declaration rejects calls and literals while allowing Go types.
	file, err := parser.ParseFile(token.NewFileSet(), "type.go", "package model\ntype mappedType "+goType, parser.AllErrors|parser.ParseComments)
	if err != nil {
		return fmt.Errorf("%s: invalid Go type %q: %w", name, goType, err)
	}
	if len(file.Decls) != 1 || len(file.Decls[0].(*ast.GenDecl).Specs) != 1 || len(file.Comments) != 0 {
		return fmt.Errorf("%s: expected a single Go type without comments", name)
	}
	if file.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Assign.IsValid() {
		return fmt.Errorf("%s: expected a Go type expression, not an alias declaration", name)
	}
	return nil
}

// validateTypes checks syntax without resolving packages in the target project.
func (c *Config) validateTypes() error {
	for dbType, goType := range c.DataTypeMap {
		if strings.TrimSpace(dbType) == "" || dbType != strings.TrimSpace(dbType) {
			return fmt.Errorf("dataTypeMap: database type %q must be nonempty and have no surrounding whitespace", dbType)
		}
		if err := validateGoType(fmt.Sprintf("dataTypeMap[%q]", dbType), goType); err != nil {
			return err
		}
	}
	if c.SoftDelete != nil {
		if column := c.SoftDelete.ColumnName(); strings.TrimSpace(column) == "" || strings.TrimSpace(column) != column {
			return fmt.Errorf("softDelete.column: column must be nonempty and have no surrounding whitespace")
		}
		if err := validateGoType("softDelete.type", c.SoftDelete.Type); err != nil {
			return err
		}
	}
	for _, path := range c.ImportPkgPaths {
		if strings.TrimSpace(path) == "" {
			return fmt.Errorf("importPkgPaths: package path cannot be empty")
		}
		file, err := parser.ParseFile(token.NewFileSet(), "import.go", "package model\nimport "+quoteImport(path), parser.AllErrors|parser.ParseComments)
		if err != nil {
			return fmt.Errorf("importPkgPaths: invalid import %q: %w", path, err)
		}
		if len(file.Decls) != 1 || len(file.Imports) != 1 || len(file.Comments) != 0 {
			return fmt.Errorf("importPkgPaths: expected a single package import in %q", path)
		}
	}
	return nil
}

func quoteImport(path string) string {
	path = strings.TrimSpace(path)
	if path[0] != '"' && path[len(path)-1] != '"' {
		return `"` + path + `"`
	}
	return path
}

// Validate checks configuration syntax without reading the database.
func (c *Config) Validate() error {
	if err := c.validateBoolColumns(); err != nil {
		return err
	}
	if err := c.validateRelations(); err != nil {
		return err
	}
	return c.validateTypes()
}

// Resolve applies environment settings and defaults, then validates both CLI
// and YAML configuration through the same path.
func (c *Config) Resolve() error {
	if err := c.resolveConnectionEnv(); err != nil {
		return err
	}
	c.ApplyDefaults()
	return c.Validate()
}
