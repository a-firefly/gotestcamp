package main

func main() {
	println(addInt(1, 2))
	println(addString("hello, ", "world!"))
}

func addInt(x, y int) int {
	return x + y
}

func addString(x, y string) string {
	return x + y
}