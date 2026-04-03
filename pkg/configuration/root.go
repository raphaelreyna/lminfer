package configuration

import (
	"fmt"
	"os"

	"github.com/raphaelreyna/confection"
	infer "github.com/raphaelreyna/lminfer/pkg/commands/infer/configuration"
	"gopkg.in/yaml.v3"
)

type SubCommands struct {
	Infer *infer.Configuration `mapstructure:"infer" yaml:"infer"`
}

func (s *SubCommands) init() {
	if s.Infer == nil {
		s.Infer = &infer.Configuration{}
	}
}

func (s *SubCommands) validate() error {
	return nil
}

type Root struct {
	Provider    string                   `mapstructure:"provider" yaml:"provider"`
	Model       string                   `mapstructure:"model" yaml:"model"`
	Providers   []confection.TypedConfig `mapstructure:"-" yaml:"providers"`
	SubCommands *SubCommands             `mapstructure:"subcommands" yaml:"subcommands"`
}

// FindProvider returns the TypedConfig for the named provider, or false if not found.
func (r *Root) FindProvider(name string) (confection.TypedConfig, bool) {
	for _, p := range r.Providers {
		if p.Name == name {
			return p, true
		}
	}
	return confection.TypedConfig{}, false
}

// LoadProviders parses the providers list directly from the config file
// using YAML unmarshal so that confection.TypedConfig.UnmarshalYAML fires.
// Viper's mapstructure-based unmarshal cannot handle the custom @type
// discriminator that confection needs.
func (r *Root) LoadProviders(configPath string) error {
	if configPath == "" {
		return nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("reading config file: %w", err)
	}

	var raw struct {
		Providers []confection.TypedConfig `yaml:"providers"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parsing providers from config: %w", err)
	}

	r.Providers = raw.Providers
	return nil
}

func (r *Root) Init() {
	r.SubCommands = &SubCommands{}
	r.SubCommands.init()
}

func (r *Root) Validate() error {
	if err := r.SubCommands.validate(); err != nil {
		return err
	}
	return nil
}

func EmptyRoot() *Root {
	return &Root{
		SubCommands: &SubCommands{},
	}
}
