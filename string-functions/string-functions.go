package main

import (
	"fmt"
	s "strings"
)

var p = fmt.Println

func main() {
	p("contains:", s.Contains("test", "es"))
	p("count:", s.Count("test", "t"))
	p("has prefix:", s.HasPrefix("test", "te"))
	p("has suffix:", s.HasSuffix("test", "st"))
	p("index:", s.Index("test", "e"))
	p("join:", s.Join([]string{"hello", "world"}, "-"))
	p("repeat:", s.Repeat("a", 5))
	p("replace:", s.Replace("foo", "o", "0", -1))
	p("replace:", s.Replace("foo", "o", "0", 1))
	p("split:", s.Split("a-b-c-d", "-"))
	p("ToLower:", s.ToLower("TEST"))
	p("to upper:", s.ToUpper("test"))
}
