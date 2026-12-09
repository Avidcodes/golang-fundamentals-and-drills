package main

// import (
// 	"fmt"
// 	"slices"
// 	"strings"
// )

// func NumberOfChars(word string) (string, int) {
// 	runeWord := []rune(word)
// 	charCount := len(runeWord)
// 	return "Number of Chars:", charCount
// }

// func NumberOfVowels(word string) (string, int) {
// 	count := 0
// 	lowerCaseWord := strings.ToLower(word)

// 	vowels := []string{"a", "e", "i", "o", "u"}

// 	for _, value := range lowerCaseWord {
// 		if slices.Contains(vowels, string(value)) {
// 			count++
// 		}
// 	}

// 	return "Number of Vowels:", count
// }

// func main() {
// 	word := "Avid"
// 	charMsg, noOfChars := NumberOfChars(word)
// 	vowMsg, noOfVowels := NumberOfVowels(word)

// 	fmt.Println(charMsg, noOfChars)
// 	fmt.Println(vowMsg, noOfVowels)
// }
