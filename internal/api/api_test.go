package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(t *testing.T, ts *httptest.Server, src string) CheckResponse {
	t.Helper()
	body, _ := json.Marshal(CheckRequest{Source: src})
	resp, err := http.Post(ts.URL+"/api/check", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out CheckResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCheckReportsDiagnostics(t *testing.T) {
	ts := httptest.NewServer(New("", log.New(io.Discard, "", 0)).Handler())
	defer ts.Close()
	out := post(t, ts, "schema A json {\n  field x int\n}")
	if len(out.Diagnostics) != 1 || out.Diagnostics[0].Code != "E0104" || out.Diagnostics[0].Line != 2 || out.Diagnostics[0].Col != 11 {
		t.Fatalf("got %+v", out)
	}
	out = post(t, ts, "schema A json { field x: int }\nmap m(a: A) -> A { emit a }")
	if out.Blocked == nil || out.Blocked.Task != "CD-201" {
		t.Fatalf("got %+v", out)
	}
}

func TestRunsNotImplemented(t *testing.T) {
	ts := httptest.NewServer(New("", log.New(io.Discard, "", 0)).Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/runs")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotImplemented {
		t.Fatalf("status %d", resp.StatusCode)
	}
}
