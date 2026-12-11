package submit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Post sends payload to apiURL. A nil client uses a 30s timeout.
func Post(ctx context.Context, apiURL string, p Payload, client *http.Client) (*ServerResult, error) {
	if err := Validate(p); err != nil {
		return nil, err
	}
	body, err := Marshal(p)
	if err != nil {
		return nil, err
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", UserAgent(p.AppVersion))

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var sr serverResponse
	if err := json.Unmarshal(respBody, &sr); err != nil {
		return nil, &APIError{Status: resp.StatusCode, Code: "json"}
	}
	code := sr.Code
	if code == "" {
		code = sr.Error
	}
	if resp.StatusCode == http.StatusOK && (sr.Code == "" || sr.Code == "ok") && sr.UUID != "" {
		out := &ServerResult{
			Code:    "ok",
			UUID:    sr.UUID,
			Status:  sr.Status,
			KxST:    sr.KxST,
			KxMT:    sr.KxMT,
			CPUSlug: sr.CPUSlug,
		}
		if sr.RejectReason != nil {
			out.RejectReason = *sr.RejectReason
		}
		return out, nil
	}
	if code == "" {
		code = "json"
	}
	return nil, &APIError{Status: resp.StatusCode, Code: code}
}

// BenchRecord is the public bench detail from GET /api/bench/{uuid}.
type BenchRecord struct {
	Kx  float64   `json:"kx"`
	CPU *BenchCPU `json:"cpu"`
}

// BenchCPU is the catalogue entry embedded in BenchRecord.
type BenchCPU struct {
	Slug  string  `json:"slug"`
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

// GetBench loads bench details for a result uuid.
func GetBench(ctx context.Context, apiURL, uuid string, client *http.Client) (*BenchRecord, error) {
	if apiURL == "" {
		apiURL = DefaultAPI
	}
	if _, ok := ShareURL(uuid); !ok {
		return nil, &APIError{Code: "json"}
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	url := strings.TrimSuffix(apiURL, "/") + "/" + uuid
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		code := "json"
		var er struct {
			Code  string `json:"code"`
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &er) == nil {
			if er.Code != "" {
				code = er.Code
			} else if er.Error != "" {
				code = er.Error
			}
		}
		return nil, &APIError{Status: resp.StatusCode, Code: code}
	}
	var rec BenchRecord
	if err := json.Unmarshal(respBody, &rec); err != nil {
		return nil, &APIError{Status: resp.StatusCode, Code: "json"}
	}
	return &rec, nil
}

type serverResponse struct {
	Code         string  `json:"code"`
	Error        string  `json:"error"`
	UUID         string  `json:"uuid"`
	Status       string  `json:"status"`
	KxST         float64 `json:"kx_st"`
	KxMT         float64 `json:"kx_mt"`
	CPUSlug      string  `json:"cpu_slug"`
	RejectReason *string `json:"reject_reason"`
}

// UserAgent is exported for tests that want the header shape.
func UserAgent(version string) string {
	if version == "" {
		return "kremnix-bench"
	}
	return fmt.Sprintf("kremnix-bench/%s", version)
}
