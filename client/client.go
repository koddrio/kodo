package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(method, path string, body, result interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.baseURL+"/1.0"+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var e struct {
			Error APIError `json:"error"`
		}
		if jsonErr := json.Unmarshal(data, &e); jsonErr == nil && e.Error.Code != "" {
			return &e.Error
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if result != nil && len(data) > 0 {
		return json.Unmarshal(data, result)
	}
	return nil
}

func (c *Client) BaseURL() string {
	return c.baseURL
}

func (c *Client) Get(path string, result interface{}) error {
	return c.do("GET", path, nil, result)
}

func (c *Client) Post(path string, body, result interface{}) error {
	return c.do("POST", path, body, result)
}

func (c *Client) Patch(path string, body, result interface{}) error {
	return c.do("PATCH", path, body, result)
}

func (c *Client) Delete(path string, result ...interface{}) error {
	var r interface{}
	if len(result) > 0 {
		r = result[0]
	}
	return c.do("DELETE", path, nil, r)
}

// Wait polls a job until it finishes or fails, calling onProgress for each new progress message.
func (c *Client) Wait(jobID string, onProgress func(string)) error {
	seen := 0
	for {
		var job Job
		if err := c.Get("/jobs/"+jobID+"/", &job); err != nil {
			return err
		}
		for i := seen; i < len(job.Progress); i++ {
			if msg, ok := job.Progress[i]["message"].(string); ok && onProgress != nil {
				onProgress(msg)
			}
		}
		seen = len(job.Progress)
		switch job.Status {
		case "finished":
			return nil
		case "failed":
			errMsg := "job failed"
			if job.Result != nil {
				if msg, ok := job.Result["error"].(string); ok {
					errMsg = msg
				}
			}
			return fmt.Errorf("%s", errMsg)
		case "stopped", "canceled":
			return fmt.Errorf("job %s", job.Status)
		}
		time.Sleep(3 * time.Second)
	}
}

// WaitDomain polls a domain until it becomes active or times out.
func (c *Client) WaitDomain(domainID string, onStatus func(string)) error {
	deadline := time.Now().Add(10 * time.Minute)
	last := ""
	for time.Now().Before(deadline) {
		var domain Domain
		if err := c.Get("/domains/"+domainID+"/", &domain); err != nil {
			return err
		}
		if domain.Status != last {
			last = domain.Status
			if onStatus != nil {
				onStatus(domain.Status)
			}
		}
		switch domain.Status {
		case "active":
			return nil
		case "timeout":
			return fmt.Errorf("domain verification timed out")
		}
		time.Sleep(10 * time.Second)
	}
	return fmt.Errorf("gave up waiting for domain after 10 minutes")
}
