package main

import (
	"fmt"
	"maps"
)

func main() {

	m := make(map[string]int)

	m["k1"] = 7
	m["k2"] = 13

	fmt.Println(m)

	fmt.Println("len(m)", len(m))

	delete(m, "k2")
	fmt.Println("map:", m)

	clear(m)

	_, ok := m["k2"]
	fmt.Println("ok(k2):", ok)

	n := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n)

	n2 := map[string]int{"foo": 1, "bar": 2}
	if maps.Equal(n, n2) {
		fmt.Println("n == n2")
	}

}
