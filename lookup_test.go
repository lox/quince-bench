package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func lookupFixture(t *testing.T, journal io.Writer) http.Handler {
	t.Helper()
	server, err := newLookupServer(bytes.NewReader(example(t, "testdata/case.json")), journal)
	if err != nil {
		t.Fatal(err)
	}
	return server
}

const lookupCall = `{"jsonrpc":"2.0","id":"q1","method":"tools/call","params":{"name":"lookup","arguments":%s}}`

func TestLookupTool(t *testing.T) {
	var journal bytes.Buffer
	server := lookupFixture(t, &journal)
	post := func(body string) string {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "http://127.0.0.1:4100/mcp", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(w, r)
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("unexpected response: %d %s", w.Code, w.Body)
		}
		return w.Body.String()
	}
	listing := post(`{"jsonrpc":"2.0","id":0,"method":"tools/list"}`)
	if !strings.Contains(listing, `"name":"lookup"`) || !strings.Contains(listing, `"id":0`) || strings.Contains(listing, "private") {
		t.Fatal(listing)
	}
	for _, bad := range []string{
		`{"lookups":[]}`, `{"lookups":[{"revision":"main"}]}`,
		`{"lookups":[{"revision":"base","path":"../store.ts"}]}`,
		`{"lookups":[{"revision":"head","path":"/etc/passwd"}]}`,
		`{"lookups":[{"revision":"head","search":"a\u0000b"}]}`,
		`{"lookups":[{"revision":"head","offset":-1}]}`,
		`{"lookups":[{"revision":"head","path":"store.ts","search":"save"}]}`,
		`{"lookups":[{"revision":"head","repo":"other"}]}`,
		`{"lookups":[{"revision":"head"}],"pr":"other"}`,
		`{"lookups":[` + strings.Repeat(`{"revision":"head"},`, 8) + `{"revision":"base"}]}`,
	} {
		if got := post(fmt.Sprintf(lookupCall, bad)); !strings.Contains(got, `"error"`) || journal.Len() != 0 {
			t.Fatalf("accepted %s: %s", bad, got)
		}
	}
	const args = `{"lookups":[{"revision":"base","path":"store.ts","offset":0},{"revision":"head","search":"clearTimeout"},{"revision":"base"}]}`
	body := post(fmt.Sprintf(lookupCall, args))
	var rpc struct {
		ID     string
		Result struct{ Content []struct{ Text string } }
	}
	if err := json.Unmarshal([]byte(body), &rpc); err != nil || rpc.ID != "q1" || len(rpc.Result.Content) != 1 {
		t.Fatal(body)
	}
	var turn struct {
		Queries json.RawMessage
		Reply   json.RawMessage
	}
	if err := json.Unmarshal(journal.Bytes(), &turn); err != nil || `{"lookups":`+string(turn.Queries)+`}` != args || string(turn.Reply) != rpc.Result.Content[0].Text {
		t.Fatalf("journal mismatch: %v %s", err, journal.String())
	}
	var reply struct {
		Results []page
		Left    int `json:"rounds_left"`
	}
	if err := json.Unmarshal(turn.Reply, &reply); err != nil || reply.Left != 11 || len(reply.Results) != 3 ||
		strings.Contains(reply.Results[0].Text, "clearTimeout") || !strings.Contains(reply.Results[0].Text, "persist(id, edits)") ||
		!strings.Contains(reply.Results[1].Text, "store.ts:") || reply.Results[2].Text != "Switcher.ts\nstore.ts\n" {
		t.Fatal(string(turn.Reply))
	}
}

func TestLookupDoesNotReturnUnrecordedSource(t *testing.T) {
	r, journal := io.Pipe()
	r.Close()
	defer journal.Close()
	server := lookupFixture(t, journal)
	body := fmt.Sprintf(lookupCall, `{"lookups":[{"revision":"head"}]}`)
	for _, tc := range []struct {
		host, origin string
		status       int
	}{
		{"example.test:4100", "", 403},
		{"127.0.0.1:4100", "https://example.test", 403},
		{"127.0.0.1:4100", "", 200}, // JSON-RPC internal error: journal closed
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "http://"+tc.host+"/mcp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", tc.origin)
		server.ServeHTTP(w, req)
		if w.Code != tc.status || strings.Contains(w.Body.String(), "store.ts") || (tc.status == 200 && !strings.Contains(w.Body.String(), `"code":-32603`)) {
			t.Fatalf("%+v: got %d %s", tc, w.Code, w.Body)
		}
	}
}

func TestLookupBudgetSharedAcrossClients(t *testing.T) {
	var journal bytes.Buffer
	server := httptest.NewServer(lookupFixture(t, &journal))
	defer server.Close()
	var successes atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := fmt.Sprintf(lookupCall, `{"lookups":[{"revision":"head"}]}`)
			resp, err := http.Post(server.URL+"/mcp", "application/json", strings.NewReader(body))
			if err != nil {
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil || resp.StatusCode != 200 {
				t.Errorf("unexpected reply: %v %s", err, data)
			} else if bytes.Contains(data, []byte(`"result"`)) {
				successes.Add(1)
			} else if !bytes.Contains(data, []byte("exhausted")) {
				t.Errorf("unexpected reply: %v %s", err, data)
			}
		}()
	}
	wg.Wait()
	lines := strings.Split(strings.TrimSpace(journal.String()), "\n")
	if len(lines) != 12 || successes.Load() != 12 {
		t.Fatalf("recorded %d rounds and returned %d, want 12", len(lines), successes.Load())
	}
	for i, line := range lines {
		if !strings.Contains(line, fmt.Sprintf(`"rounds_left":%d}`, 11-i)) {
			t.Fatalf("round %d: %s", i, line)
		}
	}
}
