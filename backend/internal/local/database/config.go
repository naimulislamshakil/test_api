package database

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Enabled     bool
	Path        string
	BusyTimeout int
}

func LoadConfig(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	c := Config{Path: strings.TrimSpace(getenv("LOCAL_DATABASE_PATH")), BusyTimeout: 5000}
	raw := strings.TrimSpace(getenv("LOCAL_DATABASE_ENABLED"))
	if raw == "" {
		c.Enabled = c.Path != ""
	} else {
		var err error
		c.Enabled, err = strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("LOCAL_DATABASE_ENABLED must be a boolean")
		}
	}
	if raw = strings.TrimSpace(getenv("LOCAL_DATABASE_BUSY_TIMEOUT")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			return Config{}, fmt.Errorf("LOCAL_DATABASE_BUSY_TIMEOUT must be an integer")
		}
		c.BusyTimeout = value
	}
	if err := c.Validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.Path == "" {
		return fmt.Errorf("local database path is required when enabled")
	}
	if c.BusyTimeout <= 0 {
		return fmt.Errorf("local database busy timeout must be positive")
	}
	return nil
}
