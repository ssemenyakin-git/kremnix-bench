package submit

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostAccepted(t *testing.T) {
	var method, ct, ua string
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		ct = r.Header.Get("Content-Type")
		ua = r.Header.Get("User-Agent")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"code":"ok","uuid":"abc-1","status":"accepted","kx_st":4.46,"kx_mt":16.47,"cpu_slug":"ryzen-7-8745hs","reject_reason":null}`)
	}))
	defer srv.Close()

	res, err := Post(context.Background(), srv.URL, sample(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPost || ct != "application/json" || ua != "kremnix-bench/0.1.0" {
		t.Fatalf("method=%s ct=%s ua=%s", method, ct, ua)
	}
	if !strings.Contains(body, `"source":"app"`) || !strings.Contains(body, `"cpu_confirmed":true`) {
		t.Fatal(body)
	}
	if res.Status != "accepted" || res.UUID != "abc-1" || res.CPUSlug != "ryzen-7-8745hs" {
		t.Fatalf("%+v", res)
	}
	if res.KxST != 4.46 || res.KxMT != 16.47 || res.RejectReason != "" {
		t.Fatalf("%+v", res)
	}
	link, ok := ShareURL(res.UUID)
	if !ok || link != "https://kremnix.com/test#r=abc-1" {
		t.Fatal(link)
	}
}

func TestPostRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"code":"ok","uuid":"ff-1","status":"rejected","kx_st":1,"kx_mt":2,"cpu_slug":"ryzen-7-8745hs","reject_reason":"outlier"}`)
	}))
	defer srv.Close()
	res, err := Post(context.Background(), srv.URL, sample(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "rejected" || res.RejectReason != "outlier" {
		t.Fatalf("%+v", res)
	}
}

func TestPostErrorCodes(t *testing.T) {
	codes := []struct {
		status int
		code   string
	}{
		{400, "json"},
		{400, "version"},
		{400, "source"},
		{400, "threads"},
		{400, "st"},
		{400, "mt"},
		{400, "mem"},
		{400, "gpu"},
		{400, "disk_seq_read"},
		{400, "disk_seq_write"},
		{400, "disk_rand4k"},
		{400, "ai_pp"},
		{400, "ai_tg"},
		{400, "cpu"},
		{413, "size"},
		{429, "rate"},
	}
	for _, tc := range codes {
		t.Run(tc.code, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				io.WriteString(w, `{"error":"`+tc.code+`","code":"`+tc.code+`"}`)
			}))
			defer srv.Close()
			_, err := Post(context.Background(), srv.URL, sample(), srv.Client())
			var api *APIError
			if !errors.As(err, &api) {
				t.Fatalf("got %v", err)
			}
			if api.Status != tc.status || api.Code != tc.code {
				t.Fatalf("%+v", api)
			}
		})
	}
}

func TestPostBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		io.WriteString(w, "nope")
	}))
	defer srv.Close()
	_, err := Post(context.Background(), srv.URL, sample(), srv.Client())
	var api *APIError
	if !errors.As(err, &api) || api.Code != "json" || api.Status != 500 {
		t.Fatalf("%v", err)
	}
}

func TestGetBench(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/abc-1" {
			t.Fatalf("%s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"kx":9.46,"cpu":{"slug":"ryzen-7-8745hs","name":"AMD Ryzen 7 8745HS","score":9.51}}`)
	}))
	defer srv.Close()

	rec, err := GetBench(context.Background(), srv.URL, "abc-1", srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if rec.Kx != 9.46 || rec.CPU == nil || rec.CPU.Name != "AMD Ryzen 7 8745HS" || rec.CPU.Score != 9.51 {
		t.Fatalf("%+v", rec)
	}
}

func TestPostRichFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"code":"ok","uuid":"abc-1","status":"accepted","kx_st":4.46,"kx_mt":16.47,"kx":9.46,"percentile":72,"similar_cpu":{"name":"AMD Ryzen 7 8745HS","slug":"ryzen-7-8745hs"},"ram_grade":"excellent","disk_grade":"good","result_url":"https://kremnix.com/r/abc-1","cpu_slug":"ryzen-7-8745hs"}`)
	}))
	defer srv.Close()
	res, err := Post(context.Background(), srv.URL, sample(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if !res.KxSet || res.Kx != 9.46 || !res.HasPercentile || res.Percentile != 72 {
		t.Fatalf("%+v", res)
	}
	if res.SimilarName != "AMD Ryzen 7 8745HS" || res.SimilarSlug != "ryzen-7-8745hs" {
		t.Fatalf("%+v", res)
	}
	if res.RAMGrade != "excellent" || res.DiskGrade != "good" || res.ResultURL != "https://kremnix.com/r/abc-1" {
		t.Fatalf("%+v", res)
	}
}

func TestPostSimilarStringAndMissingKx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"code":"ok","uuid":"abc-1","status":"accepted","kx_st":1,"kx_mt":2,"similar_cpu":"Ryzen 5 5600","percentile":"61.5","ram_grade":"nope"}`)
	}))
	defer srv.Close()
	res, err := Post(context.Background(), srv.URL, sample(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if res.KxSet || res.SimilarName != "Ryzen 5 5600" || res.SimilarSlug != "" {
		t.Fatalf("%+v", res)
	}
	if !res.HasPercentile || res.Percentile != 61.5 || res.RAMGrade != "" {
		t.Fatalf("%+v", res)
	}
}

func TestResultLink(t *testing.T) {
	if got := ResultLink("https://kremnix.com/r/abc", "abc"); got != "https://kremnix.com/r/abc" {
		t.Fatal(got)
	}
	if got := ResultLink("http://kremnix.com/r/abc", "abc-1"); got != "https://kremnix.com/test#r=abc-1" {
		t.Fatal(got)
	}
	if got := ResultLink("https://evil.com", "abc-1"); got != "https://kremnix.com/test#r=abc-1" {
		t.Fatal(got)
	}
	if AllowedKremnixURL("https://user:pass@kremnix.com/test") {
		t.Fatal("userinfo")
	}
	if AllowedKremnixURL("https://kremnix.com.evil.com/") {
		t.Fatal("suffix host")
	}
}

func TestGetBenchExtras(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"kx":9.46,"cpu":{"slug":"ryzen-7-8745hs","name":"AMD Ryzen 7 8745HS","score":9.51},"percentile":80,"similar_cpu":"Ryzen 7 8845HS","ram_grade":"good","disk_grade":"weak","result_url":"https://kremnix.com/test#r=abc-1"}`)
	}))
	defer srv.Close()
	rec, err := GetBench(context.Background(), srv.URL, "abc-1", srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if rec.Kx != 9.46 || !rec.Percentile.Set || rec.Percentile.Value != 80 {
		t.Fatalf("%+v", rec)
	}
	if rec.Similar == nil || rec.Similar.Name != "Ryzen 7 8845HS" || rec.RAMGrade != "good" || rec.DiskGrade != "weak" {
		t.Fatalf("%+v", rec)
	}
}

func TestPostDoesNotSendInvalid(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()
	p := sample()
	p.Raw.ST = 0
	_, err := Post(context.Background(), srv.URL, p, srv.Client())
	if err == nil || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}
