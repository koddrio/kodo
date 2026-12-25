package main

import (
	"fmt"
	"net/url"
	"strings"
)

// variableKey is environment.NAME, or secret.NAME with --secret. A name
// that already says which it is stays as it was typed.
func variableKey(c *ctx, name string) string {
	if strings.HasPrefix(name, "environment.") || strings.HasPrefix(name, "secret.") {
		return name
	}
	if c.has("secret") {
		return "secret." + name
	}
	return "environment." + name
}

func variablesList(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	list, err := c.api.get(sitePath(c.args[0], "variables/"))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, variable := range items(list) {
		value := str(variable["value"])
		if str(variable["kind"]) == "secret" {
			value = "(secret)"
		}
		rows = append(rows, []string{str(variable["name"]), str(variable["kind"]), value, str(variable["updated"])})
	}
	table([]string{"NAME", "KIND", "VALUE", "UPDATED"}, rows)
	return nil
}

func variablesSet(c *ctx) error {
	if err := c.exactly(3); err != nil {
		return err
	}
	key := variableKey(c, c.args[1])
	variable, err := c.api.do("PUT", sitePath(c.args[0], "variables/"+url.PathEscape(key)+"/"), map[string]any{"value": c.args[2]})
	if err != nil {
		return err
	}
	if err := followChange(c, variable); err != nil {
		return err
	}
	if asJSON {
		return printJSON(variable)
	}
	fmt.Printf("Set %s.\n", str(variable["key"]))
	return nil
}

func variablesRemove(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	key := variableKey(c, c.args[1])
	removed, err := c.api.do("DELETE", sitePath(c.args[0], "variables/"+url.PathEscape(key)+"/"), nil)
	if err != nil {
		return err
	}
	if err := followChange(c, removed); err != nil {
		return err
	}
	if asJSON {
		return printJSON(removed)
	}
	fmt.Printf("Removed %s.\n", key)
	return nil
}
