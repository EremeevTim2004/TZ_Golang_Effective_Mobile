package logger

import (
	"os"
	log "github.com/sirupsen/logrus"
)

func Init(level string) {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)
	lvl, err := log.ParseLevel(level)
	if err != nil {
		lvl = log.InfoLevel
	}
	log.SetLevel(lvl)
	log.WithField("level", lvl.String()).Info("logger initialized")
}