package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	length := 12
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

	password := ""
	for i := 0; i < length; i++ {
		password += string(chars[rand.Intn(len(chars))])
	}

	fmt.Println(password)
}
