package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Load reads configuration into the target struct T.
// It reads from environment variables (prefixed with prefix)
// and optionally from a YAML config file at configPath.
func Load[T any](prefix string, configPath ...string) (T, error) {
	var cfg T

	v := viper.New()
	v.SetEnvPrefix(prefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if len(configPath) > 0 && configPath[0] != "" {
		v.SetConfigFile(configPath[0])
		if err := v.ReadInConfig(); err != nil {
			return cfg, fmt.Errorf("reading config file: %w", err)
		}
	}

	if err := v.Unmarshal(&cfg); err != nil {
		return cfg, fmt.Errorf("unmarshaling config: %w", err)
	}

	return cfg, nil
}

// MustLoad calls Load and panics on error. Use only in main().
func MustLoad[T any](prefix string, configPath ...string) T {
	cfg, err := Load[T](prefix, configPath...)
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}
