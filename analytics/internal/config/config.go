package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const configFile = "config.yml"

type Config struct {
	Address string `yaml:"address"`
	Port    int    `yaml:"port"`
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
