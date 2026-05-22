package bench

import (
	"fmt"
	"math/rand"
	"testing"
)

func BenchmarkRand(b *testing.B) {
	fmt.Printf("b.N = %d\n", b.N)
	for i := 0; i < b.N; i++ {
		rand.Int31()
	}

	/* 执行了 6 次
	go test -v -bench BenchmarkRand
	goos: darwin
	goarch: arm64
	pkg: gotestcamp/bench
	cpu: Apple M4
	BenchmarkRand
	b.N = 1
	b.N = 100
	b.N = 10000
	b.N = 1000000
	b.N = 100000000
	b.N = 282513280
	BenchmarkRand-10        282513280                4.306 ns/op
	PASS
	ok      gotestcamp/bench        2.325s
	*/
}

func BenchmarkConcatByPlus(b *testing.B) {
	str1, str2 := "hello", "world"
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ConcatByPlus(str1, str2)
	}
}

func BenchmarkConcatBySprint(b *testing.B) {
	str1, str2 := "hello", "world"
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ConcatBySprint(str1, str2)
	}
}

func BenchmarkConcatByJoin(b *testing.B) {
	str1, str2 := "hello", "world"
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ConcatByJoin(str1, str2)
	}
}

func BenchmarkConcatByBuilder(b *testing.B) {
	str1, str2 := "hello", "world"
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ConcatByBuilder(str1, str2)
	}
}
