package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct {
	x, y int
}

func main() {
	p := point{1, 2}

	fmt.Printf("struct1: %v\n", p)
	fmt.Printf("struct1: %+v\n", p)
	fmt.Printf("struct1: %#v\n", p)
	fmt.Printf("struct1: %T\n", p)

	fmt.Printf("bool: %t\n", true)

	fmt.Printf("int (base 10): %d\n", 12)
	fmt.Printf("int (base 2): %b\n", 12)
	fmt.Printf("int (character): %c\n", 12)
	fmt.Printf("hex: %x\n", 456)

	fmt.Printf("float: %f\n", 1.2)
	fmt.Printf("float: %e\n", 1.2)
	fmt.Printf("float: %E\n", 1.2)

	fmt.Printf("string: %s\n", "\"hello\"")
	fmt.Printf("string: %q\n", "\"hello\"")
	fmt.Printf("string: %x\n", "\"hello\"")

	fmt.Printf("pointer: %p\n", &p)

	fmt.Printf("width: |%6d|%6d|\n", 12, 345)
	fmt.Printf("width: |%6.2f|%6.5f|\n", 1.2, 3.45)
	fmt.Printf("width: |%-6.2f|%-6.2f|\n", 1.2, 3.45)
	fmt.Printf("width: |%6s|%6s|\n", "foo", "b")
	fmt.Printf("width: |%-6s|%-6s|\n", "foo", "b")

	s := fmt.Sprintf("sprintf: a %s\n", strings.Join([]string{"hello", "world"}, "-"))
	fmt.Printf("%s", s)

	fmt.Fprintf(os.Stderr, "io: an %s\n", "error")
}
