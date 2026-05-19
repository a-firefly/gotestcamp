package main

import "strings"

func main() {
	println(AddInt(1, 2))
	println(AddString("hello, ", "world!"))
}

func AddInt(x, y int) int {
	return x + y
}

func AddString(x, y string) string {
	return x + y
}

func SubInt(x, y int) int {
	return x - y
}

func SubString(x, y string) string {
	return strings.ReplaceAll(x, y, "")
}
