package main

import (
	"fmt"
	"os/exec"
	"strings"
	"errors"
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
	raw, err := exec.Command("ip", "route", "get", ip).CombinedOutput()
	out := strings.TrimSpace(string(raw))

	if err != nil {
		if out == "" { return "", err }
	  return "", errors.New(out)
	}
	return string(out), err
}

func main() {
	out, err := getRoute("banana")
	if err != nil {
		fmt.Println("[error]", err)
		return
	}
	fmt.Printf("%q\n", findDev(out))
}
