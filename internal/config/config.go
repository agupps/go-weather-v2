package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Name      string   `yaml:"name"`
	Secret    string   `yaml:"secret"`
	Locations []string `yaml:"locations"`
	Redis     Redis    `yaml:"redis"`
}

type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

func (c *Config) Parse() error {
	viper.AddConfigPath(".")
	viper.SetConfigName("config")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("fatal config file, please refer to config-example.yaml: %w", err)
	}

	if err := viper.Unmarshal(c); err != nil {
		return err
	}

	return nil
}
