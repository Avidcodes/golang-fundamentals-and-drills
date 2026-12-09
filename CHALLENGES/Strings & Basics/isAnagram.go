package main

import (
	"fmt"
	"strings"
)

func isAnagram(a, b string) bool {
	runeA := []rune(strings.ToLower(a))
	runeB := []rune(strings.ToLower(b))

	if len(runeA) != len(runeB) {
		return false
	}

	mp := map[rune]int{}

	for _, val := range runeA {
 		mp[val]++
	}

	for _, val := range runeB {
		mp[val]--
	}

	for _, value := range mp {
		if value != 0 {
			return false
		}
	}

	return true
}

func main() {
	value := isAnagram("aabb", "aabb")

	fmt.Println(value)

}
