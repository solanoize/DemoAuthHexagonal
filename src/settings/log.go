package settings

import (
	"log"
	"os"
)

func Log(config Logging) *log.Logger {

	file, err := os.OpenFile(
		config.LogFile,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0666,
	)

	if err != nil {
		log.Fatal("failed to open log file:", err)
	}

	return log.New(file, "APP: ", log.Ldate|log.Ltime|log.Lshortfile)
}
