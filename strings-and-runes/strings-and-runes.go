package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "hello go 😍!"
	fmt.Println(len(s)) // raw bytes
	fmt.Println(utf8.RuneCountInString(s))

	for idx, c := range s {
		fmt.Println(idx, "->", string(c))
	}

	for i := 0; i < len(s); i++ {
		fmt.Printf("%x ", s[i])
	}
	fmt.Println()

	for i, w := 0, 0; i < len(s); i += w {
		runeValue, width := utf8.DecodeRuneInString(s[i:])
		fmt.Printf("%#U starts at %d\n", runeValue, i)
		w = width

		examineRune(runeValue)
	}
}

func examineRune(r rune) {
	if r == 't' {
		fmt.Println("found tee")
	} else if r == '😍' {
		fmt.Println("found 😍")
	}
}
