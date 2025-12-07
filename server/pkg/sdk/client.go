// Package sdk provides API Client bindings.
package sdk

import (
	"bytes"
	"encoding/json"
	"net/http"

	apirules "github.com/donovandicks/rgo/server/pkg/api/rules"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(opts ...ClientOption) *Client {
	client := &Client{}

	for _, opt := range opts {
		opt(client)
	}

	if client.httpClient == nil {
		client.httpClient = http.DefaultClient
	}

	return client
}

func (c *Client) FormatRule(input *apirules.FormatRuleInput) (*apirules.FormatRuleOutput, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/format",
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, err
	}

	// nolint:errcheck
	defer resp.Body.Close()

	output := &apirules.FormatRuleOutput{}
	if err := json.NewDecoder(resp.Body).Decode(&output.Body); err != nil {
		return nil, err
	}
	return output, nil
}
