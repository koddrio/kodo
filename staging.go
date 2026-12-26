package main

import (
	"errors"
	"fmt"
	"strings"
)

func stagingCreate(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	body := map[string]any{}
	for _, name := range []string{"name", "backup", "username", "password", "branch"} {
		if c.has(name) {
			body[name] = c.flag(name)
		}
	}
	if c.has("secrets") {
		body["secrets"] = strings.Split(c.flag("secrets"), ",")
	}
	if c.has("auto") {
		body["auto"] = true
	}
	if c.has("no-environment") {
		body["environment"] = false
	}
	if c.has("no-cron") {
		body["cron"] = false
	}
	if c.has("no-keys") {
		body["keys"] = false
	}
	last, err := start(c, "POST", sitePath(c.args[0], "staging/"), body)
	if err != nil {
		return err
	}
	if asJSON || c.has("no-wait") {
		return nil
	}
	site, err := c.api.get(sitePath(refID(last["site"]), ""))
	if err != nil {
		return err
	}
	return printSite(site)
}

func stagingPull(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	if !c.has("type") {
		return usageError("--type is required: full, files or database")
	}
	body := map[string]any{"type": c.flag("type")}
	if c.has("backup") {
		body["backup"] = c.flag("backup")
	}
	if !c.confirm(fmt.Sprintf("Replace %s on the staging site %s with production's?", c.flag("type"), c.args[0])) {
		return errors.New("nothing was copied")
	}
	_, err := start(c, "POST", sitePath(c.args[0], "pull/"), body)
	return err
}

func stagingPush(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	if !c.has("type") {
		return usageError("--type is required: full, files or database")
	}
	if !c.confirm(fmt.Sprintf("Replace %s on the production site with the staging site %s's?", c.flag("type"), c.args[0])) {
		return errors.New("nothing was copied")
	}
	_, err := start(c, "POST", sitePath(c.args[0], "push/"), map[string]any{"type": c.flag("type")})
	return err
}
