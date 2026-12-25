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
	return followEvents(c, started, asJSON)
}

// followEvents is follow for a command that prints something of its own
// with --json: it prints the events as JSON only when told to.
func followEvents(c *ctx, started map[string]any, eventsAsJSON bool) (map[string]any, error) {
	events := items(started)
	if len(events) == 0 {
		return nil, errors.New("the API started the work without saying so")
	}
	first := events[0]
	if c.has("no-wait") {
		if eventsAsJSON {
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
			if eventsAsJSON {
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

// followChange waits for a change that was saved as the API answered and
// reaches the site later: the answer's "event" is the one to follow. A
// change the containers need nothing for has none, and is done already.
func followChange(c *ctx, answer map[string]any) error {
	if answer["event"] == nil {
		return nil
	}
	started, err := c.api.get("/events/" + str(answer["event"]) + "/")
	if err != nil {
		return err
	}
	_, err = followEvents(c, started, false)
	return err
}
