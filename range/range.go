package main

import "fmt"

func main() {
	nums := []int{2, 3, 4}
	sum := 0
	for _, num := range nums {
		sum += num
	}
	fmt.Println("sum:", sum)

	for i, num := range nums {
		fmt.Println(num, "at index", i)
	}

	kvs := map[string]string{
		"a": "apple",
		"b": "bat",
		"c": "cat",
	}

	for k, v := range kvs {
		fmt.Printf("%s -> %s\n", k, v)
	}

	for k := range kvs {
		fmt.Println("key:", k)
	}

	for i, c := range "go lang" {
		fmt.Println(i, string(c))
	}
}
