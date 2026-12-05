package main

import (
	"bytes"
	"fmt"
	"unicode"
)

func decodeString(s string) string {
	i := 0
	var decode func() []byte
	decode = func() []byte {
		k := 0
		res := make([]byte, 0)
		for i < len(s) {
			c := s[i]
			i++
			if unicode.IsLetter(rune(c)) {
				res = append(res, c)
			} else if unicode.IsDigit(rune(c)) {
				k = k*10 + int(c-'0')
			} else if c == '[' {
				t := decode()
				res = append(res, bytes.Repeat(t, k)...)
				k = 0
			} else {
				break
			}
		}

		return res
	}

	return string(decode())

}
func main() {
	fmt.Println(decodeString("2[abc]3[cd]ef"))
}
