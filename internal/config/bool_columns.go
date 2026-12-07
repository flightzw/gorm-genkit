package config

import (
	"fmt"
	"strings"
)

func (c *Config) validateBoolColumns() error {
	for table, columns := range c.BoolColumns {
		if table == "" || strings.TrimSpace(table) != table {
			return fmt.Errorf("boolColumns: table %q must be nonempty and have no surrounding whitespace", table)
		}
		if len(columns) == 0 {
			return fmt.Errorf("boolColumns[%q]: expected at least one column", table)
		}
		seen := make(map[string]bool, len(columns))
		for i, column := range columns {
			if column == "" || strings.TrimSpace(column) != column {
				return fmt.Errorf("boolColumns[%q][%d]: column must be nonempty and have no surrounding whitespace", table, i)
			}
			if seen[column] {
				return fmt.Errorf("boolColumns[%q][%d]: duplicate column %q", table, i, column)
			}
			seen[column] = true
		}
	}
	return nil
}
