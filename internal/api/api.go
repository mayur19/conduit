// Package api serves the compiler to the browser UI (docs/SPEC.md §10):
// live diagnostics for the mapping editor and, once the runtime exists,
// the run monitor.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"conduit/internal/diag"
	"conduit/internal/frontend"
	"conduit/internal/notimpl"
)

const maxSourceBytes = 4 << 20

// Server handles API requests.
type Server struct {
	web    string
	logger *log.Logger
}

// New returns a server; webDir holds the UI files ("" disables them).
func New(webDir string, logger *log.Logger) *Server {
	return &Server{web: webDir, logger: logger}
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/check", s.handleCheck)
	mux.HandleFunc("/api/codes", s.handleCodes)
	mux.HandleFunc("/api/runs", func(w http.ResponseWriter, r *http.Request) {
		err := notimpl.New("CD-1402", "run monitor API")
		writeJSON(w, http.StatusNotImplemented, errorBody{Error: errorDetail{Code: "NOT_IMPLEMENTED", Message: err.Error(), Task: "CD-1402"}})
	})
	if s.web != "" {
		mux.Handle("/", http.FileServer(http.Dir(s.web)))
	}
	return mux
}

// CheckRequest is the body of POST /api/check.
type CheckRequest struct {
	Source string `json:"source"`
}

// Diagnostic is one reported error.
type Diagnostic struct {
	Code    string `json:"code"`
	Phase   string `json:"phase"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Message string `json:"message"`
}

// CheckResponse is the answer to POST /api/check. Blocked is set when a
// compiler phase that the program needs is not built yet; diagnostics up
// to that phase are still reported.
type CheckResponse struct {
	OK          bool         `json:"ok"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	Blocked     *Blocked     `json:"blocked,omitempty"`
	ElapsedMs   float64      `json:"elapsedMs"`
}

// Blocked names the unfinished task that stopped checking.
type Blocked struct {
	Task    string `json:"task"`
	Message string `json:"message"`
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorBody{Error: errorDetail{Code: "METHOD", Message: "use POST"}})
		return
	}
	var req CheckRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSourceBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: errorDetail{Code: "BAD_REQUEST", Message: "invalid request body: " + err.Error()}})
		return
	}
	start := time.Now()
	res, err := frontend.Check([]byte(req.Source))
	out := CheckResponse{Diagnostics: []Diagnostic{}}
	switch {
	case notimpl.Is(err):
		out.Blocked = &Blocked{Task: notimpl.Task(err), Message: err.Error()}
	case err != nil:
		s.logger.Printf("check failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: errorDetail{Code: "INTERNAL", Message: "checker failed"}})
		return
	case res.Diag != nil:
		out.Diagnostics = append(out.Diagnostics, toAPI(res.Diag))
	default:
		out.OK = true
	}
	out.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000
	writeJSON(w, http.StatusOK, out)
}

func toAPI(d *diag.Diagnostic) Diagnostic {
	return Diagnostic{Code: string(d.Code), Phase: diag.PhaseOf(d.Code).String(), Line: d.Pos.Line, Col: d.Pos.Col, Message: d.Msg}
}

func (s *Server) handleCodes(w http.ResponseWriter, r *http.Request) {
	type code struct {
		Code  string `json:"code"`
		Phase string `json:"phase"`
		Title string `json:"title"`
	}
	out := make([]code, 0, len(diag.Codes))
	for c, info := range diag.Codes {
		out = append(out, code{string(c), info.Phase.String(), info.Title})
	}
	writeJSON(w, http.StatusOK, out)
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Task    string `json:"task,omitempty"`
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil && !errors.Is(err, http.ErrHandlerTimeout) {
		return
	}
}
