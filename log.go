package main

import (
	log_ "log"
	"os"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
)

func methodColor(method string) string {
	switch method {
	case "GET":
		method = Green + method + Reset
	case "POST":
		method = Yellow + method + Reset
	case "PUT":
		method = Cyan + method + Reset
	case "DELETE":
		method = Red + method + Reset
	case "OPTIONS":
		method = Purple + method + Reset
	case "HEAD":
		method = Blue + method + Reset
	}
	return method
}

type Logger struct {
	logger *log_.Logger
}

var log *Logger

func init() {
	log = &Logger{
		logger: log_.New(os.Stdout, "", log_.Ltime),
	}
}

func (l *Logger) InfoURL(method string, url string) {
	l.logger.Printf("%s %s", methodColor(method), url)
}

func (l *Logger) Info(v ...interface{}) {
	l.logger.Println(v...)
}

func (l *Logger) Infof(format string, v ...interface{}) {
	l.logger.Printf(format, v...)
}

func (l *Logger) Error(v ...interface{}) {
	l.logger.Println(append([]any{Red + "[ERROR]"}, append(v, Reset)...)...)
}

func (l *Logger) Errorf(format string, v ...interface{}) {
	l.logger.Printf(Red+"[ERROR] "+format+"%s", append(v, Reset)...)
}

func (l *Logger) Fatal(v ...interface{}) {
	l.logger.Fatalln(append([]interface{}{Red + "[FATAL]"}, append(v, Reset)...)...)
}
