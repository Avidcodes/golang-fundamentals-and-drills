package main

import (
	"errors"
	"fmt"
)

var errIndexOutOfRange = errors.New("index out of range")

func cloneAndPatch(orig []string, idx int, newVal string) ([]string, error) {

	newSl := make([]string, len(orig))

	copy(newSl, orig)

	if len(orig) == 0 || idx < 0 || idx > (len(orig)-1) {
		return nil, fmt.Errorf("error: %w", errIndexOutOfRange)
	} else {
		newSl[idx] = newVal
	}

	return newSl, nil

}

func main() {

	newSl, err := cloneAndPatch([]string{"Hello", "Hi", "How", "Are", "You"}, 78, "Okay")

	if err != nil {
		fmt.Println("Patch Failed")
		fmt.Println(err)
		return
	}

	fmt.Println("Patch successful")
	fmt.Println(newSl)

}
