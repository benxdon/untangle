package main

import (
	"fmt"
	"strings"
)

func findDev(output string) string {
	words := strings.Fields(output)
	for i, word := range words {
		if word == "dev" && i+1 < len(words) {
			return words[i+1]
		}
	}
	return ""
}

func main() {
	fmt.Printf("%q\n", findDev("100.121.219.42 dev tailscale0 table 52 src 100.93.28.14 uid 1000"))
	fmt.Printf("%q\n", findDev("local 100.93.28.14 dev lo table local src 100.93.28.14 uid 1000"))
	fmt.Printf("%q\n", findDev("100.121.219.42 dev"))
}
