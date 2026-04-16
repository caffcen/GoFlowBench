package main

import (
	"fmt"
	"os"
)

// Greet prints a greeting message.
func Greet(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}

func helper() {
	_ = os.Getenv("HOME")
}

func EmptyFunc() {
}

func main() {
	msg := Greet("World")
	fmt.Println(msg)
	helper()
}
