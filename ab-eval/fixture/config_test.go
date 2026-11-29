package stockroom

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadConfigFile(t *testing.T) {
	p := writeConfig(t, `{"addr":":9","default_warehouse":"MAIN","max_warehouse_units":7}`)
	cfg, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9" || cfg.DefaultWarehouse != "MAIN" || cfg.MaxWarehouseUnits != 7 {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLoadConfigEnvOverrides(t *testing.T) {
	t.Setenv("STOCKROOM_DEFAULT_WAREHOUSE", "ENV")
	t.Setenv("STOCKROOM_MAX_WAREHOUSE_UNITS", "42")
	cfg, err := LoadConfig(writeConfig(t, `{"default_warehouse":"MAIN"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultWarehouse != "ENV" || cfg.MaxWarehouseUnits != 42 {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	if _, err := LoadConfig(filepath.Join(t.TempDir(), "none.json")); err == nil {
		t.Error("missing file: want error")
	}
	if _, err := LoadConfig(writeConfig(t, `{`)); err == nil {
		t.Error("bad json: want error")
	}
	t.Setenv("STOCKROOM_MAX_WAREHOUSE_UNITS", "many")
	if _, err := LoadConfig(writeConfig(t, `{}`)); err == nil {
		t.Error("bad env: want error")
	}
}

func TestShippedConfigLoads(t *testing.T) {
	cfg, err := LoadConfig("config/stockroom.json")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultWarehouse == "" {
		t.Fatal("shipped config has no default warehouse")
	}
}
