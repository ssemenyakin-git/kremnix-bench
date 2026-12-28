// Package submit builds the Kremnix Bench JSON body and POSTs it.
package submit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/ssemenyakin-git/kremnix-bench/internal/sysinfo"
)

const (
	// DefaultAPI is the production endpoint.
	DefaultAPI = "https://kremnix.com/api/bench"
	// SourceApp is the source value for this program.
	SourceApp = "app"
	// TestVersion is the workload contract version.
	TestVersion = 1
	// MaxBody is the server limit.
	MaxBody = 32 * 1024
)

// Payload is the POST body. Field order matches the published example.
type Payload struct {
	Source       string               `json:"source"`
	TestVersion  int                  `json:"test_version"`
	AppVersion   string               `json:"app_version"`
	OS           string               `json:"os"`
	Arch         string               `json:"arch"`
	RAMGB        int                  `json:"ram_gb"`
	Threads      int                  `json:"threads"`
	PCores       *int                 `json:"p_cores,omitempty"`
	ECores       *int                 `json:"e_cores,omitempty"`
	MaxMHz       *int                 `json:"max_mhz,omitempty"`
	Browser      string               `json:"browser"`
	GPURenderer  string               `json:"gpu_renderer"`
	GPUList      []string             `json:"gpu_list,omitempty"`
	OnBattery    bool                 `json:"on_battery"`
	IsVM         bool                 `json:"is_vm"`
	OSName       string               `json:"os_name,omitempty"`
	OSVersion    string               `json:"os_version,omitempty"`
	RAMModules   *[]sysinfo.RAMModule `json:"ram_modules,omitempty"`
	RAMType      string               `json:"ram_type,omitempty"`
	RAMMHz       *int                 `json:"ram_mhz,omitempty"`
	GPUSharedGB  *float64             `json:"gpu_shared_gb,omitempty"`
	DiskModel    string               `json:"disk_model,omitempty"`
	DiskType     string               `json:"disk_type,omitempty"`
	CPUSlug      string               `json:"cpu_slug"`
	CPUBrand     string               `json:"cpu_brand"`
	CPUConfirmed bool                 `json:"cpu_confirmed"`
	AIModel      string               `json:"ai_model"`
	Raw          Raw                  `json:"raw"`
}

// Raw holds measured scores. Optional tests stay omitted until they exist.
type Raw struct {
	ST           int64    `json:"st"`
	MT           int64    `json:"mt"`
	Mem          int64    `json:"mem"`
	DiskSeqRead  *int64   `json:"disk_seq_read,omitempty"`
	DiskSeqWrite *int64   `json:"disk_seq_write,omitempty"`
	DiskRand4k   *int64   `json:"disk_rand4k,omitempty"`
	GPU          *float64 `json:"gpu,omitempty"`
	AIPP         *float64 `json:"ai_pp,omitempty"`
	AITG         *float64 `json:"ai_tg,omitempty"`
}

// Input is the machine and the scores, without protocol constants.
type Input struct {
	AppVersion   string
	OS           string
	Arch         string
	RAMGB        int
	Threads      int
	PCores       int
	ECores       int
	MaxMHz       int
	GPURenderer  string
	GPUList      []string
	OnBattery    bool
	IsVM         bool
	OSName       string
	OSVersion    string
	RAMModules   []sysinfo.RAMModule
	RAMType      string
	RAMMHz       int
	GPUSharedGB  float64
	DiskModel    string
	DiskType     string
	CPUBrand     string
	ST           int64
	MT           int64
	Mem          int64
	DiskSeqRead  *int64
	DiskSeqWrite *int64
	DiskRand4k   *int64
	GPU          *float64
	AIPP         *float64
	AITG         *float64
	AIModel      string
}

// New builds a v1 app payload. cpu_confirmed is true only when a CPU
// brand remains after catalogue normalisation. p_cores, e_cores and
// max_mhz are omitted when unknown.
func New(in Input) Payload {
	brand := sysinfo.NormalizeCPUBrand(in.CPUBrand)
	return Payload{
		Source:       SourceApp,
		TestVersion:  TestVersion,
		AppVersion:   in.AppVersion,
		OS:           in.OS,
		Arch:         in.Arch,
		RAMGB:        in.RAMGB,
		Threads:      in.Threads,
		PCores:       positivePtr(in.PCores),
		ECores:       positivePtr(in.ECores),
		MaxMHz:       positivePtr(in.MaxMHz),
		Browser:      "",
		GPURenderer:  in.GPURenderer,
		GPUList:      cleanGPUList(in.GPUList),
		OnBattery:    in.OnBattery,
		IsVM:         in.IsVM,
		OSName:       clip(in.OSName, 80),
		OSVersion:    clip(in.OSVersion, 80),
		RAMModules:   modulePtr(in.RAMModules),
		RAMType:      clip(in.RAMType, 24),
		RAMMHz:       mhzPtr(in.RAMMHz),
		GPUSharedGB:  sharedPtr(in.GPUSharedGB),
		DiskModel:    clip(in.DiskModel, 120),
		DiskType:     diskType(in.DiskType),
		CPUSlug:      "",
		CPUBrand:     brand,
		CPUConfirmed: brand != "",
		AIModel:      in.AIModel,
		Raw: Raw{
			ST:           in.ST,
			MT:           in.MT,
			Mem:          in.Mem,
			DiskSeqRead:  in.DiskSeqRead,
			DiskSeqWrite: in.DiskSeqWrite,
			DiskRand4k:   in.DiskRand4k,
			GPU:          in.GPU,
			AIPP:         in.AIPP,
			AITG:         in.AITG,
		},
	}
}

