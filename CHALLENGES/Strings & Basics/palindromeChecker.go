package main

// import (
// 	"fmt"
// 	"slices"
// 	"strings"
// )

// func isPalindrome(word string) string {

// 	trimmedWord := strings.TrimSpace(word)

// 	if len(trimmedWord) == 0 {
// 		return "Input something"
// 	}

// 	lowercaseTrimmedWord := strings.ToLower(trimmedWord)

// 	spacesRemoved := strings.ReplaceAll(lowercaseTrimmedWord, " ", "")
// 	runeVersion := []rune(spacesRemoved)

// 	slices.Reverse(runeVersion)

// 	finalizedWordMod := string(runeVersion)

// 	if finalizedWordMod == spacesRemoved {
// 		return "Palindrome"
// 	}
// 	return "Not Palindrome"

// }

// func main() {
// 	verdict := isPalindrome("Hel")
// 	fmt.Println(verdict)
// }
