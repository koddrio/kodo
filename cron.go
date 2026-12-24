package main

import (
	"fmt"
)

func printCron(job map[string]any) error {
	if asJSON {
		return printJSON(job)
	}
	fields([][2]string{
		{"ID", str(job["id"])},
		{"Schedule", str(job["schedule"])},
		{"Command", str(job["command"])},
	})
	return nil
}

func cronList(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	list, err := c.api.get(sitePath(c.args[0], "cron/"))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, job := range items(list) {
		rows = append(rows, []string{str(job["id"]), str(job["schedule"]), str(job["command"])})
	}
	table([]string{"ID", "SCHEDULE", "COMMAND"}, rows)
	return nil
}

func cronAdd(c *ctx) error {
	if err := c.exactly(3); err != nil {
		return err
	}
	job, err := c.api.do("POST", sitePath(c.args[0], "cron/"), map[string]any{"schedule": c.args[1], "command": c.args[2]})
	if err != nil {
		return err
	}
	return printCron(job)
}

func cronUpdate(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	body := map[string]any{}
	if c.has("schedule") {
		body["schedule"] = c.flag("schedule")
	}
	if c.has("command") {
		body["command"] = c.flag("command")
	}
	if len(body) == 0 {
		return usageError("give --schedule, --command or both")
	}
	job, err := c.api.do("PATCH", sitePath(c.args[0], "cron/"+c.args[1]+"/"), body)
	if err != nil {
		return err
	}
	return printCron(job)
}

func cronRemove(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	removed, err := c.api.do("DELETE", sitePath(c.args[0], "cron/"+c.args[1]+"/"), nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(removed)
	}
	fmt.Printf("Removed %s.\n", c.args[1])
	return nil
}
