package config

import (
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Core      CoreConfig      `toml:"core"`
	Rules     RulesConfig     `toml:"rules"`
	Predictor PredictorConfig `toml:"predictor"`
	UI        UIConfig        `toml:"ui"`
}

type CoreConfig struct {
	Timeout     duration `toml:"timeout"`
	CacheMaxAge duration `toml:"cache_max_age"`
}

type RulesConfig struct {
	Disabled []string `toml:"disabled"`
}

type PredictorConfig struct {
	HistoryLimit   int `toml:"history_limit"`
	MaxSuggestions int `toml:"max_suggestions"`
}

type UIConfig struct {
	Interactive bool `toml:"interactive"`
	Color       bool `toml:"color"`
}

// duration is a TOML-decodable time.Duration.
type duration struct {
	time.Duration
}

func (d *duration) UnmarshalText(text []byte) error {
	var err error
	d.Duration, err = time.ParseDuration(string(text))
	return err
}

func Default() *Config {
	return &Config{
		Core: CoreConfig{
			Timeout:     duration{5 * time.Second},
			CacheMaxAge: duration{time.Hour},
		},
		Rules: RulesConfig{Disabled: []string{}},
		Predictor: PredictorConfig{
			HistoryLimit:   10000,
			MaxSuggestions: 5,
		},
		UI: UIConfig{Interactive: true, Color: true},
	}
}

func Path() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "oops", "config.toml")
}

func Load() (*Config, error) {
	cfg := Default()
	p := Path()
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return cfg, nil
	}
	_, err := toml.DecodeFile(p, cfg)
	return cfg, err
}

func (c *Config) IsRuleDisabled(name string) bool {
	for _, d := range c.Rules.Disabled {
		if d == name {
			return true
		}
	}
	return false
}
