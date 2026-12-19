package main

import (
	"errors"
	"fmt"
)

func processPayload(payload string) (string, error) {
	if payload == "" {
		return "", errors.New("empty payload")
	}
	return "processed: " + payload, nil
}

func main() {

	res, err := processPayload("hello")

	fmt.Println(res, err)

}
