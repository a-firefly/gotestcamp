package bench

import (
	"fmt"
	"strings"
)

func ConcatByPlus(str1, str2 string) string {
	return str1 + str2
}

func ConcatBySprint(str1, str2 string) string {
	return fmt.Sprintf("%s%s", str1, str2)
}

func ConcatByJoin(str1, str2 string) string {
	return strings.Join([]string{str1, str2}, "")
}

func ConcatByBuilder(str1, str2 string) string {
	var builder strings.Builder
	builder.WriteString(str1)
	builder.WriteString(str2)
	return builder.String()
}
