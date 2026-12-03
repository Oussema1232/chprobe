package main

import (
	"fmt"
)

func VersionMessage() string {
	msg := fmt.Sprint("version 1.0.0 of the application")
	return msg
}

func main() {
	fmt.Println(VersionMessage())

}
