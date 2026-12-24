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
	}
	return fmt.Sprint(value)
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
