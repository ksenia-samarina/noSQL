package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

const configFile = "config.yml"

type Config struct {
	Uri      string `yaml:"uri"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Port     string `yaml:"port"`
}

func Init() (Config, error) {
	rawYAML, err := os.ReadFile(configFile)
	if err != nil {
		return Config{}, fmt.Errorf("error reading config file: %s", err.Error())
	}

	var configData Config
	err = yaml.Unmarshal(rawYAML, &configData)
	if err != nil {
		return Config{}, fmt.Errorf("error parsing yaml: %s", err.Error())
	}
	return configData, nil
}
