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
	setConfigPath()
	setEnv()
	setDefault()
	softEnsureConfigFile()
	readInConfig()
}

func ConfigPath() string {
	return configPath
}

func setConfigPath() {
	if x := os.Getenv("LMINFER_CONFIG"); x != "" {
		configPath = os.Getenv("LMINFER_CONFIG")
		viper.SetConfigFile(configPath)
		return
	}

	configDir, err := os.UserConfigDir()
	if err == nil {
		configPath = configDir + "/lminfer/config.yaml"
		viper.SetConfigFile(configPath)
	}
}

func softEnsureConfigFile() {
	_, err := os.Stat(configPath)
	if !os.IsNotExist(err) {
		return
	}

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}

	file, err := os.Create(configPath)
	if err != nil {
		return
	}
	defer file.Close()

	viper.WriteConfig()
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
