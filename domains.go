package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// How long domains add waits for the record that validates the certificate.
const recordsWait = 60 * time.Second

// findDomain is a site's domain by its ID or its name.
func findDomain(c *ctx, site string, given string) (map[string]any, error) {
	if strings.HasPrefix(given, "dom_") {
		return c.api.get(sitePath(site, "domains/"+given+"/"))
	}
	list, err := c.api.get(sitePath(site, "domains/"))
	if err != nil {
		return nil, err
	}
	for _, domain := range items(list) {
		if strings.EqualFold(str(domain["name"]), given) {
			return domain, nil
		}
	}
	return nil, fmt.Errorf("the site has no domain %s", given)
}

func records(domain map[string]any) []map[string]any {
	found := []map[string]any{}
	list, _ := domain["records"].([]any)
	for _, item := range list {
		if record, ok := item.(map[string]any); ok {
			found = append(found, record)
		}
	}
	return found
}

func printRecords(domain map[string]any) {
	rows := [][]string{}
	for _, record := range records(domain) {
		rows = append(rows, []string{str(record["type"]), str(record["name"]), str(record["value"]), str(record["status"])})
	}
	if len(rows) > 0 {
		table([]string{"TYPE", "NAME", "VALUE", "STATUS"}, rows)
	}
}

func printDomain(domain map[string]any) error {
	if asJSON {
		return printJSON(domain)
	}
	fields([][2]string{
		{"ID", str(domain["id"])},
		{"Name", str(domain["name"])},
		{"Type", str(domain["type"])},
		{"Status", str(domain["status"])},
		{"Created", str(domain["created"])},
	})
	if len(records(domain)) > 0 {
		fmt.Println()
		printRecords(domain)
	}
	return nil
}

func domainsList(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	list, err := c.api.get(sitePath(c.args[0], "domains/"))
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, domain := range items(list) {
		rows = append(rows, []string{str(domain["name"]), str(domain["type"]), str(domain["status"]), str(domain["id"])})
	}
	table([]string{"NAME", "TYPE", "STATUS", "ID"}, rows)
	return nil
}

// domainsAdd adds the domain and prints the DNS records to add. It does not
// wait for the domain to go live: that is the customer's DNS to change.
func domainsAdd(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	body := map[string]any{"name": c.args[1], "type": "alias"}
	if c.has("type") {
		body["type"] = c.flag("type")
	}
	if c.has("validation") {
		body["validation"] = c.flag("validation")
	}
	started, err := c.api.do("POST", sitePath(c.args[0], "domains/"), body)
	if err != nil {
		return err
	}
	events := items(started)
	if len(events) == 0 {
		return fmt.Errorf("the API started the work without saying so")
	}
	data, _ := events[0]["data"].(map[string]any)
	path := sitePath(c.args[0], "domains/"+str(data["domain_id"])+"/")

	domain, err := c.api.get(path)
	if err != nil {
		return err
	}
	waited := time.Duration(0)
	for !c.has("no-wait") && waited < recordsWait {
		missing := false
		for _, record := range records(domain) {
			if record["value"] == nil {
				missing = true
			}
		}
		if !missing {
			break
		}
		time.Sleep(eventsEvery)
		waited += eventsEvery
		domain, err = c.api.get(path)
		if err != nil {
			return err
		}
	}
	if asJSON {
		return printJSON(domain)
	}
	fmt.Fprintf(os.Stderr, "Added %s. Add these records at your DNS provider:\n\n", str(domain["name"]))
	printRecords(domain)
	fmt.Fprintf(os.Stderr, "\nThe domain becomes active once the records are in place. Check with: kodo domains show %s %s\n", c.args[0], str(domain["name"]))
	return nil
}

func domainsShow(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	domain, err := findDomain(c, c.args[0], c.args[1])
	if err != nil {
		return err
	}
	return printDomain(domain)
}

func domainsSetType(c *ctx) error {
	if err := c.exactly(3); err != nil {
		return err
	}
	domain, err := findDomain(c, c.args[0], c.args[1])
	if err != nil {
		return err
	}
	changed, err := c.api.do("PATCH", sitePath(c.args[0], "domains/"+str(domain["id"])+"/"), map[string]any{"type": c.args[2]})
	if err != nil {
		return err
	}
	return printDomain(changed)
}

func domainsRemove(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	domain, err := findDomain(c, c.args[0], c.args[1])
	if err != nil {
		return err
	}
	if !c.confirm(fmt.Sprintf("Remove %s from the site?", str(domain["name"]))) {
		return fmt.Errorf("nothing was removed")
	}
	_, err = start(c, "DELETE", sitePath(c.args[0], "domains/"+str(domain["id"])+"/"), nil)
	return err
}
