package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Register() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}

	reqBody := RegisterRequest{
		Name:     hostname,
		Hostname: hostname,
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := c.client.Post(
		c.baseURL+"/api/v1/agents",
		"application/json",
		bytes.NewBuffer(data),
	)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("registration failed: %s", resp.Status)
	}

	var a Agent

	if err := json.NewDecoder(resp.Body).Decode(&a); err != nil {
		return "", err
	}

	return a.ID.String(), nil
}

func (c *Client) Heartbeat(id string) error {
	req, err := http.NewRequest(
		http.MethodPost,
		c.baseURL+"/api/v1/agents/"+id+"/heartbeat",
		nil,
	)

	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("heartbeat failed: %s", resp.Status)
	}

	return nil
}