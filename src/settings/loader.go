package settings

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func Loader() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error when loading file configuration: ", err.Error())
	}

	maxIdle, _ := strconv.Atoi(os.Getenv("DB_MAX_IDLE_CONS"))
	maxOpen, _ := strconv.Atoi(os.Getenv("DB_MAX_OPEN_CONS"))
	connMaxLifetimeStr := os.Getenv("DB_CONN_MAX_LIFETIME")
	connMaxLifetime, _ := time.ParseDuration(connMaxLifetimeStr)

	return &Config{
		Server: Server{
			Host: os.Getenv("SERVER_HOST"),
			Port: os.Getenv("SERVER_PORT"),
		},
		Database: Database{
			Host:            os.Getenv("DB_HOST"),
			Type:            os.Getenv("DB_TYPE"),
			User:            os.Getenv("DB_USER"),
			Pass:            os.Getenv("DB_PASS"),
			Name:            os.Getenv("DB_NAME"),
			Port:            os.Getenv("DB_PORT"),
			SSL:             os.Getenv("DB_SSL"),
			TZ:              os.Getenv("DB_TZ"),
			MaxIdleConns:    maxIdle,
			MaxOpenConns:    maxOpen,
			ConnMaxLifetime: connMaxLifetime,
		},
		App: App{
			SecretKey: os.Getenv("APP_SECRET_KEY"),
		},
		Logging: Logging{
			LogFile: os.Getenv("LOG_FILE"),
		},
	}
}
