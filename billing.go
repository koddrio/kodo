package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
)

// The statement's categories, in the order of the table's columns.
var categories = []string{
	"php.workers", "php.memory", "database.memory", "cache.memory", "storage.size", "backups", "http.bandwidth",
}

// commas is a whole number with its thousands apart: 1,204.
func commas(number int64) string {
	text := strconv.FormatInt(number, 10)
	out := ""
	for index, digit := range text {
		if index > 0 && (len(text)-index)%3 == 0 {
			out += ","
		}
		out += string(digit)
	}
	return out
}

// money is an amount of the API's, in dollars, as $1,204.16 or -$25.00.
// Nothing charged is a dash.
func money(value any) string {
	number, ok := value.(json.Number)
	if !ok {
		return "-"
	}
	dollars, err := number.Float64()
	if err != nil {
		return "-"
	}
	cents := int64(math.Round(math.Abs(dollars) * 100))
	text := fmt.Sprintf("$%s.%02d", commas(cents/100), cents%100)
	if dollars < 0 && cents > 0 {
		return "-" + text
	}
	return text
}

// gigabytes is a number of bytes in whole GB: 1,344.
func gigabytes(value any) string {
	number, ok := value.(json.Number)
	if !ok {
		return ""
	}
	bytes, err := number.Float64()
	if err != nil {
		return ""
	}
	return commas(int64(math.Round(bytes / 1024 / 1024 / 1024)))
}

func billingShow(c *ctx) error {
	if err := c.exactly(0); err != nil {
		return err
	}
	query := url.Values{}
	if c.has("month") {
		query.Set("month", c.flag("month"))
	}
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
	path := "/billing/"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	statement, err := c.api.get(path)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(statement)
	}

	rows := [][]string{}
	lines, _ := statement["sites"].([]any)
	for _, each := range lines {
		line, _ := each.(map[string]any)
		name := str(line["site_name"])
		if line["parent"] != nil {
			name = str(line["parent_name"]) + " - " + name
		}
		row := []string{name}
		amounts, _ := line["categories"].(map[string]any)
		for _, category := range categories {
			row = append(row, money(amounts[category]))
		}
		rows = append(rows, append(row, money(line["total"])))
	}
	if len(rows) > 0 {
		row := []string{"Total"}
		amounts, _ := statement["categories"].(map[string]any)
		for _, category := range categories {
			row = append(row, money(amounts[category]))
		}
		rows = append(rows, append(row, money(statement["sites_total"])))
	}
	table([]string{"SITE", "WORKERS", "MEMORY", "DATABASE", "CACHE", "STORAGE", "BACKUPS", "BANDWIDTH", "TOTAL"}, rows)

	// What the account owes is only in a statement of all of it.
	if _, whole := statement["total"]; !whole {
		return nil
	}
	owed := [][2]string{{"Sites", money(statement["sites_total"])}}
	if plan, ok := statement["plan"].(map[string]any); ok {
		owed = append(owed, [2]string{"Platform fee", money(plan["fee"])})
		credit := "Bandwidth credit, " + gigabytes(plan["bandwidth_used"])
		if plan["bandwidth_included"] != nil {
			credit += " of " + gigabytes(plan["bandwidth_included"])
		}
		owed = append(owed, [2]string{credit + " GB", money(plan["bandwidth_credit"])})
	}
	adjustments, _ := statement["adjustments"].([]any)
	for _, each := range adjustments {
		adjustment, _ := each.(map[string]any)
		owed = append(owed, [2]string{str(adjustment["description"]), money(adjustment["amount"])})
	}
	if _, open := statement["projected_total"]; open {
		owed = append(owed, [2]string{"Total so far", money(statement["total"])})
		owed = append(owed, [2]string{"Projected", money(statement["projected_total"])})
	} else {
		owed = append(owed, [2]string{"Total", money(statement["total"])})
	}
	fmt.Println()
	fields(owed)
	return nil
}
