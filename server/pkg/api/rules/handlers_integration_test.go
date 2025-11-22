//go:build integration

package apirules_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	apirules "github.com/donovandicks/rgo/server/pkg/api/rules"
	"github.com/donovandicks/rgo/server/pkg/rules"

	"github.com/stretchr/testify/assert"
)

func TestEvaluate_Integration(t *testing.T) {
	active := true
	payload, _ := json.Marshal(struct {
		Rules []rules.Rule   `json:"rules"`
		Data  map[string]any `json:"data"`
	}{
		Rules: []rules.Rule{
			{
				Name:   "Gold Team Rule",
				Active: &active,
				Graph: &rules.Node{
					Condition: rules.Condition{
						Attribute: "team",
						Operation: rules.OpEquals,
						TestValue: "Gold Team",
					},
				},
			},
		},
		Data: map[string]any{"team": "Gold Team"},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"http://localhost:9000/api/rules/evaluate",
		bytes.NewReader(payload),
	)
	req.Header.Add("Content-Type", "application/json")
	assert.NoError(t, err, "error building request")

	res, err := http.DefaultClient.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, 200, res.StatusCode)
	defer res.Body.Close() //nolint:errcheck

	var out apirules.EvaluateRuleOutput
	err = json.NewDecoder(res.Body).Decode(&out.Body)
	assert.NoError(t, err)

	assert.Equal(t, 1, len(out.Body.Results))
	assert.True(t, out.Body.Results[0].Passed)
}
