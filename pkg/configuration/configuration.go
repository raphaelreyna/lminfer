package configuration

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

var (
	configPath string
)

func init() {
	setDefault()

	// 1. Config file (lowest precedence).
	configPath = findConfigFile()
	if configPath != "" {
		viper.SetConfigFile(configPath)
		readInConfig()
	}

	// 2. Environment variables override config file values.
	setEnv()

	// 3. Flag values take final precedence (handled via cobra/viper flag binding).
}

func ConfigPath() string {
	return configPath
}

// findConfigFile searches for a config file in order:
//  1. Explicit LMINFER_CONFIG env var
//  2. Current working directory: .lminfer.{yaml,yml}, lminfer.{yaml,yml}
//  3. User config directory:     .lminfer.{yaml,yml}, lminfer.{yaml,yml}
func findConfigFile() string {
	if path := os.Getenv("LMINFER_CONFIG"); path != "" {
		return path
	}

	names := []string{
		".lminfer.yaml", ".lminfer.yml",
		"lminfer.yaml", "lminfer.yml",
	}

	if cwd, err := os.Getwd(); err == nil {
		for _, name := range names {
			path := filepath.Join(cwd, name)
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}

	if configDir, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(configDir, "lminfer")
		for _, name := range names {
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}

	return ""
}

func setEnv() {
	viper.SetEnvPrefix("LMINFER")
	viper.SetEnvKeyReplacer(
		strings.NewReplacer(".", "_"),
	)
	viper.AutomaticEnv()
}

func setDefault() {
	viper.SetTypeByDefaultValue(true)
}

func readInConfig() {
	if configPath == "" {
		return
	}
	viper.ReadInConfig()
}
