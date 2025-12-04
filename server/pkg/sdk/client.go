package sdk

import (
	"bytes"
	"encoding/json"
	"net/http"

	apirules "github.com/donovandicks/rgo/server/pkg/api/rules"
)

type Client struct {
	baseUrl string
	client  *http.Client
}

type ClientOption func(*Client)

func NewClient(opts ...ClientOption) *Client {
	return &Client{client: http.DefaultClient}
}

func (c *Client) FormatRule(input *apirules.FormatRuleInput) (*apirules.FormatRuleOutput, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Post(
		c.baseUrl+"/format",
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	output := &apirules.FormatRuleOutput{}
	if err := json.NewDecoder(resp.Body).Decode(&output.Body); err != nil {
		return nil, err
	}
	return output, nil
}
