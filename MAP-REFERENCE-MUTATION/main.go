package main

import (
	"errors"
	"fmt"
)

func recordVote(counts map[string]int, candidate string) (map[string]int, error) {

	if counts == nil {
		return nil, errors.New("invalid map type")
	}

	if candidate == "" {
		return nil, errors.New("invalid candidate")
	}

	_, ok := counts[candidate]

	if !ok {
		counts[candidate] = 1
		return counts, nil
	}

	counts[candidate]++

	return counts, nil

}

func main() {

	mp := map[string]int{"Avid": 18, "Eti": 15, "Michael": 15, "Basit": 17, "Temi": 15}

	newMp, err := recordVote(mp, "Temi")

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Vote Recorded")
	fmt.Println(newMp)
	fmt.Println(mp)
}
