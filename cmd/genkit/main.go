// Command genkit generates GORM models and query code from a database schema.
// Adapted from https://github.com/go-gorm/gen/tree/master/tools/gentool (MIT).
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/flightzw/gorm-genkit/internal/config"
	"github.com/flightzw/gorm-genkit/internal/generate"
)

func run(args []string) error {
	cfg, err := parseArgs(flag.NewFlagSet("genkit", flag.ContinueOnError), args)
	if err != nil {
		return err
	}
	db, err := generate.Open(config.DBType(cfg.DB), cfg.DSN)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	defer sqlDB.Close()
	return generate.Generate(db, *cfg)
}

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}
