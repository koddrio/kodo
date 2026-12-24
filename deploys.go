package main

import (
	"fmt"
)

func printBuild(build map[string]any) error {
	if asJSON {
		return printJSON(build)
	}
	fields([][2]string{
		{"ID", str(build["id"])},
		{"Status", str(build["status"])},
		{"Branch", str(build["branch"])},
		{"Commit", str(build["commit"])},
		{"Message", str(build["message"])},
		{"Author", str(build["author"])},
		{"Error", str(build["error"])},
		{"Created", str(build["created"])},
		{"Deployed", str(build["deployed"])},
	})
	return nil
}

func deploysList(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	deploy, err := c.api.get(sitePath(c.args[0], "deploy/"))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(deploy)
	}
	if deploy["repository"] == nil {
		fmt.Println("No repository is connected. Connect one in the dashboard, on the site's Deploy page.")
		return nil
	}
	fields([][2]string{
		{"Repository", str(deploy["repository"])},
		{"Branch", str(deploy["branch"])},
		{"Deploys each commit", str(deploy["auto"])},
		{"Running", str(deploy["current"])},
	})
	builds, _ := deploy["builds"].(map[string]any)
	rows := [][]string{}
	for _, build := range items(builds) {
		commit := str(build["commit"])
		if len(commit) > 7 {
			commit = commit[:7]
		}
		rows = append(rows, []string{str(build["id"]), str(build["status"]), commit, short(str(build["message"]), 50), str(build["created"])})
	}
	if len(rows) > 0 {
		fmt.Println()
		table([]string{"ID", "STATUS", "COMMIT", "MESSAGE", "CREATED"}, rows)
	}
	return nil
}

func deploysCheck(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	_, err := start(c, "POST", sitePath(c.args[0], "deploy/check/"), nil)
	return err
}

func deploysShow(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	build, err := c.api.get(sitePath(c.args[0], "builds/"+c.args[1]+"/"))
	if err != nil {
		return err
	}
	return printBuild(build)
}

func deploysDeploy(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	_, err := start(c, "POST", sitePath(c.args[0], "builds/"+c.args[1]+"/deploy/"), nil)
	return err
}

func deploysRebuild(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	_, err := start(c, "POST", sitePath(c.args[0], "builds/"+c.args[1]+"/rebuild/"), nil)
	return err
}
