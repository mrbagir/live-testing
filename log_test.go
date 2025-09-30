package main

import (
	"errors"
	"testing"
)

func TestLog(t *testing.T) {
	log.Info("This is an info message.")
	log.Infof("This is a formatted info message: %s", "Hello, World!")
	log.InfoURL("GET", "https://example.com/api/resource")
	log.InfoURL("POST", "https://example.com/api/resource")
	log.InfoURL("PUT", "https://example.com/api/resource/1")
	log.InfoURL("DELETE", "https://example.com/api/resource/1")
	log.InfoURL("OPTIONS", "https://example.com/api/resource")
	log.InfoURL("HEAD", "https://example.com/api/resource")
	log.Error("This is an error message.")
	log.Error("This is an error message:", errors.New("sample error"))
	log.Errorf("This is a formatted error message: %s", "Something went wrong!")
	log.Fatal("This is a fatal message.")
}
