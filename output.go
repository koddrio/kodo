package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

// Set by --json: print what the API answered and nothing else.
var asJSON bool

// str is a value of the API's as text. null is "".
func str(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	case bool:
		if typed {
			return "yes"
		}
		return "no"
	case []any:
		parts := []string{}
		for _, item := range typed {
			parts = append(parts, str(item))
		}
		return strings.Join(parts, ", ")
	case map[string]any:
		return refName(typed)
	}
	return fmt.Sprint(value)
}

// refName is what a site, client, person or API key named inside something
// else is called: a staging site after its production site, and someone who
// has not accepted their invitation by their email.
func refName(ref map[string]any) string {
	name := str(ref["name"])
	if name == "" {
		name = str(ref["email"])
	}
	if name == "" {
		name = str(ref["id"])
	}
	if parent, ok := ref["parent"].(map[string]any); ok {
		return str(parent["name"]) + " - " + name
	}
	return name
}

// refID is the ID of something named inside something else.
func refID(value any) string {
	ref, _ := value.(map[string]any)
	return str(ref["id"])
}

func printJSON(value any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

// table prints rows under their headers, columns aligned.
func table(headers []string, rows [][]string) {
	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "Nothing to show.")
		return
	}
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, strings.Join(headers, "\t"))
	for _, row := range rows {
		fmt.Fprintln(writer, strings.Join(row, "\t"))
	}
	writer.Flush()
}

// fields prints one object, a label and a value on each line.
func fields(pairs [][2]string) {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, pair := range pairs {
		fmt.Fprintln(writer, pair[0]+"\t"+pair[1])
	}
	writer.Flush()
}

// size is a number of bytes as a person reads it.
func size(value any) string {
	number, ok := value.(json.Number)
	if !ok {
		return ""
	}
	bytes, err := number.Float64()
	if err != nil {
		return ""
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	unit := 0
	for bytes >= 1024 && unit < len(units)-1 {
		bytes = bytes / 1024
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%.0f B", bytes)
	}
	return fmt.Sprintf("%.1f %s", bytes, units[unit])
}

// short is the first line of a text, cut to a width.
func short(text string, width int) string {
	if at := strings.Index(text, "\n"); at >= 0 {
		text = text[:at]
	}
	runes := []rune(text)
	if len(runes) > width {
		return string(runes[:width-1]) + "…"
	}
	return text
}
