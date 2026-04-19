package settings

import "time"

type Config struct {
	Server   Server
	Database Database
	App      App
	Logging  Logging
}

type Server struct {
	Host string
	Port string
}

type Database struct {
	Type            string
	Host            string
	User            string
	Pass            string
	Name            string
	Port            string
	SSL             string
	TZ              string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
}

type App struct {
	SecretKey string
}

type Logging struct {
	LogFile string
}
