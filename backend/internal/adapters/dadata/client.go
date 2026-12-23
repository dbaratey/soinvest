package dadata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/soinvest/soinvest/backend/internal/ports/out"
)

type Client struct {
	apiKey string
	http   *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: strings.TrimSpace(apiKey),
		http:   &http.Client{Timeout: 8 * time.Second},
	}
}

func (c *Client) Suggest(ctx context.Context, query string) ([]out.BankSuggestion, error) {
	q := strings.TrimSpace(query)
	if c.apiKey == "" || q == "" {
		return []out.BankSuggestion{}, nil
	}
	body, _ := json.Marshal(map[string]any{"query": q, "count": 7})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://suggestions.dadata.ru/suggestions/api/4_1/rs/suggest/bank",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Token "+c.apiKey)

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("dadata bank suggest: HTTP %d", res.StatusCode)
	}
	var parsed struct {
		Suggestions []struct {
			Value string `json:"value"`
			Data  struct {
				BIC                  string `json:"bic"`
				Name                 struct {
					Payment string `json:"payment"`
					Short   string `json:"short"`
				} `json:"name"`
				CorrespondentAccount string `json:"correspondent_account"`
			} `json:"data"`
		} `json:"suggestions"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	outList := make([]out.BankSuggestion, 0, len(parsed.Suggestions))
	for _, s := range parsed.Suggestions {
		name := strings.TrimSpace(s.Data.Name.Payment)
		if name == "" {
			name = strings.TrimSpace(s.Data.Name.Short)
		}
		if name == "" {
			name = strings.TrimSpace(s.Value)
		}
		bic := strings.TrimSpace(s.Data.BIC)
		if bic == "" {
			continue
		}
		outList = append(outList, out.BankSuggestion{
			BIC:                  bic,
			Name:                 name,
			CorrespondentAccount: strings.TrimSpace(s.Data.CorrespondentAccount),
		})
	}
	return outList, nil
}
