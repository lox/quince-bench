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
	packet  packet
	mu      sync.Mutex
	round   int
	journal *json.Encoder
}

func newLookupServer(in io.Reader, journal io.Writer) (*lookupServer, error) {
	var c judgeCase
	if err := decode(in, &c); err != nil {
		return nil, fmt.Errorf("read case: %w", err)
	}
	p, _, err := c.blind()
	if err != nil {
		return nil, err
	}
	s, diff, err := c.snapshot()
	if err != nil {
		return nil, err
	}
	p.Diff = diff
	return &lookupServer{source: s, packet: p, journal: json.NewEncoder(journal)}, nil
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
},{
  "name":"check",
  "description":"Check a complete draft answer before returning it. Reports missing or extra claims, inconsistent matches, and quotes or citations that are not word for word in their source. It does not assess whether a verdict is right and does not use a lookup round.",
  "annotations":{"readOnlyHint":true},
  "inputSchema":{"type":"object","required":["decisions"],"additionalProperties":false,"properties":{
    "decisions":{"type":"array","minItems":1,"items":{
      "type":"object","required":["claim","issue","grade","quote","evidence","reason","source"],"additionalProperties":false,"properties":{
        "claim":{"type":"string"},"issue":{"type":"string"},"grade":{"type":"integer","minimum":0,"maximum":3},
        "quote":{"type":"string"},"evidence":{"type":"string"},"reason":{"type":"string"},
        "source":{"type":"object","required":["attribution","comparison","base","head"],"additionalProperties":false,"properties":{
          "attribution":{"type":"string","enum":["introduced","pre-existing","uncertain"]},"comparison":{"type":"string"},
          "base":{"type":"array","minItems":1,"items":{"type":"object","required":["path","quote"],"additionalProperties":false,"properties":{"path":{"type":"string"},"quote":{"type":"string"}}}},
          "head":{"type":"array","minItems":1,"items":{"type":"object","required":["path","quote"],"additionalProperties":false,"properties":{"path":{"type":"string"},"quote":{"type":"string"}}}}
        }}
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

var errJournal = errors.New("could not record tool call")

func (s *lookupServer) call(params json.RawMessage) (string, error) {
	var call struct {
		Name      string
		Arguments json.RawMessage
		Meta      json.RawMessage `json:"_meta"`
	}
	if decode(bytes.NewReader(params), &call) != nil {
		return "", errors.New("expected a tool name and arguments")
	}
	switch call.Name {
	case "lookup":
		return s.lookup(call.Arguments)
	case "check":
		return s.check(call.Arguments)
	}
	return "", errors.New("unknown tool")
}

func (s *lookupServer) lookup(params json.RawMessage) (string, error) {
	// Preserve the original queries for replay, including explicit zero offsets.
	var args struct{ Lookups json.RawMessage }
	var queries []lookup
	if decode(bytes.NewReader(params), &args) != nil || decode(bytes.NewReader(args.Lookups), &queries) != nil {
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
	if err := s.journal.Encode(map[string]json.RawMessage{"queries": args.Lookups, "reply": data}); err != nil {
		return "", errJournal
	}
	s.round++
	return string(data), nil
}

// check applies the judge's own rules. Drafts are recorded so an operator can
// see whether a verdict changed while its citations were being fixed.
func (s *lookupServer) check(params json.RawMessage) (string, error) {
	var args struct {
		Decisions []struct {
			decision
			Source *sources
		}
	}
	if err := decode(bytes.NewReader(params), &args); err != nil {
		return "", fmt.Errorf("expected check with a decisions array: %w", err)
	}
	decisions, srcs := make([]decision, len(args.Decisions)), map[string]*sources{}
	for n, d := range args.Decisions {
		decisions[n], srcs[d.Claim] = d.decision, d.Source
	}
	text := "Valid. Return these decisions unchanged."
	if _, err := s.packet.verify(s.source, decisions, srcs); err != nil {
		text = err.Error()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.journal.Encode(map[string]any{"check": params, "reply": text}); err != nil {
		return "", errJournal
	}
	return text, nil
}
