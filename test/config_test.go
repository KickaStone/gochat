package config

import (
	"fmt"
	"os"
	"testing"

	"github.com/kickastone/gochat/internal/config"
)

func TestLoadConfig(t *testing.T) {
	os.Setenv("CONFIG_PATH", "../config/default.toml")
	err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.GetConfig()
	fmt.Printf("config: %+v\n", cfg)
}
