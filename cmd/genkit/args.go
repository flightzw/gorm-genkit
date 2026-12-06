package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/flightzw/gorm-genkit/internal/config"
)

func parseArgs(fs *flag.FlagSet, args []string) (*config.Config, error) {
	if fs == nil {
		return nil, fmt.Errorf("flag set cannot be nil")
	}
	var configPath, tableList, envFile string
	params := &config.Config{}
	fs.StringVar(&configPath, "c", "", "path to gen.yml (takes precedence over generation flags)")
	fs.StringVar(&envFile, "envFile", ".env", "dotenv file path; empty disables file loading")
	fs.StringVar(&params.DSN, "dsn", "", "database connection string")
	fs.StringVar(&params.DB, "db", "", "mysql|postgres|sqlite|sqlserver|clickhouse (default mysql)")
	fs.StringVar(&params.OutPath, "outPath", config.DefaultQueryPath, "query output directory")
	fs.StringVar(&params.OutFile, "outFile", "", "query code file name, default: gen.go")
	fs.StringVar(&params.UnitTestTemplate, "unitTestTemplate", "", "custom unit test template file path")
	fs.StringVar(&params.ModelPkgName, "modelPkgName", "", "generated model package name or path")
	fs.StringVar(&tableList, "tables", "", "comma-separated tables, or empty for all")
	fs.BoolVar(&params.OnlyModel, "onlyModel", false, "only generate models")
	fs.BoolVar(&params.WithUnitTest, "withUnitTest", false, "generate query unit tests")
	fs.BoolVar(&params.FieldNullable, "fieldNullable", false, "generate pointers for nullable fields")
	fs.BoolVar(&params.FieldCoverable, "fieldCoverable", false, "generate pointers for fields with defaults")
	fs.BoolVar(&params.FieldWithIndexTag, "fieldWithIndexTag", false, "generate GORM index tags")
	fs.BoolVar(&params.FieldWithTypeTag, "fieldWithTypeTag", false, "generate GORM column type tags")
	fs.BoolVar(&params.FieldWithDefaultTag, "fieldWithDefaultTag", false, "generate GORM default tags")
	fs.BoolVar(&params.FieldSignable, "fieldSignable", false, "detect unsigned integer fields")
	fs.BoolVar(&params.WithDefaultQuery, "withDefaultQuery", false, "create the default query object")
	fs.BoolVar(&params.WithoutContext, "withoutContext", false, "generate APIs without context")
	fs.BoolVar(&params.WithQueryInterface, "withQueryInterface", false, "generate query interfaces")
	fs.BoolVar(&params.WithGeneric, "withGeneric", false, "generate generic APIs")
	fs.BoolVar(&params.UseAny, "useAny", false, "emit any instead of interface{}")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() != 0 {
		return nil, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	var explicitEnvFile bool
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "envFile" {
			explicitEnvFile = true
		}
	})
	if err := config.LoadEnvFile(envFile, explicitEnvFile); err != nil {
		return nil, err
	}
	if configPath != "" {
		var err error
		params, err = config.Load(configPath)
		if err != nil {
			return nil, err
		}
	} else if tableList != "" {
		params.Tables = strings.Split(tableList, ",")
	}
	if err := params.Resolve(); err != nil {
		return nil, err
	}
	return params, nil
}