// LocalError is a problem found before any network call. Code matches
// the server's error codes where the same rule can be checked locally.
type LocalError struct {
	Code string
}

func (e *LocalError) Error() string {
	if e == nil {
		return ""
	}
	return e.Code
}

// Validate checks the fields this client can know about and the 32 KB cap.
func Validate(p Payload) error {
	if p.TestVersion != TestVersion {
		return &LocalError{Code: "version"}
	}
	if p.Source != SourceApp && p.Source != "browser" {
		return &LocalError{Code: "source"}
	}
	if p.Threads < 1 || p.Threads > 512 {
		return &LocalError{Code: "threads"}
	}
	if p.Raw.ST <= 0 {
		return &LocalError{Code: "st"}
	}
	if p.Raw.MT <= 0 {
		return &LocalError{Code: "mt"}
	}
	if p.Raw.Mem <= 0 {
		return &LocalError{Code: "mem"}
	}
	if err := positiveFloat("gpu", p.Raw.GPU); err != nil {
		return err
	}
	if err := positiveInt("disk_seq_read", p.Raw.DiskSeqRead); err != nil {
		return err
	}
	if err := positiveInt("disk_seq_write", p.Raw.DiskSeqWrite); err != nil {
		return err
	}
	if err := positiveInt("disk_rand4k", p.Raw.DiskRand4k); err != nil {
		return err
	}
	if err := positiveFloat("ai_pp", p.Raw.AIPP); err != nil {
		return err
	}
	if err := positiveFloat("ai_tg", p.Raw.AITG); err != nil {
		return err
	}
	body, err := Marshal(p)
	if err != nil {
		return err
	}
	if len(body) > MaxBody {
		return &LocalError{Code: "size"}
	}
	return nil
}

func cleanGPUList(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, len(names))
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func clip(s string, max int) string {
	return strings.TrimSpace(sysinfo.Clip(s, max))
}

func modulePtr(mods []sysinfo.RAMModule) *[]sysinfo.RAMModule {
	cleaned := sysinfo.ClipModules(mods)
	return &cleaned
}

func mhzPtr(v int) *int {
	if v < 200 || v > 12000 {
		return nil
	}
	n := v
	return &n
}

func sharedPtr(v float64) *float64 {
	if v <= 0 || v > 256 || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	n := math.Round(v*100) / 100
	return &n
}

func diskType(s string) string {
	switch strings.TrimSpace(s) {
	case "nvme", "sata_ssd", "hdd":
		return s
	default:
		return ""
	}
}

func positivePtr(v int) *int {
	if v <= 0 || v > 20000 {
		return nil
	}
	n := v
	return &n
}

func positiveInt(code string, v *int64) error {
	if v == nil {
		return nil
	}
	if *v <= 0 {
		return &LocalError{Code: code}
	}
	return nil
}

func positiveFloat(code string, v *float64) error {
	if v == nil {
		return nil
	}
	if *v <= 0 || math.IsNaN(*v) || math.IsInf(*v, 0) {
		return &LocalError{Code: code}
	}
	return nil
}

// Marshal encodes the payload as compact JSON without a trailing newline
// and without HTML escaping.
func Marshal(p Payload) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// MarshalIndent is the same document as Marshal, pretty-printed.
func MarshalIndent(p Payload) ([]byte, error) {
	b, err := Marshal(p)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// CPUCatalogURL returns the catalogue page for a CPU slug.
func CPUCatalogURL(slug string) (string, bool) {
	if slug == "" || len(slug) > 64 {
		return "", false
	}
	for _, r := range slug {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '-':
		default:
			return "", false
		}
	}
	return "https://kremnix.com/cpu/" + slug, true
}

// ShareURL returns the public result link for a uuid made of hex and dashes.
func ShareURL(uuid string) (string, bool) {
	if uuid == "" || len(uuid) > 64 {
		return "", false
	}
	for _, r := range uuid {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		case r == '-':
		default:
			return "", false
		}
	}
	return "https://kremnix.com/test#r=" + uuid, true
}

// APIError is a non-success HTTP response from the bench endpoint.
type APIError struct {
	Status int
	Code   string
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code != "" {
		return e.Code
	}
	return fmt.Sprintf("http %d", e.Status)
}

// ServerResult is a 200 response. Status is accepted or rejected.
type ServerResult struct {
	Code          string
	UUID          string
	Status        string
	KxST          float64
	KxMT          float64
	CPUSlug       string
	RejectReason  string
	Kx            float64
	KxSet         bool
	Percentile    float64
	HasPercentile bool
	SimilarName   string
	SimilarSlug   string
	RAMGrade      string
	DiskGrade     string
	ResultURL     string
}

// AsLocal reports a local validation error.
func AsLocal(err error) (*LocalError, bool) {
	var le *LocalError
	if errors.As(err, &le) {
		return le, true
	}
	return nil, false
}
