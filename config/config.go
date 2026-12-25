package config

import (
	"errors"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	HTTPAddr    string `envconfig:"HTTP_ADDR" default:":8080"`
	DatabaseURL string `envconfig:"DATABASE_URL" default:"postgres://documents:documents@localhost:5434/documents?sslmode=disable"`
	AdminToken  string `envconfig:"ADMIN_TOKEN" required:"true"`
}

func New() (Config, error) {
	var c Config
	if err := envconfig.Process("", &c); err != nil {
		return c, err
	}
	if c.AdminToken == "" {
		return c, errors.New("ADMIN_TOKEN is empty")
	}
	return c, nil
}
