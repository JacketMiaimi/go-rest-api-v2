package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
	"os"
	"time"
)

// Это мы создаем структуры с полями и struct тэгами, что бы они в дальнейшем получали данные.

type Config struct {
	Env         string `yaml:"env" env-default:"development"` // Кладем в поле Env(env) моей структуры
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer  `yaml:"http_server"`
}

type HTTPServer struct {
	Address     string        `yaml:"address" env-default:"0.0.0.0:8080"`
	Timeout     time.Duration `yaml:"timeout" env-default:"5s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s" `
	// Авторизация - HTTP Basic Auth
	User string `yaml:"user" env-required:"true"`
	Password string `yaml:"password" env-required:"true" env:"HTTP_SERVER_PASSWORD"` // 3 - для гитзаб акшенс, который в серкретном виде хранит пароли, токены.
}

// имя соответствующий в yaml файле

func MustLoad() *Config { // Необходимо загрузить

	// Получаем путь до конфиг-файла из env-переменной CONFIG_PATH
	configPath := "./config/local.yaml"
// C:/IT/Go/petProject/Other/url_shortener_SQLite/
	// Проверяем существование
	if _, err := os.Stat(configPath); err != nil {
		log.Fatalf("Error opening config file: %s", err)
	}

	var cfg Config

	// Читаем конфиг файл и заполняем нашу строку (cfg)
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	return &cfg
}
