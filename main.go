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

func undo() {
	_, err1 := run("iptables", "-D", "OUTPUT", "-o", "tailscale0", "-m", "comment", "--comment", "untangle", "-j", "ACCEPT")
	_, err2 := run("ip", "rule", "del", "priority", priorityNum, "lookup", "52")

	for err1 == nil {
		_, err1 = run("iptables", "-D", "OUTPUT", "-o", "tailscale0", "-m", "comment", "--comment", "untangle", "-j", "ACCEPT")
	}

	for err2 == nil {
		_, err2 = run("ip", "rule", "del", "priority", priorityNum, "lookup", "52")
	}
}

func fix() int {
	undo()
	_, err1 := run("iptables", "-I", "OUTPUT", "-o", "tailscale0", "-m", "comment", "--comment", "untangle", "-j", "ACCEPT")
	_, err2 := run("ip", "rule", "add", "priority", priorityNum, "lookup", "52")
	failed := false
	if err1 != nil {
		fmt.Println("[ERROR]", err1)
		failed = true
	}
	if err2 != nil {
		fmt.Println("[ERROR]", err2)
		failed = true
	}
	if failed {
		undo()
		return 1
	}
	fmt.Println("[ok] fix applied, run it again if PIA reconnects")
	return 0
}

func doctor() int {
	if len(os.Args) < 3 {
		fmt.Println("[error] missing args, please provide the IP address")
		fmt.Println("usage: untangle doctor <tailscale-ip>")
		return 2
	}

	ip := os.Args[2]
	out, err := getRoute(ip)
	if err != nil {
		fmt.Println("[error]", err)
		return 3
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
		return 1
	}
	return 0
}

const usageText = `usage: untangle <command>
commands:
  doctor <tailscale-ip>  check why Tailscale isn't working
  fix                    let Tailscale work alongside with PIA (needs sudo)
  undo                   remove every fix added (needs sudo)
`

const priorityNum = "60"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("[error] missing args, please provide the appropriate commands")
		fmt.Print(usageText)
		os.Exit(2)
	}

	// process
	switch os.Args[1] {
	case "doctor":
		os.Exit(doctor())
	case "fix":
		// check root
		if os.Geteuid() != 0 {
			fmt.Println("[error] program requires root user access")
			os.Exit(3)
		}
		os.Exit(fix())
	case "undo":
		// check root
		if os.Geteuid() != 0 {
			fmt.Println("[error] program requires root user access")
			os.Exit(3)
		}
		undo()
		fmt.Println("[ok] undid all actions")
	default:
		fmt.Print(usageText)
		os.Exit(2)
	}

	os.Exit(0)
}
