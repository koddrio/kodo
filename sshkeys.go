package main

import (
	"fmt"
	"os"
	"strings"
)

// keysPath is the person's own SSH keys, or a site's with --site.
func keysPath(c *ctx, rest string) string {
	if c.has("site") {
		return sitePath(c.flag("site"), "ssh-keys/"+rest)
	}
	return "/users/me/ssh-keys/" + rest
}

func sshKeysList(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	list, err := c.api.get(keysPath(c, ""))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, key := range items(list) {
		rows = append(rows, []string{str(key["id"]), str(key["label"]), str(key["type"]), str(key["fingerprint"]), str(key["used"])})
	}
	table([]string{"ID", "LABEL", "TYPE", "FINGERPRINT", "LAST USED"}, rows)
	return nil
}

// sshKeysAdd takes the public key itself, or the path of a file that holds it.
func sshKeysAdd(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	public := c.args[0]
	if !strings.Contains(public, " ") {
		raw, err := os.ReadFile(public)
		if err != nil {
			return fmt.Errorf("%s is not a public key, and no file has that name", public)
		}
		public = strings.TrimSpace(string(raw))
	}
	body := map[string]any{"public_key": public}
	if c.has("label") {
		body["label"] = c.flag("label")
	}
	key, err := c.api.do("POST", keysPath(c, ""), body)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(key)
	}
	fmt.Printf("Added %s, %s.\n", str(key["label"]), str(key["id"]))
	return nil
}

func sshKeysRemove(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	removed, err := c.api.do("DELETE", keysPath(c, c.args[0]+"/"), nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(removed)
	}
	fmt.Printf("Removed %s.\n", c.args[0])
	return nil
}
