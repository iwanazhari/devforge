package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Level int

const (
	LevelGlobal Level = iota
	LevelUser
	LevelProject
	LevelLocal
)

type Config struct {
	v *viper.Viper
}

func New() *Config {
	return &Config{
		v: viper.New(),
	}
}

func (c *Config) Load(level Level, path string) error {
	switch level {
	case LevelGlobal:
		return c.loadGlobal(path)
	case LevelUser:
		return c.loadUser(path)
	case LevelProject:
		return c.loadProject(path)
	case LevelLocal:
		return c.loadLocal(path)
	default:
		return fmt.Errorf("unknown config level: %d", level)
	}
}

func (c *Config) loadGlobal(path string) error {
	c.v.SetConfigFile(path)
	return c.v.ReadInConfig()
}

func (c *Config) loadUser(path string) error {
	c.v.SetConfigFile(path)
	return c.v.ReadInConfig()
}

func (c *Config) loadProject(path string) error {
	c.v.SetConfigFile(path)
	return c.v.ReadInConfig()
}

func (c *Config) loadLocal(path string) error {
	c.v.SetConfigFile(path)
	return c.v.ReadInConfig()
}

func (c *Config) Get(key string) interface{} {
	return c.v.Get(key)
}

func (c *Config) GetString(key string) string {
	return c.v.GetString(key)
}

func (c *Config) GetBool(key string) bool {
	return c.v.GetBool(key)
}

func (c *Config) GetInt(key string) int {
	return c.v.GetInt(key)
}

func (c *Config) Set(key string, value interface{}) {
	c.v.Set(key, value)
}

func (c *Config) WriteConfig() error {
	return c.v.WriteConfig()
}

func (c *Config) WriteConfigAs(path string) error {
	return c.v.WriteConfigAs(path)
}

func (c *Config) Merge(other *Config) {
	for _, key := range other.v.AllKeys() {
		c.v.Set(key, other.v.Get(key))
	}
}

func DefaultConfigPath(level Level) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	switch level {
	case LevelGlobal:
		return filepath.Join(home, ".config", "devforge", "config.yaml"), nil
	case LevelUser:
		return filepath.Join(home, ".config", "devforge", "user.yaml"), nil
	case LevelProject:
		return "devforge.yaml", nil
	case LevelLocal:
		return "devforge.local.yaml", nil
	default:
		return "", fmt.Errorf("unknown config level: %d", level)
	}
}
