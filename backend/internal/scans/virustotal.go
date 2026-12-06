package scans

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Stats struct {
	Malicious  int `json:"malicious"`
	Suspicious int `json:"suspicious"`
	Harmless   int `json:"harmless"`
	Undetected int `json:"undetected"`
}
type Outcome struct {
	Status             string
	AnalysisID         string
	Result             *Stats
	ExternalAnalyzedAt *time.Time
}
type Client interface {
	Lookup(context.Context, string) (Outcome, error)
	Analysis(context.Context, string) (Outcome, error)
}
type VirusTotalClient struct {
	key     string
	http    *http.Client
	baseURL string
}

func NewVirusTotalClient(key string, client *http.Client) *VirusTotalClient {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	// Never follow redirects with the API key.
	copyClient := *client
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &VirusTotalClient{key: key, http: &copyClient, baseURL: "https://www.virustotal.com/api/v3"}
}

type vtResponse struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Status            string `json:"status"`
			Date              int64  `json:"date"`
			LastAnalysisDate  int64  `json:"last_analysis_date"`
			Stats             *Stats `json:"stats"`
			LastAnalysisStats *Stats `json:"last_analysis_stats"`
		} `json:"attributes"`
	} `json:"data"`
}

func (v *VirusTotalClient) request(ctx context.Context, method, path string, body io.Reader) (vtResponse, int, error) {
	var out vtResponse
	req, err := http.NewRequestWithContext(ctx, method, v.baseURL+path, body)
	if err != nil {
		return out, 0, errors.New("external request failed")
	}
	req.Header.Set("x-apikey", v.key)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := v.http.Do(req)
	if err != nil {
		return out, 0, errors.New("external request failed")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return out, res.StatusCode, nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return out, res.StatusCode, errors.New("invalid external response")
	}
	return out, res.StatusCode, nil
}
func timePointer(n int64) *time.Time {
	if n <= 0 {
		return nil
	}
	t := time.Unix(n, 0).UTC()
	return &t
}
func (v *VirusTotalClient) Lookup(ctx context.Context, raw string) (Outcome, error) {
	id := base64.RawURLEncoding.EncodeToString([]byte(raw))
	data, status, err := v.request(ctx, "GET", "/urls/"+id, nil)
	if err != nil {
		return Outcome{}, err
	}
	if status == http.StatusNotFound {
		data, status, err = v.request(ctx, "POST", "/urls", strings.NewReader(url.Values{"url": {raw}}.Encode()))
		if err != nil || status < 200 || status >= 300 || data.Data.ID == "" {
			return Outcome{}, errors.New("external submission failed")
		}
		return Outcome{Status: "pending", AnalysisID: data.Data.ID}, nil
	}
	if status < 200 || status >= 300 || data.Data.Attributes.LastAnalysisStats == nil {
		return Outcome{}, errors.New("external lookup failed")
	}
	return Outcome{Status: "completed", Result: data.Data.Attributes.LastAnalysisStats, ExternalAnalyzedAt: timePointer(data.Data.Attributes.LastAnalysisDate)}, nil
}
func (v *VirusTotalClient) Analysis(ctx context.Context, id string) (Outcome, error) {
	data, status, err := v.request(ctx, "GET", "/analyses/"+url.PathEscape(id), nil)
	if err != nil || status < 200 || status >= 300 {
		return Outcome{}, errors.New("external analysis failed")
	}
	switch data.Data.Attributes.Status {
	case "queued", "in-progress":
		return Outcome{Status: "pending", AnalysisID: id}, nil
	case "completed":
		if data.Data.Attributes.Stats == nil {
			return Outcome{}, errors.New("invalid external response")
		}
		return Outcome{Status: "completed", Result: data.Data.Attributes.Stats, ExternalAnalyzedAt: timePointer(data.Data.Attributes.Date)}, nil
	default:
		return Outcome{}, errors.New("invalid external analysis status")
	}
}
