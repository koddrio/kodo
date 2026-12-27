package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// settings reads key=value arguments into a site's config. A whole number
// is sent as a number, anything else as text.
func settings(pairs []string) (map[string]any, error) {
	config := map[string]any{}
	for _, pair := range pairs {
		at := strings.Index(pair, "=")
		if at <= 0 {
			return nil, usageError("a setting is written key=value, and this is not: " + pair)
		}
		key := pair[:at]
		value := pair[at+1:]
		if number, err := strconv.Atoi(value); err == nil {
			config[key] = number
		} else {
			config[key] = value
		}
	}
	return config, nil
}

func printSite(site map[string]any) error {
	if asJSON {
		return printJSON(site)
	}
	pairs := [][2]string{
		{"ID", str(site["id"])},
		{"Name", str(site["name"])},
		{"Status", str(site["status"])},
		{"URL", str(site["url"])},
		{"Region", str(site["region"])},
		{"Client", str(site["client"])},
	}
	if site["parent"] != nil {
		pairs = append(pairs, [2]string{"Staging of", str(site["parent"])})
	}
	pairs = append(pairs,
		[2]string{"Staging sites", str(site["staging"])},
		[2]string{"Tags", str(site["tags"])},
		[2]string{"Collaborators", str(site["collaborators"])},
		[2]string{"WordPress", str(site["wordpress.version"])},
		[2]string{"PHP", str(site["php.version"])},
	)
	if usage, ok := site["usage"].(map[string]any); ok {
		days := str(usage["days"])
		// A site not measured yet has used nothing that is known of.
		used := "0 B"
		if usage["storage.used"] != nil {
			used = size(usage["storage.used"])
		}
		storage := used + " of " + size(usage["storage.max"])
		pairs = append(pairs,
			[2]string{"Storage", storage},
			[2]string{"Bandwidth", size(usage["http.bandwidth.used"]) + " in " + days + " days"},
			[2]string{"Visits", str(usage["http.visits"]) + " in " + days + " days"},
		)
	}
	pairs = append(pairs, [2]string{"Created", str(site["created"])})
	fields(pairs)

	config, _ := site["config"].(map[string]any)
	if len(config) == 0 {
		return nil
	}
	keys := []string{}
	for key := range config {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	settings := [][2]string{}
	for _, key := range keys {
		settings = append(settings, [2]string{key, str(config[key])})
	}
	fmt.Println()
	fields(settings)
	return nil
}

func sitesList(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	list, err := c.api.list("/sites/", 0)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, site := range items(list) {
		kind := "production"
		if site["parent"] != nil {
			kind = "staging"
		}
		rows = append(rows, []string{str(site["domain"]), str(site["name"]), kind, str(site["status"]), str(site["wordpress.version"]), str(site["php.version"]), str(site["id"])})
	}
	table([]string{"DOMAIN", "NAME", "KIND", "STATUS", "WORDPRESS", "PHP", "ID"}, rows)
	return nil
}

func sitesCreate(c *ctx) error {
	if err := c.need(1); err != nil {
		return err
	}
	body := map[string]any{"name": c.args[0]}
	config, err := settings(c.args[1:])
	if err != nil {
		return err
	}
	if len(config) > 0 {
		body["config"] = config
	}
	if c.has("client") {
		client, err := findClient(c, c.flag("client"))
		if err != nil {
			return err
		}
		body["client"] = client["id"]
	}
	if c.has("region") {
		body["region"] = c.flag("region")
	}
	if c.has("admin-email") {
		body["admin_email"] = c.flag("admin-email")
	}
	if c.has("template") {
		body["template"] = c.flag("template")
	}
	last, err := start(c, "POST", "/sites/", body)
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

func sitesShow(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	site, err := c.api.get(sitePath(c.args[0], ""))
	if err != nil {
		return err
	}
	if !asJSON {
		// Someone who has not accepted their invitation has no name yet.
		listed, _ := site["collaborators"].([]any)
		named := []any{}
		for _, each := range listed {
			user, _ := each.(map[string]any)
			if user["name"] != nil {
				named = append(named, fmt.Sprintf("%s <%s>", str(user["name"]), str(user["email"])))
			} else {
				named = append(named, fmt.Sprintf("%s (pending)", str(user["email"])))
			}
		}
		site["collaborators"] = named
	}
	return printSite(site)
}

func sitesRename(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	site, err := c.api.do("PATCH", sitePath(c.args[0], ""), map[string]any{"name": c.args[1]})
	if err != nil {
		return err
	}
	return printSite(site)
}

func sitesMove(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	body := map[string]any{"client": nil}
	if c.args[1] != "none" {
		client, err := findClient(c, c.args[1])
		if err != nil {
			return err
		}
		body["client"] = client["id"]
	}
	site, err := c.api.do("PATCH", sitePath(c.args[0], ""), body)
	if err != nil {
		return err
	}
	return printSite(site)
}

func sitesSet(c *ctx) error {
	if err := c.need(2); err != nil {
		return err
	}
	config, err := settings(c.args[1:])
	if err != nil {
		return err
	}
	site, err := c.api.do("PATCH", sitePath(c.args[0], ""), map[string]any{"config": config})
	if err != nil {
		return err
	}
	if err := followChange(c, site); err != nil {
		return err
	}
	return printSite(site)
}

func sitesDelete(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	site, err := c.api.get(sitePath(c.args[0], ""))
	if err != nil {
		return err
	}
	question := fmt.Sprintf("Delete %s (%s)?", str(site["name"]), str(site["domain"]))
	staging, _ := site["staging"].([]any)
	if len(staging) > 0 {
		question = fmt.Sprintf("Delete %s (%s) and its %d staging sites?", str(site["name"]), str(site["domain"]), len(staging))
	}
	if !c.confirm(question) {
		return errors.New("nothing was deleted")
	}
	_, err = start(c, "DELETE", sitePath(str(site["id"]), ""), nil)
	return err
}

func sitesSuspend(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	_, err := start(c, "POST", sitePath(c.args[0], "suspend/"), nil)
	return err
}

func sitesUnsuspend(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	_, err := start(c, "POST", sitePath(c.args[0], "unsuspend/"), nil)
	return err
}

func sitesLogin(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	link, err := c.api.do("POST", sitePath(c.args[0], "login/"), nil)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(link)
	}
	if c.has("open") {
		return open(str(link["url"]))
	}
	fmt.Println(str(link["url"]))
	fmt.Fprintf(os.Stderr, "The link works for %s seconds.\n", str(link["expires_in"]))
	return nil
}

// open hands a link to the system's browser.
func open(link string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", link).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", link).Start()
	}
	return exec.Command("xdg-open", link).Start()
}
