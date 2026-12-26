package main

import (
	"net/url"
	"regexp"
	"strconv"
	"time"
)

var ago = regexp.MustCompile(`^(\d+)([mhd])$`)

// since is what --since was given, as the API takes a time: 15m, 1h and 2d
// count back from now, and anything else is sent as it is.
func since(given string) string {
	found := ago.FindStringSubmatch(given)
	if found == nil {
		return given
	}
	count, _ := strconv.Atoi(found[1])
	unit := time.Minute
	if found[2] == "h" {
		unit = time.Hour
	}
	if found[2] == "d" {
		unit = 24 * time.Hour
	}
	return time.Now().UTC().Add(-time.Duration(count) * unit).Format("2006-01-02T15:04:05Z")
}

func activityList(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	most, err := c.limit()
	if err != nil {
		return err
	}
	query := url.Values{}
	if c.has("site") {
		query.Set("site", c.flag("site"))
	}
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
	if c.has("user") {
		user, err := findUser(c, c.flag("user"))
		if err != nil {
			return err
		}
		query.Set("user", str(user["id"]))
	}
	if c.has("kind") {
		query.Set("kind", c.flag("kind"))
	}
	if c.has("action") {
		query.Set("action", c.flag("action"))
	}
	if c.has("since") {
		query.Set("since", since(c.flag("since")))
	}
	path := "/activity/"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	list, err := c.api.list(path, most)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, entry := range items(list) {
		rows = append(rows, []string{
			str(entry["created"]), str(entry["user_name"]), str(entry["text"]),
			str(entry["site"]), str(entry["api_key_name"]),
		})
	}
	table([]string{"CREATED", "USER", "ACTIVITY", "SITE", "API KEY"}, rows)
	return nil
}
