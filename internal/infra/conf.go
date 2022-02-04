package infra

import (
	"io/ioutil"

	yaml "gopkg.in/yaml.v2"
)

// Conf open foos configuration
type Conf struct {
	HTTP HTTPConf `yaml:"http"`
	DB   DBConf   `yaml:"db"`
}

// HTTPConf .
type HTTPConf struct {
	Port string `yaml:"port"`
}

// DBConf .
type DBConf struct {
	Provider string `yaml:"provider"`
	Host     string `yaml:"host"`
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Pass     string `yaml:"pass"`
}

// LoadConf loads conf from path
func LoadConf(path string) (*Conf, error) {
	yamlFile, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var conf Conf
	err = yaml.Unmarshal(yamlFile, &conf)
	if err != nil {
		return nil, err
	}
	return &conf, nil
}
