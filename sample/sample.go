package sample

import "fmt"

func Greet(name string) string {
	return fmt.Sprintf("hello, %s", name)
}

func Unordered() {
	var data map[string]int = map[string]int{
		"one": 1,
		"two": 2,
		"three": 3,
		"four": 4,
		"zero": 0,
	}
	for _, v := range data {
		fmt.Println(v)
	}
}