package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultAPI = "https://api.koddrio.com/1.1"

type client struct {
	base string
	key  string
	http *http.Client
}

// An error as the API answered it.
type apiError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter int
}

func (e *apiError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("the API answered %d", e.Status)
	}
	return e.Message
}

func newClient(key string) *client {
	base := strings.TrimRight(os.Getenv("KODDRIO_API_URL"), "/")
	if base == "" {
		base = defaultAPI
	}
	return &client{base: base, key: key, http: &http.Client{Timeout: 60 * time.Second}}
}

// do sends one request and returns the object the API answered.
func (c *client) do(method, path string, body any) (map[string]any, error) {
	var sent io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		sent = bytes.NewReader(raw)
	}
	request, err := http.NewRequest(method, c.base+path, sent)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.key)
	request.Header.Set("User-Agent", "kodo/"+version)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("could not reach the API: %w", err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	var answer map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	// A number stays as it was written, so an event's ID is not printed as 4.8213e+04.
	decoder.UseNumber()
	decodeErr := decoder.Decode(&answer)

	if response.StatusCode >= 400 {
		failure := &apiError{Status: response.StatusCode}
		if decodeErr == nil {
			if inner, ok := answer["error"].(map[string]any); ok {
				failure.Code = str(inner["code"])
				failure.Message = str(inner["message"])
			}
		}
		failure.RetryAfter, _ = strconv.Atoi(response.Header.Get("Retry-After"))
		return nil, failure
	}
	if decodeErr != nil {
		return nil, fmt.Errorf("the API answered %d with something that is not JSON", response.StatusCode)
	}
	return answer, nil
}

func (c *client) get(path string) (map[string]any, error) {
	return c.do("GET", path, nil)
}

// items are the objects of a list the API answered.
func items(list map[string]any) []map[string]any {
	found := []map[string]any{}
	data, _ := list["data"].([]any)
	for _, item := range data {
		if object, ok := item.(map[string]any); ok {
			found = append(found, object)
		}
	}
	return found
}

// sitePath is the path of a site, or of something under it.
func sitePath(site string, rest string) string {
	return "/sites/" + url.PathEscape(site) + "/" + rest
}
