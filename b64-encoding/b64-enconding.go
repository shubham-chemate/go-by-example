package main

import (
	b64 "encoding/base64"
	"fmt"
)

func main() {
	data := "abc123!?$*&()'-=@~"

	en := b64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println(en)

	dc, _ := b64.StdEncoding.DecodeString(en)
	fmt.Println(string(dc))

	uen := b64.URLEncoding.EncodeToString([]byte(data))
	fmt.Println(uen)

	udc, _ := b64.URLEncoding.DecodeString(uen)
	fmt.Println(string(udc))

}
