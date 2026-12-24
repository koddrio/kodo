package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// How often the events of a piece of work are asked for.
const eventsEvery = 2 * time.Second

// follow takes the list a 202 answered and waits for the work to end,
// printing each event as it arrives. It returns the last event. With
// --no-wait it returns the first one at once.
func follow(c *ctx, started map[string]any) (map[string]any, error) {
	events := items(started)
	if len(events) == 0 {
		return nil, errors.New("the API started the work without saying so")
	}
	first := events[0]
	if c.has("no-wait") {
		if asJSON {
			return first, printJSON(started)
		}
		fmt.Fprintf(os.Stderr, "%s. Event %s.\n", str(first["text"]), str(first["id"]))
		return first, nil
	}

	seen := 0
	for {
		for _, event := range events[seen:] {
			fmt.Fprintln(os.Stderr, str(event["text"]))
		}
		seen = len(events)
		last := events[len(events)-1]
		action := str(last["action"])
		if strings.HasSuffix(action, ":finished") || strings.HasSuffix(action, ":failed") {
			if asJSON {
				if err := printJSON(map[string]any{"object": "list", "data": events}); err != nil {
					return nil, err
				}
			}
			if strings.HasSuffix(action, ":failed") {
				return last, errors.New("the work failed")
			}
			return last, nil
		}
		time.Sleep(eventsEvery)
		list, err := c.api.get("/events/" + str(first["id"]) + "/")
		if err != nil {
			return nil, err
		}
		if later := items(list); len(later) >= len(events) {
			events = later
		}
	}
}

// start sends a request that begins a piece of work, and follows it.
func start(c *ctx, method, path string, body any) (map[string]any, error) {
	started, err := c.api.do(method, path, body)
	if err != nil {
		return nil, err
	}
	return follow(c, started)
}
