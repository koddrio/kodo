package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// readKey asks for an API key without showing it. A key piped in is read as it is.
func readKey() (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, "API key: ")
		raw, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(raw)), nil
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", errors.New("no API key was given")
	}
	return strings.TrimSpace(line), nil
}

func login(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Add an API key in the dashboard, under Your account, API keys.")
	key, err := readKey()
	if err != nil {
		return err
	}
	if key == "" {
		return errors.New("no API key was given")
	}
	account, err := newClient(key).get("/account/")
	if err != nil {
		return err
	}
	path, err := saveKey(key)
	if err != nil {
		return err
	}
	user, _ := account["user"].(map[string]any)
	fmt.Printf("Signed in to %s as %s.\n", str(account["name"]), str(user["name"]))
	fmt.Printf("The key is saved in %s.\n", path)
	return nil
}

func logout(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	if err := removeKey(); err != nil {
		return err
	}
	fmt.Println("Signed out. The key itself still works until it is revoked in the dashboard.")
	return nil
}

func whoami(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	account, err := c.api.get("/account/")
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(account)
	}
	user, _ := account["user"].(map[string]any)
	key, _ := account["api_key"].(map[string]any)
	fields([][2]string{
		{"Account", str(account["name"])},
		{"Person", str(user["name"]) + " <" + str(user["email"]) + ">"},
		{"Role", str(user["role"])},
		{"API key", str(key["label"]) + " (" + str(key["access"]) + ")"},
	})
	return nil
}
