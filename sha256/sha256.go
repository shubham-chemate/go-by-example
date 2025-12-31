package main

import (
	"crypto/sha3"
	"fmt"
)

func main() {
	s := "sha3 this string"
	fmt.Println(s)

	h := sha3.New512()
	h.Write([]byte(s))
	bs := h.Sum(nil)

	fmt.Printf("%x\n", bs)
}
