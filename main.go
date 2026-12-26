package main

import (
	"errors"
	"fmt"
	"os"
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
	raw, err := exec.Command("ip", "route", "get", ip).CombinedOutput()
	out := strings.TrimSpace(string(raw))

	if err != nil {
		if out == "" {
			return "", err
		}
		return "", errors.New(out)
	}
	return string(out), err
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("[error] missing args, please provide the IP address")
		fmt.Println("usage: untangle <tailscale-ip>")
		os.Exit(2)
	}
	ip := os.Args[1]
	out, err := getRoute(ip)
	if err != nil {
		fmt.Println("[error]", err)
		os.Exit(3)
	}
	dev := findDev(out)
	if dev == "tailscale0" {
		fmt.Printf("[ok] route to %q uses %q\n", ip, dev)
	} else {
		fmt.Printf("[FAIL]  route to %q uses %q, expected tailscale0\n", ip, dev)
		os.Exit(1)
	}
	os.Exit(0)
}
