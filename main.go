package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

/* Exit codes meaning in this program
* 0: all gud, any [ok]
* 1: any [FAIL]
* 2: no ip address given
* 3: something that we couldnt check, wrong ip, etc.
* */

func findDev(output string) string {
	words := strings.Fields(output)
	for i, word := range words {
		if word == "dev" && i+1 < len(words) {
			return words[i+1]
		}
	}
	return ""
}

func run(name string, args ...string) (string, error) {
	raw, err := exec.Command(name, args...).CombinedOutput()
	out := strings.TrimSpace(string(raw))

	if err != nil {
		if out == "" {
			return "", err
		}
		return "", errors.New(out)
	}
	return out, err
}

func getRoute(ip string) (string, error) {
	return run("ip", "route", "get", ip)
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
	failed := false
	if dev == "tailscale0" {
		fmt.Printf("[ok] route to %q uses %q\n", ip, dev)
	} else {
		fmt.Printf("[FAIL]  route to %q uses %q, expected tailscale0\n", ip, dev)
		failed = true
	}

	_, err = run("ping", "-c", "1", "-W", "3", ip)
	if err != nil {
		fmt.Println("[FAIL] ping: no reply")
		failed = true
	} else {
		fmt.Println("[ok] ping: returned")
	}

	_, err = run("tailscale", "ping", "-c", "1", "--timeout", "3s", "--until-direct=false", ip)
	if err != nil {
		fmt.Println("[FAIL] tailscale ping: no reply")
		failed = true
	} else {
		fmt.Println("[ok] tailscale ping: returned")
	}

	if failed {
		os.Exit(1)
	}

	os.Exit(0)
}
