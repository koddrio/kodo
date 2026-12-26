package main

import (
	"errors"
	"fmt"
	"net/url"
)

func updatesList(c *ctx) error {
	if len(c.args) > 1 {
		return usageError("give one site, or none for every site")
	}
	filtered := c.has("client") || c.has("kind") || c.has("name")
	if len(c.args) == 1 && filtered {
		return usageError("--client, --kind and --name work only without a site")
	}
	var list map[string]any
	var err error
	if len(c.args) == 1 {
		list, err = c.api.get(sitePath(c.args[0], "updates/"))
	} else {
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
		if c.has("kind") {
			query.Set("kind", c.flag("kind"))
		}
		if c.has("name") {
			query.Set("name", c.flag("name"))
		}
		path := "/updates/"
		if len(query) > 0 {
			path += "?" + query.Encode()
		}
		list, err = c.api.list(path, 0)
	}
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, update := range items(list) {
		site := str(update["site_name"])
		if update["parent"] != nil {
			site = str(update["parent_name"]) + " - " + site
		}
		rows = append(rows, []string{site, str(update["title"]), str(update["version"]), str(update["update_version"]), str(update["id"])})
	}
	table([]string{"SITE", "TITLE", "INSTALLED", "AVAILABLE", "ID"}, rows)
	return nil
}

func updatesApply(c *ctx) error {
	if err := c.need(1); err != nil {
		return err
	}
	chosen := c.args[1:]
	if c.has("all") {
		if len(chosen) > 0 {
			return usageError("give IDs or --all, not both")
		}
		list, err := c.api.get(sitePath(c.args[0], "updates/"))
		if err != nil {
			return err
		}
		for _, update := range items(list) {
			chosen = append(chosen, str(update["id"]))
		}
		if len(chosen) == 0 {
			return errors.New("the site has no updates to apply")
		}
	}
	if len(chosen) == 0 {
		return usageError("give the IDs to update, or --all")
	}
	_, err := start(c, "POST", sitePath(c.args[0], "updates/"), map[string]any{"items": chosen})
	return err
}

func cachePurge(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	purged, err := c.api.do("POST", sitePath(c.args[0], "cache/purge/"), nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(purged)
	}
	if purged["edge_cache"] == true {
		fmt.Println("Purging the page cache and the edge cache.")
	} else {
		fmt.Println("Purging the page cache.")
	}
	return nil
}

func healthShow(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	list, err := c.api.get(sitePath(c.args[0], "health/"))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, check := range items(list) {
		rows = append(rows, []string{str(check["name"]), str(check["status"]), str(check["text"])})
	}
	table([]string{"CHECK", "STATUS", "FOUND"}, rows)
	return nil
}
