package stockroom

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Config is the server configuration.
type Config struct {
	Addr              string `json:"addr"`
	DefaultWarehouse  string `json:"default_warehouse"`
	MaxWarehouseUnits int    `json:"max_warehouse_units"`
}

// LoadConfig reads a JSON config file, then applies STOCKROOM_* overrides.
func LoadConfig(path string) (Config, error) {
	cfg := Config{Addr: ":8080", MaxWarehouseUnits: 10000}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if v := os.Getenv("STOCKROOM_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("STOCKROOM_DEFAULT_WAREHOUSE"); v != "" {
		cfg.DefaultWarehouse = v
	}
	if v := os.Getenv("STOCKROOM_MAX_WAREHOUSE_UNITS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("STOCKROOM_MAX_WAREHOUSE_UNITS: %w", err)
		}
		cfg.MaxWarehouseUnits = n
	}
	return cfg, nil
}
