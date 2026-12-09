package main

type Number interface {
	int | float64 | uint
}

func add[T Number](x, y T) T {
	return x + y
}

func main() {

}
