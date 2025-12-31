package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	fruits := []string{"peach", "banana", "kiwi"}

	lenCmp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}

	slices.SortFunc(fruits, lenCmp)

	fmt.Println("Sorted fruits:", fruits)

	type Person struct {
		name string
		age  int
	}

	people := []Person{
		Person{"Jax", 37},
		Person{"TJ", 25},
		Person{"Alex", 72},
	}

	slices.SortFunc(people,
		func(p1, p2 Person) int {
			return cmp.Compare(p1.age, p2.age)
		})

	fmt.Println("Sorted persons:", people)
}
