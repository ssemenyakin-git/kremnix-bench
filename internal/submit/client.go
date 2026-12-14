package submit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ssemenyakin-git/kremnix-bench/internal/grade"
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
			Code:          "ok",
			UUID:          sr.UUID,
			Status:        sr.Status,
			KxST:          sr.KxST,
			KxMT:          sr.KxMT,
			CPUSlug:       sr.CPUSlug,
			Kx:            sr.Kx.Value,
			KxSet:         sr.Kx.Set && sr.Kx.Value > 0,
			Percentile:    sr.Percentile.Value,
			HasPercentile: sr.Percentile.Set,
			RAMGrade:      grade.Normalize(sr.RAMGrade),
			DiskGrade:     grade.Normalize(sr.DiskGrade),
			ResultURL:     strings.TrimSpace(sr.ResultURL),
		}
		if sr.Similar != nil {
			out.SimilarName = sr.Similar.Name
			out.SimilarSlug = sr.Similar.Slug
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
	Kx         float64     `json:"kx"`
	CPU        *BenchCPU   `json:"cpu"`
	Percentile FlexFloat   `json:"percentile"`
	Similar    *SimilarCPU `json:"similar_cpu"`
	RAMGrade   string      `json:"ram_grade"`
	DiskGrade  string      `json:"disk_grade"`
	ResultURL  string      `json:"result_url"`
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
	rec.RAMGrade = grade.Normalize(rec.RAMGrade)
	rec.DiskGrade = grade.Normalize(rec.DiskGrade)
	rec.ResultURL = strings.TrimSpace(rec.ResultURL)
	return &rec, nil
}

type serverResponse struct {
	Code         string      `json:"code"`
	Error        string      `json:"error"`
	UUID         string      `json:"uuid"`
	Status       string      `json:"status"`
	KxST         float64     `json:"kx_st"`
	KxMT         float64     `json:"kx_mt"`
	CPUSlug      string      `json:"cpu_slug"`
	RejectReason *string     `json:"reject_reason"`
	Kx           FlexFloat   `json:"kx"`
	Percentile   FlexFloat   `json:"percentile"`
	Similar      *SimilarCPU `json:"similar_cpu"`
	RAMGrade     string      `json:"ram_grade"`
	DiskGrade    string      `json:"disk_grade"`
	ResultURL    string      `json:"result_url"`
}

// FlexFloat accepts a JSON number or a numeric string. Set is false when
// the field is missing or null.
type FlexFloat struct {
	Value float64
	Set   bool
}

func (f *FlexFloat) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return nil
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return nil
		}
		f.Value = n
		f.Set = true
		return nil
	}
	var n float64
	if err := json.Unmarshal(b, &n); err != nil {
		return nil
	}
	f.Value = n
	f.Set = true
	return nil
}

// SimilarCPU is either a display name or a catalogue object.
type SimilarCPU struct {
	Name string
	Slug string
}

func (s *SimilarCPU) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var name string
		if err := json.Unmarshal(b, &name); err != nil {
			return nil
		}
		s.Name = strings.TrimSpace(name)
		return nil
	}
	var obj struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return nil
	}
	s.Name = strings.TrimSpace(obj.Name)
	s.Slug = strings.TrimSpace(obj.Slug)
	if s.Name == "" {
		s.Name = s.Slug
	}
	return nil
}

// AllowedKremnixURL reports whether the window may open or copy the URL.
func AllowedKremnixURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return false
	}
	if u.Scheme != "https" || !strings.EqualFold(u.Host, "kremnix.com") {
		return false
	}
	return u.Host != ""
}

// ResultLink prefers a server result_url on kremnix.com, then the
// classic test page for the uuid.
func ResultLink(resultURL, uuid string) string {
	if AllowedKremnixURL(resultURL) {
		return resultURL
	}
	if link, ok := ShareURL(uuid); ok {
		return link
	}
	return ""
}

// UserAgent is exported for tests that want the header shape.
func UserAgent(version string) string {
	if version == "" {
		return "kremnix-bench"
	}
	return fmt.Sprintf("kremnix-bench/%s", version)
}
