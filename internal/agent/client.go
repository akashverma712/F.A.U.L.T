package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/akashverma712/faultline/internal/job"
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
	return c.HeartbeatContext(context.Background(), id)
}

func (c *Client) HeartbeatContext(
	ctx context.Context,
	id string,
) error {
	req, err := http.NewRequestWithContext(
		ctx,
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

func (c *Client) ReportMetrics(
	ctx context.Context,
	agentID string,
	metrics AgentMetrics,
) error {
	data, err := json.Marshal(metrics)
	if err != nil {
		return fmt.Errorf("marshal agent metrics: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/api/v1/agents/"+agentID+"/metrics",
		bytes.NewBuffer(data),
	)
	if err != nil {
		return fmt.Errorf("create metrics request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("send agent metrics: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("metrics reporting failed: %s", resp.Status)
	}

	return nil
}

func (c *Client) ClaimJob(
	ctx context.Context,
	agentID string,
) (*job.Job, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/api/v1/agents/"+agentID+"/jobs/claim",
		nil,
	)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("job claim failed: %s", resp.Status)
	}

	var j job.Job
	if err := json.NewDecoder(resp.Body).Decode(&j); err != nil {
		return nil, err
	}

	return &j, nil
}

func (c *Client) StartJob(
	ctx context.Context,
	jobID string,
	agentID string,
) error {
	body := map[string]interface{}{
		"agent_id": agentID,
	}

	return c.sendJobResult(
		ctx,
		"/api/v1/jobs/"+jobID+"/start",
		body,
	)
}

func (c *Client) CompleteJob(
	ctx context.Context,
	jobID string,
	agentID string,
	result json.RawMessage,
) error {
	body := map[string]interface{}{
		"agent_id": agentID,
		"result":   result,
	}

	return c.sendJobResult(
		ctx,
		"/api/v1/jobs/"+jobID+"/complete",
		body,
	)
}

func (c *Client) FailJob(
	ctx context.Context,
	jobID string,
	agentID string,
	result json.RawMessage,
) error {
	body := map[string]interface{}{
		"agent_id": agentID,
		"result":   result,
	}

	return c.sendJobResult(
		ctx,
		"/api/v1/jobs/"+jobID+"/fail",
		body,
	)
}

func (c *Client) sendJobResult(
	ctx context.Context,
	path string,
	body interface{},
) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+path,
		bytes.NewBuffer(data),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("job request failed (%s): %s", path, resp.Status)
	}

	return nil
}
