package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// One process serves one pinned case. Reconnecting or reinitializing the MCP
// client must not reset the budget or reorder the replay journal.
type lookupServer struct {
	source  snapshot
	mu      sync.Mutex
	round   int
	journal *json.Encoder
}

func newLookupServer(in io.Reader, journal io.Writer) (*lookupServer, error) {
	var c judgeCase
	if err := decode(in, &c); err != nil {
		return nil, fmt.Errorf("read case: %w", err)
	}
	s, _, err := c.snapshot()
	if err != nil {
		return nil, err
	}
	return &lookupServer{source: s, journal: json.NewEncoder(journal)}, nil
}

func serveLookup(in io.Reader, journal io.Writer, port string) error {
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return errors.New("expected a numeric lookup port")
	}
	h, err := newLookupServer(in, journal)
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp4", "127.0.0.1:"+port)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Serving lookup at http://%s/mcp\n", l.Addr())
	server := http.Server{Handler: h, ReadTimeout: 10 * time.Second, WriteTimeout: time.Minute}
	return server.Serve(l)
}

const lookupTools = `{"tools":[{
  "name":"lookup",
  "description":"Inspect the pinned base or head. Give a path to read a file, search for literal text, or omit both to list paths. Results follow request order. Repeat with offset set to next_offset to continue a page. Each call uses one of 12 rounds.",
  "annotations":{"readOnlyHint":true},
  "inputSchema":{"type":"object","required":["lookups"],"additionalProperties":false,"properties":{
    "lookups":{"type":"array","minItems":1,"maxItems":8,"items":{
      "type":"object","required":["revision"],"additionalProperties":false,"properties":{
        "revision":{"type":"string","enum":["base","head"]},
        "path":{"type":"string"},"search":{"type":"string"},"offset":{"type":"integer","minimum":0}
      }
    }}
  }}
}]}`

// The agent gateway forwards only JSON POSTs, with no SSE or session state.
func (s *lookupServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.Host)
	if host != "127.0.0.1" || r.Header.Get("Origin") != "" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if r.URL.Path != "/mcp" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}
	var req struct {
		JSONRPC string
		ID      json.RawMessage
		Method  string
		Params  json.RawMessage
	}
	if err := decode(http.MaxBytesReader(w, r.Body, 1<<20), &req); err != nil || req.JSONRPC != "2.0" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.Method == "notifications/initialized" && req.ID == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if len(req.ID) == 0 || !strings.ContainsRune(`"-0123456789`, rune(req.ID[0])) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	reply := map[string]any{"jsonrpc": "2.0", "id": req.ID}
	switch req.Method {
	case "initialize":
		reply["result"] = json.RawMessage(`{"protocolVersion":"2025-06-18","capabilities":{"tools":{}},"serverInfo":{"name":"quince-bench","version":"1"}}`)
	case "ping":
		reply["result"] = struct{}{}
	case "tools/list":
		reply["result"] = json.RawMessage(lookupTools)
	case "tools/call":
		text, err := s.call(req.Params)
		switch {
		case errors.Is(err, errJournal):
			reply["error"] = map[string]any{"code": -32603, "message": err.Error()}
		case err != nil:
			reply["error"] = map[string]any{"code": -32602, "message": err.Error()}
		default:
			reply["result"] = map[string]any{"content": []map[string]string{{"type": "text", "text": text}}}
		}
	default:
		reply["error"] = map[string]any{"code": -32601, "message": "method not found"}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reply)
}

var errJournal = errors.New("could not record lookup round")

func (s *lookupServer) call(params json.RawMessage) (string, error) {
	var call struct {
		Name      string
		Arguments struct{ Lookups json.RawMessage }
		Meta      json.RawMessage `json:"_meta"`
	}
	// Preserve the original queries for replay, including explicit zero offsets.
	var queries []lookup
	if decode(bytes.NewReader(params), &call) != nil || call.Name != "lookup" ||
		decode(bytes.NewReader(call.Arguments.Lookups), &queries) != nil {
		return "", errors.New("expected lookup with a lookups array")
	}
	for _, q := range queries {
		if q.Path != "" && !validSourcePath(q.Path) {
			return "", errors.New("expected a repository-relative file path")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.source.lookupRound(queries, s.round)
	if err != nil {
		return "", err
	}
	if err := s.journal.Encode(map[string]json.RawMessage{"queries": call.Arguments.Lookups, "reply": data}); err != nil {
		return "", errJournal
	}
	s.round++
	return string(data), nil
}
