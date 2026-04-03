package configuration

import (
	infer "github.com/raphaelreyna/lminfer/pkg/commands/infer/configuration"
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
	SubCommands *SubCommands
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
