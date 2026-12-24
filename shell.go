package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const sshHost = "ssh.koddrio.com"

// quote makes one argument safe to hand to the site's shell.
func quote(arg string) string {
	if arg != "" && !strings.ContainsAny(arg, " \t\n'\"\\$`!*?[]{}()<>|&;~#") {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// shell runs kodo ssh and kodo wp: the system's own ssh, to the site, as
// ssh <domain>@ssh.koddrio.com. A site given by its ID is looked up for its
// domain; a domain needs no API key at all.
func shell(name string, args []string) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		if name == "wp" {
			fmt.Println("Usage: kodo wp <site> [arguments ...]")
		} else {
			fmt.Println("Usage: kodo ssh <site> [command ...]")
		}
		return 0
	}
	domain := args[0]
	if strings.HasPrefix(domain, "site_") {
		key, err := loadKey()
		if err != nil || key == "" {
			fmt.Fprintln(os.Stderr, "kodo: not signed in. Run kodo login, or give the site's domain.")
			return 1
		}
		site, err := newClient(key).get(sitePath(domain, ""))
		if err != nil {
			fmt.Fprintf(os.Stderr, "kodo: %s\n", err)
			return 1
		}
		domain = str(site["domain"])
	}

	// kodo ssh hands its command over as ssh does, for the site's shell to
	// read: "cd logs && ls" works. kodo wp keeps each argument whole.
	remote := []string{}
	if name == "wp" {
		remote = append(remote, "wp")
		for _, arg := range args[1:] {
			remote = append(remote, quote(arg))
		}
	} else {
		remote = append(remote, args[1:]...)
	}
	sshArgs := []string{domain + "@" + sshHost}
	if len(remote) > 0 {
		sshArgs = append(sshArgs, strings.Join(remote, " "))
	}

	run := exec.Command("ssh", sshArgs...)
	run.Stdin = os.Stdin
	run.Stdout = os.Stdout
	run.Stderr = os.Stderr
	err := run.Run()
	if err == nil {
		return 0
	}
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode()
	}
	fmt.Fprintf(os.Stderr, "kodo: could not run ssh: %s\n", err)
	return 1
}
