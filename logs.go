package main

import (
	"fmt"
	"net/url"
	"time"
)

// How often a followed log is asked for its new lines.
const logsEvery = 2 * time.Second

// logsRead prints the newest lines of a log, and with --follow the lines
// that come after them until it is stopped.
func logsRead(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	query := url.Values{}
	query.Set("log", c.args[1])
	for _, name := range []string{"lines", "since", "q", "status", "method", "slower", "level"} {
		if c.has(name) {
			query.Set(name, c.flag(name))
		}
	}

	last := ""
	for {
		list, err := c.api.get(sitePath(c.args[0], "logs/") + "?" + query.Encode())
		if err != nil {
			// A key reads one site's logs once a second.
			if failure, ok := err.(*apiError); ok && failure.Status == 429 {
				wait := failure.RetryAfter
				if wait < 1 {
					wait = 1
				}
				time.Sleep(time.Duration(wait) * time.Second)
				continue
			}
			return err
		}
		lines := items(list)
		if asJSON && !c.has("follow") {
			return printJSON(list)
		}
		for _, line := range lines {
			if asJSON {
				if err := printJSON(line); err != nil {
					return err
				}
			} else {
				fmt.Println(str(line["line"]))
			}
			last = str(line["time"])
		}
		if !c.has("follow") {
			return nil
		}
		if last != "" {
			query.Set("after", last)
			query.Del("since")
		}
		time.Sleep(logsEvery)
	}
}
