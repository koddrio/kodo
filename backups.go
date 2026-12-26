package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
)

func printBackup(backup map[string]any) error {
	if asJSON {
		return printJSON(backup)
	}
	fields([][2]string{
		{"ID", str(backup["id"])},
		{"Name", str(backup["name"])},
		{"Status", str(backup["status"])},
		{"Size", size(backup["bytes"])},
		{"Reason", str(backup["reason"])},
		{"Download", str(backup["download"])},
		{"Created", str(backup["created"])},
	})
	return nil
}

func backupsList(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	most, err := c.limit()
	if err != nil {
		return err
	}
	list, err := c.api.list(sitePath(c.args[0], "backups/"), most)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(list)
	}
	rows := [][]string{}
	for _, backup := range items(list) {
		name := str(backup["name"])
		if name == "" {
			name = str(backup["reason"])
		}
		rows = append(rows, []string{str(backup["id"]), name, str(backup["status"]), size(backup["bytes"]), str(backup["created"])})
	}
	table([]string{"ID", "NAME", "STATUS", "SIZE", "CREATED"}, rows)
	return nil
}

func backupsCreate(c *ctx) error {
	if err := c.exactly(1); err != nil {
		return err
	}
	body := map[string]any{}
	if c.has("name") {
		body["name"] = c.flag("name")
	}
	last, err := start(c, "POST", sitePath(c.args[0], "backups/"), body)
	if err != nil {
		return err
	}
	if asJSON || c.has("no-wait") {
		return nil
	}
	data, _ := last["data"].(map[string]any)
	fmt.Println(str(data["backup_id"]))
	return nil
}

func backupsShow(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	backup, err := c.api.get(sitePath(c.args[0], "backups/"+c.args[1]+"/"))
	if err != nil {
		return err
	}
	return printBackup(backup)
}

func backupsRestore(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	body := map[string]any{}
	what := "files and database"
	if c.has("type") {
		body["type"] = c.flag("type")
		if c.flag("type") != "full" {
			what = c.flag("type")
		}
	}
	if !c.confirm(fmt.Sprintf("Replace the %s of %s with the backup %s?", what, c.args[0], c.args[1])) {
		return errors.New("nothing was restored")
	}
	_, err := start(c, "POST", sitePath(c.args[0], "backups/"+c.args[1]+"/restore/"), body)
	return err
}

// backupsDownload prepares the download, waits for it and saves the file.
func backupsDownload(c *ctx) error {
	if err := c.exactly(2); err != nil {
		return err
	}
	body := map[string]any{}
	if c.has("type") {
		body["type"] = c.flag("type")
	}
	_, err := start(c, "POST", sitePath(c.args[0], "backups/"+c.args[1]+"/download/"), body)
	if err != nil || c.has("no-wait") {
		return err
	}
	backup, err := c.api.get(sitePath(c.args[0], "backups/"+c.args[1]+"/"))
	if err != nil {
		return err
	}
	link := str(backup["download"])
	if link == "" {
		return errors.New("the download was prepared, but the backup has no link")
	}

	name := c.flag("output")
	if name == "" {
		name = c.args[1]
		if parsed, err := url.Parse(link); err == nil && path.Base(parsed.Path) != "/" && path.Base(parsed.Path) != "." {
			name = path.Base(parsed.Path)
		}
	}
	if _, err := os.Stat(name); err == nil {
		if !c.confirm(fmt.Sprintf("%s is already there. Replace it?", name)) {
			return errors.New("nothing was downloaded")
		}
	}
	response, err := http.Get(link)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return fmt.Errorf("the download answered %d", response.StatusCode)
	}
	file, err := os.Create(name)
	if err != nil {
		return err
	}
	written, err := io.Copy(file, response.Body)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Saved %s, %d bytes.\n", name, written)
	return nil
}
