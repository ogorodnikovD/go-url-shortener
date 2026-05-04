package config

import (
	"github.com/ogorodnikovD/go-url-shortener/pkg/httpserver"
)

type Storage struct {
	Kind string `default:"memory" envconfig:"STORAGE_KIND"`
	DSN  string `default:""       envconfig:"STORAGE_DSN"`
}

type Config struct {
	HTTP    httpserver.Config
	Storage Storage
}

func InitConfig() (Config, error) {
	return Config{}, nil
}
