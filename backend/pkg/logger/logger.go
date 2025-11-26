package logger

import (
	"log"
	"os"
)

func InitLogger(mode string) {
	if mode == "release" {
		log.SetOutput(os.Stdout)
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	} else {
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	}
	log.Println("Logger initialized")
}