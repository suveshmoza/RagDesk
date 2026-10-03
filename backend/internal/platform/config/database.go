package config

import (
	"fmt"
	"os"
	"strings"
)

type Database struct {
	URL string
}

func loadDatabase() Database {
	return Database{
		URL: os.Getenv("DATABASE_URL"),
	}
}

func (d Database) Validate() error {
	if strings.TrimSpace(d.URL) == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	return nil
}
