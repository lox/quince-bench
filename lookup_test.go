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

func TestCheckTool(t *testing.T) {
	var journal bytes.Buffer
	server := lookupFixture(t, &journal)
	check := func(decisions string) string {
		t.Helper()
		w := httptest.NewRecorder()
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"check","arguments":{"decisions":` + decisions + `}}}`
		r := httptest.NewRequest("POST", "http://127.0.0.1:4100/mcp", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		server.ServeHTTP(w, r)
		return w.Body.String()
	}
	const source = `"source":{"attribution":"introduced","comparison":"Cleanup now cancels the write.","base":[{"path":"store.ts","quote":"persist(id, edits)"}],"head":[{"path":"store.ts","quote":"clearTimeout(timer)"}]}}`
	var drafts []string
	for _, x := range []struct{ claim, issue, quote string }{
		{"c1", "r1", "Switcher.ts"}, {"c2", "r1", "Switcher.ts"}, {"c3", "c3", "store.ts"},
	} {
		drafts = append(drafts, fmt.Sprintf(`{"claim":%q,"issue":%q,"grade":2,"quote":%q,"evidence":"clearTimeout(timer)","reason":"fixture",`, x.claim, x.issue, x.quote)+source)
	}
	// Aliases follow text hashes, so find which claim is about store.ts.
	valid := `[` + strings.Join(drafts, ",") + `]`
	for _, order := range [][3]string{{"c1", "c2", "c3"}, {"c1", "c3", "c2"}, {"c3", "c2", "c1"}} {
		candidate := strings.NewReplacer(`"c1"`, `"`+order[0]+`"`, `"c2"`, `"`+order[1]+`"`, `"c3"`, `"`+order[2]+`"`).Replace(valid)
		if strings.Contains(check(candidate), "Valid.") {
			valid = candidate
			break
		}
	}
	if !strings.Contains(check(valid), "Valid.") {
		t.Fatalf("rejected a valid draft: %s", check(valid))
	}
	for _, tc := range []struct{ old, new, want string }{
		{`"quote":"store.ts"`, `"quote":"store ... quota"`, "quote is not an exact substring"},
		{`"evidence":"clearTimeout(timer)"`, `"evidence":"clearTimeout( timer )"`, "evidence is not an exact substring"},
		{`"quote":"clearTimeout(timer)"`, `"quote":"persist(id, edits)\n"`, "quote not found in"},
		{`"path":"store.ts"`, `"path":"src/store.ts"`, "no file"},
		{`[{`, `[{"claim":"_check","issue":"_check","grade":0,"quote":"x","evidence":"x","reason":"x",` + source + `,{`, "got 4 decisions for 3 claims"},
		{`"issue":"r1"`, `"issue":"r2"`, "invalid issue"},
		{`"attribution":"introduced"`, `"attribution":"uncertain"`, "only introduced claims"},
	} {
		got := check(strings.Replace(valid, tc.old, tc.new, 1))
		if !strings.Contains(got, tc.want) || strings.Contains(got, "Valid.") {
			t.Errorf("%s: got %s", tc.new, got)
		}
	}
	// Report every bad citation together, without private IDs.
	all := check(strings.ReplaceAll(valid, `"attribution":"introduced"`, `"attribution":"uncertain"`))
	if strings.Count(all, "only introduced claims") != 2 || strings.Contains(all, "private") || strings.Contains(all, "cancelled-write") {
		t.Error(all)
	}
	if strings.Contains(journal.String(), `"queries"`) || !strings.Contains(journal.String(), `"check":{"decisions"`) {
		t.Error("expected drafts in the journal, separate from lookup rounds")
	}
}
