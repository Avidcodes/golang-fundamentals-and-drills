package main

import "fmt"

func sendStr(ch chan string, str1 string, str2 string) {

	ch <- str1
	ch <- str2

	close(ch)

}

func main() {

	ch := make(chan string, 2)

	go sendStr(ch, "Hello", "World")

	v1, ok1 := <-ch
	v2, ok2 := <-ch
	v3, ok3 := <-ch
	fmt.Println(v1, ok1)

	fmt.Println(v2, ok2)
	fmt.Println(v3, ok3)

}
