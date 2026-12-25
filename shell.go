package main

import (
	"bytes"
	"fmt"
	"io"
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
	identity := ""
	if len(args) > 0 && (args[0] == "-i" || args[0] == "--identity") {
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "kodo: -i needs the path of a private key")
			return 2
		}
		identity = args[1]
		args = args[2:]
	}
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		if name == "wp" {
			fmt.Println("Usage: kodo wp [-i <key file>] <site> [arguments ...]")
		} else {
			fmt.Println("Usage: kodo ssh [-i <key file>] <site> [command ...]")
		}
		fmt.Println()
		fmt.Println("Flags:")
		fmt.Println("  -i, --identity <key file>  the private key to sign in with, as ssh -i")
		fmt.Println()
		fmt.Println("Everything after the site is run on the site.")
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
	sshArgs := []string{}
	if identity != "" {
		// Only this key is offered, not every key the agent holds.
		sshArgs = append(sshArgs, "-i", identity, "-o", "IdentitiesOnly=yes")
	}
	sshArgs = append(sshArgs, domain+"@"+sshHost)
	if len(remote) > 0 {
		sshArgs = append(sshArgs, strings.Join(remote, " "))
	}

	run := exec.Command("ssh", sshArgs...)
	run.Stdin = os.Stdin
	run.Stdout = os.Stdout
	said := &bytes.Buffer{}
	run.Stderr = io.MultiWriter(os.Stderr, said)
	err := run.Run()
	if err == nil {
		return 0
	}
	if exit, ok := err.(*exec.ExitError); ok {
		if strings.Contains(said.String(), "Permission denied (publickey") {
			fmt.Fprintln(os.Stderr, "kodo: the site accepted none of the SSH keys offered. Add yours with:")
			fmt.Fprintln(os.Stderr, "  kodo ssh-keys add <public key file>")
			fmt.Fprintf(os.Stderr, "Add --site %s to give it access to this site only.\n", domain)
			fmt.Fprintln(os.Stderr, "To sign in with a key ssh doesn't offer on its own, use -i <key file>.")
		}
		return exit.ExitCode()
	}
	fmt.Fprintf(os.Stderr, "kodo: could not run ssh: %s\n", err)
	return 1
}
