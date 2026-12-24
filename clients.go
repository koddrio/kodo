package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// findClient is a client by its ID or its name.
func findClient(c *ctx, given string) (map[string]any, error) {
	if strings.HasPrefix(given, "client_") {
		return c.api.get("/clients/" + given + "/")
	}
	list, err := c.api.get("/clients/")
	if err != nil {
		return nil, err
	}
	var found []map[string]any
	for _, client := range items(list) {
		if strings.EqualFold(str(client["name"]), given) {
			found = append(found, client)
		}
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("no client is named %s", given)
	}
	if len(found) > 1 {
		return nil, fmt.Errorf("%d clients are named %s. Use the client's ID.", len(found), given)
	}
	return found[0], nil
}

func printClient(client map[string]any) error {
	if asJSON {
		return printJSON(client)
	}
	fields([][2]string{
		{"ID", str(client["id"])},
		{"Name", str(client["name"])},
		{"Sites", str(client["sites"])},
		{"Created", str(client["created"])},
	})
	return nil
}

func clientsList(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	list, err := c.api.get("/clients/")
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, client := range items(list) {
		sites, _ := client["sites"].([]any)
		rows = append(rows, []string{str(client["id"]), str(client["name"]), strconv.Itoa(len(sites))})
	}
	table([]string{"ID", "NAME", "SITES"}, rows)
	return nil
}

func clientsAdd(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	client, err := c.api.do("POST", "/clients/", map[string]any{"name": c.args[0]})
	if err != nil {
		return err
	}
	return printClient(client)
}

func clientsShow(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	client, err := findClient(c, c.args[0])
	if err != nil {
		return err
	}
	return printClient(client)
}

func clientsRename(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	client, err := findClient(c, c.args[0])
	if err != nil {
		return err
	}
	renamed, err := c.api.do("PATCH", "/clients/"+str(client["id"])+"/", map[string]any{"name": c.args[1]})
	if err != nil {
		return err
	}
	return printClient(renamed)
}

func clientsDelete(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	client, err := findClient(c, c.args[0])
	if err != nil {
		return err
	}
	question := fmt.Sprintf("Delete the client %s and its people? Its sites stay, without a client.", str(client["name"]))
	if !c.confirm(question) {
		return errors.New("nothing was deleted")
	}
	deleted, err := c.api.do("DELETE", "/clients/"+str(client["id"])+"/", nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(deleted)
	}
	fmt.Printf("Deleted %s.\n", str(client["name"]))
	return nil
}
