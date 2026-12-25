package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// findUser is a user by their ID or their email address.
func findUser(c *ctx, given string) (map[string]any, error) {
	if strings.HasPrefix(given, "user_") {
		return c.api.get("/users/" + given + "/")
	}
	list, err := c.api.get("/users/?email=" + url.QueryEscape(given))
	if err != nil {
		return nil, err
	}
	found := items(list)
	if len(found) == 0 {
		return nil, fmt.Errorf("no user has the email address %s", given)
	}
	return found[0], nil
}

// siteList is what --sites was given, as the API takes it.
func siteList(given string) []string {
	sites := []string{}
	for _, site := range strings.Split(given, ",") {
		if strings.TrimSpace(site) != "" {
			sites = append(sites, strings.TrimSpace(site))
		}
	}
	return sites
}

func printUser(user map[string]any) error {
	if asJSON {
		return printJSON(user)
	}
	pairs := [][2]string{
		{"ID", str(user["id"])},
		{"Name", str(user["name"])},
		{"Email", str(user["email"])},
		{"Role", str(user["role"])},
		{"Client", str(user["client"])},
		{"Status", str(user["status"])},
	}
	if user["sites"] != nil {
		pairs = append(pairs, [2]string{"Sites", str(user["sites"])})
	}
	pairs = append(pairs, [2]string{"Invited by", str(user["invited_by"])})
	if user["expires"] != nil {
		pairs = append(pairs, [2]string{"Expires", str(user["expires"])})
	}
	pairs = append(pairs, [2]string{"Created", str(user["created"])})
	fields(pairs)
	return nil
}

// reach says in plain words which sites a team role opens.
func reach(user map[string]any) string {
	role := str(user["role"])
	if role == "billing" {
		return "billing and client details, and no sites"
	}
	if role != "collaborator" {
		return "every site in the account"
	}
	sites, _ := user["sites"].([]any)
	if len(sites) == 0 {
		return "no sites yet"
	}
	if len(sites) == 1 {
		return "1 site"
	}
	return fmt.Sprintf("%d sites", len(sites))
}

func usersList(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	query := url.Values{}
	if c.has("client") {
		if c.flag("client") == "none" {
			query.Set("client", "none")
		} else {
			client, err := findClient(c, c.flag("client"))
			if err != nil {
				return err
			}
			query.Set("client", str(client["id"]))
		}
	}
	if c.has("role") {
		query.Set("role", c.flag("role"))
	}
	path := "/users/"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	list, err := c.api.get(path)
	if err != nil {
		return err
	}
	// --pending is everyone who has not accepted, whether or not their
	// invitation has run out.
	listed := []map[string]any{}
	for _, user := range items(list) {
		if c.has("pending") && str(user["status"]) == "active" {
			continue
		}
		listed = append(listed, user)
	}
	if asJSON {
		return printJSON(map[string]any{"object": "list", "data": listed})
	}
	rows := [][]string{}
	for _, user := range listed {
		rows = append(rows, []string{
			str(user["id"]), str(user["email"]), str(user["name"]),
			str(user["role"]), str(user["client"]), str(user["status"]),
		})
	}
	table([]string{"ID", "EMAIL", "NAME", "ROLE", "CLIENT", "STATUS"}, rows)
	return nil
}

func usersShow(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	user, err := findUser(c, c.args[0])
	if err != nil {
		return err
	}
	return printUser(user)
}

func usersInvite(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	if !c.has("role") {
		return usageError("--role is required")
	}
	body := map[string]any{"email": c.args[0], "role": c.flag("role")}
	if c.has("sites") {
		body["sites"] = siteList(c.flag("sites"))
	}
	user, err := c.api.do("POST", "/users/", body)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(user)
	}
	fmt.Printf("Invited %s to the team as %s. Access: %s.\n\n", str(user["email"]), str(user["role"]), reach(user))
	return printUser(user)
}

func clientsInvite(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	if !c.has("role") {
		return usageError("--role is required")
	}
	client, err := findClient(c, c.args[0])
	if err != nil {
		return err
	}
	body := map[string]any{"email": c.args[1], "role": c.flag("role")}
	user, err := c.api.do("POST", "/clients/"+str(client["id"])+"/users/", body)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(user)
	}
	fmt.Printf(
		"Invited %s to the client %s as %s. Access: the sites of %s only.\n\n",
		str(user["email"]), str(client["name"]), str(user["role"]), str(client["name"]))
	return printUser(user)
}

func usersSet(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	if !c.has("role") && !c.has("sites") {
		return usageError("give --role, --sites or both")
	}
	user, err := findUser(c, c.args[0])
	if err != nil {
		return err
	}
	body := map[string]any{}
	if c.has("role") {
		body["role"] = c.flag("role")
	}
	if c.has("sites") {
		body["sites"] = siteList(c.flag("sites"))
	}
	changed, err := c.api.do("PATCH", "/users/"+str(user["id"])+"/", body)
	if err != nil {
		return err
	}
	return printUser(changed)
}

func usersResend(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	user, err := findUser(c, c.args[0])
	if err != nil {
		return err
	}
	sent, err := c.api.do("POST", "/users/"+str(user["id"])+"/resend/", nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(sent)
	}
	fmt.Printf("Sent %s a new invitation. It expires %s.\n", str(sent["email"]), str(sent["expires"]))
	return nil
}

func usersDelete(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	user, err := findUser(c, c.args[0])
	if err != nil {
		return err
	}
	accepted := str(user["status"]) == "active"
	question := fmt.Sprintf("Revoke the invitation to %s?", str(user["email"]))
	if accepted {
		question = fmt.Sprintf("Delete the user %s (%s)? They lose access straight away.", str(user["name"]), str(user["email"]))
	}
	if !c.confirm(question) {
		return errors.New("nothing was deleted")
	}
	deleted, err := c.api.do("DELETE", "/users/"+str(user["id"])+"/", nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(deleted)
	}
	if accepted {
		fmt.Printf("Deleted %s.\n", str(user["email"]))
	} else {
		fmt.Printf("Revoked the invitation to %s.\n", str(user["email"]))
	}
	return nil
}
