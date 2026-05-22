package sample

import "fmt"

func ExampleGreet() {
	greet := Greet("james")
	fmt.Println(greet)
	// Output: hello, james
}

func ExampleUnordered() {
	// var data map[string]int = map[string]int{
	// 	"one": 1,
	// 	"two": 2,
	// 	"three": 3,
	// 	"four": 4,
	// 	"zero": 0,
	// }
	// for _, v := range data {
	// 	fmt.Println(v)
	// }
	Unordered()
	// Unordered output: 0
	// 1
	// 2
	// 3
	// 4
}