package submit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
