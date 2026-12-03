package main

import (
	"log"
	"testing"
)

func TestVersionMessage(t *testing.T) {
	expected := "version 1.0.0 of the application"
	actual := VersionMessage()
	if expected != actual {
		log.Printf("expeted value : %v got value: %v", expected, actual)
	}
}
