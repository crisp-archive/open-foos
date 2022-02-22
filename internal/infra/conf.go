package infra

import (
	"os"

	"github.com/joho/godotenv"
)

// Conf open foos configuration
type Conf struct {
	HTTP  HTTPConf
	DB    DBConf
	Auth0 Auth0Conf
}

// HTTPConf .
type HTTPConf struct {
	Port string
}

// DBConf .
type DBConf struct {
	Provider string
	Host     string
	Name     string
	User     string
	Pass     string
}

// Auth0Conf .
type Auth0Conf struct {
	Domain       string
	ClientID     string
	ClientSecret string
	CallbackURL  string
}

// LoadConf loads conf from environment variables or dotenv
func LoadConf(path string) (*Conf, error) {
	// try loading dotenv
	_ = godotenv.Load(path + ".env")
	conf := Conf{
		HTTP: HTTPConf{
			Port: os.Getenv("HTTP_PORT"),
		},
		DB: DBConf{
			Provider: os.Getenv("DB_PROVIDER"),
			Host:     os.Getenv("DB_HOST"),
			Name:     os.Getenv("DB_NAME"),
			User:     os.Getenv("DB_USER"),
			Pass:     os.Getenv("DB_PASS"),
		},
		Auth0: Auth0Conf{
			Domain:       "https://" + os.Getenv("AUTH0_DOMAIN") + "/",
			ClientID:     os.Getenv("AUTH0_CLIENT_ID"),
			ClientSecret: os.Getenv("AUTH0_CLIENT_SECRET"),
			CallbackURL:  os.Getenv("AUTH0_CALLBACK_URL"),
		},
	}
	return &conf, nil
}
