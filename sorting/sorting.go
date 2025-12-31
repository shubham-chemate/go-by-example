package main

import (
	"fmt"
	"slices"
)

func main() {
	strs := []string{"c", "cat", "camera", "cow", "apple"}

	slices.Sort(strs)
	fmt.Println("sorted strs:", strs)

	fmt.Println("IsSorted:", slices.IsSorted(strs))
}
