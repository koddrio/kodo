package main

import (
	"errors"
	"fmt"
)

func updatesList(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	list, err := c.api.get(sitePath(c.args[0], "updates/"))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, update := range items(list) {
		rows = append(rows, []string{str(update["id"]), str(update["title"]), str(update["version"]), str(update["update_version"])})
	}
	table([]string{"ID", "TITLE", "INSTALLED", "AVAILABLE"}, rows)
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
