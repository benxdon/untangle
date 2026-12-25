package main

import (
	"fmt"
	"os/exec"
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

func getRoute(ip string) (string, error) {
	out, err := exec.Command("ip", "route", "get", ip).Output()

	if err != nil {
		return "", err
	}

	return string(out), nil
}

func main() {
	out, err := getRoute("100.121.219.42")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("%q\n", findDev(out))
}
