package logger

import "log"

func Infof(format string, args ...interface{}) {
	log.Printf(format, args...)
}
