package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func example(t *testing.T, path string) []byte {
	t.Helper()
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	repo := filepath.Join(t.TempDir(), "snapshot")
	t.Setenv("QUINCE_BENCH_REPO", repo)
	cmd := exec.Command("python3", "testdata/prepare.py", repo)
	cmd.Stdin = input
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("prepare example: %v: %s", err, data)
	}
	return data
}

func TestJudgeToScorer(t *testing.T) {
	t.Setenv("QUINCE_BENCH_API_KEY", "")
	input := example(t, "testdata/case.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != "fixture" || (len(req.Messages) != 2 && len(req.Messages) != 4) || req.Messages[0].Role != "system" || req.Messages[1].Role != "user" {
			t.Error("invalid judge request")
			w.WriteHeader(400)
			return
		}
		data := req.Messages[1].Content
		for _, hidden := range []string{"private", "workspace-switch", "cancelled-write", "severity", "published", "withheld"} {
			if strings.Contains(data, hidden) {
				t.Errorf("leaked %s", hidden)
			}
		}
		var packet struct {
			Claims        map[string]string
			References    map[string]string
			Diff, Context string
		}
		if err := json.Unmarshal([]byte(data), &packet); err != nil || len(packet.Claims) != 3 || len(packet.References) != 1 || packet.Diff == "" || packet.Context == "" {
			t.Error("missing judge inputs")
			w.WriteHeader(400)
			return
		}
		reply := func(content string) {
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": content}}}})
		}
		if len(req.Messages) == 2 {
			reply(`{"lookups":[{"revision":"base","path":"store.ts"},{"revision":"head","search":"cleanup()"},{"revision":"head","path":"Switcher.ts"}]}`)
			return
		}
		var results struct{ Results []struct{ Text string } }
		if req.Messages[2].Role != "assistant" || req.Messages[3].Role != "user" || json.Unmarshal([]byte(req.Messages[3].Content), &results) != nil || len(results.Results) != 3 ||
			strings.Contains(results.Results[0].Text, "clearTimeout") || !strings.Contains(results.Results[0].Text, "persist(id, edits)") ||
			!strings.Contains(results.Results[1].Text, "Switcher.ts:") || !strings.Contains(results.Results[2].Text, "cleanup()") {
			t.Errorf("unexpected source results: %s", req.Messages[3].Content)
		}
		var decisions []map[string]any
		sources := map[string]any{}
		for id, text := range packet.Claims {
			ref, grade, attribution := "r1", 1, "introduced"
			if strings.Contains(text, "500 ms") {
				grade = 3
			}
			if strings.Contains(text, "quota") {
				ref, grade, attribution = id, 1, "uncertain"
			}
			decisions = append(decisions, map[string]any{"claim": id, "issue": ref, "grade": grade, "quote": text, "evidence": "clearTimeout(timer)", "reason": "fixture verdict"})
			sources[id] = map[string]any{"attribution": attribution, "comparison": "Switching now cancels the timer.",
				"base": []any{map[string]string{"path": "store.ts", "quote": "persist(id, edits)"}},
				"head": []any{map[string]string{"path": "store.ts", "quote": "clearTimeout(timer)"}, map[string]string{"path": "Switcher.ts", "quote": "cleanup()"}}}
		}
		content, _ := json.Marshal(map[string]any{"decisions": decisions, "sources": sources})
		reply(string(content))
	}))
	defer server.Close()
	var out bytes.Buffer
	if err := judge(bytes.NewReader(input), &out, "fixture", server.URL); err != nil {
		t.Fatal(err)
	}
	got := score(t, out.String())
	if got.Published.Detected != 0 || got.Candidates.Actionable != 1 || got.Pending != 1 || got.Claims != 2 || len(got.Lost) != 1 || got.Lost[0].Claim != "second-private" || !strings.Contains(out.String(), "fixture verdict") {
		t.Fatalf("unexpected judgments: %s", out.String())
	}
	for _, field := range []string{`"attribution":"introduced"`, `"attribution":"uncertain"`, `"quote":"cleanup()"`} {
		if !strings.Contains(out.String(), field) {
			t.Errorf("missing %s in saved judgments", field)
		}
	}
}

func TestJudgeRequiresSnapshotsBeforeInference(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("sent a case without two pinned revisions")
		w.WriteHeader(400)
	}))
	defer server.Close()
	t.Setenv("QUINCE_BENCH_API_KEY", "")
	input := example(t, "testdata/case.json")
	var c judgeCase
	if err := json.Unmarshal(input, &c); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`{"pr":"p","diff":"change","clean":true,"references":[],"claims":[{"id":"c","stage":"published","text":"lost edit"}]}`,
		strings.Replace(string(input), c.Head, "HEAD", 1),
		strings.Replace(string(input), c.Base, strings.Repeat("0", 40), 1),
		strings.Replace(string(input), "{", `{"diff":"wrong",`, 1),
	} {
		var out bytes.Buffer
		if err := judge(strings.NewReader(bad), &out, "fixture", server.URL); err == nil || out.Len() != 0 {
			t.Fatal("accepted invalid snapshot")
		}
	}
	// Dropping an unchanged caller leaves the diff intact.
	repo := os.Getenv("QUINCE_BENCH_REPO")
	blob, err := exec.Command("git", "-C", repo, "rev-parse", c.Head+":Switcher.ts").Output()
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(string(blob))
	if err := os.Remove(filepath.Join(repo, "objects", id[:2], id[2:])); err != nil {
		t.Fatal(err)
	}
	if err := judge(bytes.NewReader(input), &bytes.Buffer{}, "fixture", server.URL); err == nil || !strings.Contains(err.Error(), "complete local") {
		t.Fatalf("missing unchanged caller: %v", err)
	}
}

func TestJudgeSeparatesAttributionFromGrade(t *testing.T) {
	t.Setenv("QUINCE_BENCH_API_KEY", "")
	input := example(t, "testdata/calibration/export.json")
	const reply = `{"decisions":[
		{"claim":"c1","issue":"c1","grade":3,"quote":"third column","evidence":"two columns","reason":"Unescaped comma"},
		{"claim":"c2","issue":"r1","grade":3,"quote":"loses the shipping date","evidence":"shipOn: date","reason":"Stale field"}],
		"sources":{
		"c1":{"attribution":"pre-existing","comparison":"Both concatenate raw names.",
		 "base":[{"path":"export.js","quote":"row.name + ','"}],"head":[{"path":"export.js","quote":"row.name + ','"}]},
		"c2":{"attribution":"introduced","comparison":"The date moved but the reader still uses note.",
		 "base":[{"path":"order.js","quote":"note: date"}],"head":[{"path":"order.js","quote":"shipOn: date"},{"path":"export.js","quote":"row.note"}]}}}`
	try := func(content string) (string, error) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": content}}}})
		}))
		defer server.Close()
		var out bytes.Buffer
		err := judge(bytes.NewReader(input), &out, "fixture", server.URL)
		return out.String(), err
	}
	out, err := try(reply)
	if err != nil {
		t.Fatal(err)
	}
	got := score(t, out)
	if got.Published != (recall{1, 1, 1}) || got.Claims != 2 || got.PrecisionMin != 1 || got.PrecisionMax != 1 || got.Pending != 0 || !strings.Contains(out, `"kind":"preexisting"`) {
		t.Fatalf("actionable pre-existing claim affected credit: %s", out)
	}
	for _, change := range [][2]string{
		{`"note: date"`, `"shipOn: date"`}, {`"row.note"`, `"invented"`}, {`"base":[{"path":"order.js","quote":"note: date"}]`, `"base":[]`},
		{`"introduced"`, `"uncertain"`}, {`"pre-existing"`, `"unrecognized"`}, {`"issue":"c1"`, `"issue":"r1"`},
		{`"c1":{"attribution"`, `"c3":{"attribution"`}, {`"path":"order.js"`, `"path":"../order.js"`},
	} {
		bad := strings.Replace(reply, change[0], change[1], 1)
		if result, err := try(bad); err == nil || result != "" {
			t.Errorf("accepted %v", change)
		}
	}
	reject(t, strings.Replace(out, `"attribution":"introduced"`, `"attribution":"pre-existing"`, 1))
	reject(t, strings.Replace(out, `"kind":"preexisting"`, `"kind":"novel"`, 1))
	reject(t, strings.Replace(out, `"base":[{"path":"order.js","quote":"note: date"}]`, `"base":[]`, 1))
}

func TestJudgeRejectsUnsupportedDecisions(t *testing.T) {
	p := packet{Diff: "cancel()", Context: "flush()", References: map[string]string{"r1": "lost edit"}, Claims: map[string]string{"c1": "first", "c2": "second"}}
	const first = `{"claim":"c1","issue":"c1","grade":2,"quote":"first","evidence":"cancel()","reason":"pending"}`
	const second = `{"claim":"c2","issue":"c1","grade":0,"quote":"second","evidence":"flush()","reason":"same cause"}`
	const valid = `{"decisions":[` + first + `,` + second + `]}`
	check := func(content string) error {
		var answer response
		if err := decode(strings.NewReader(content), &answer); err != nil {
			t.Fatal(err)
		}
		_, err := p.check(answer.Decisions)
		return err
	}
	if err := check(valid); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{`,` + second, ``}, {`"claim":"c2"`, `"claim":"c1"`}, {`"issue":"c1"`, `"issue":"r2"`},
		{`"issue":"c1"`, `"issue":"c2"`}, {`"grade":2,`, ``}, {`"grade":2`, `"grade":4`},
		{`"first"`, `"second"`}, {`cancel()`, `invented()`}, {`"pending"`, `" "`},
	} {
		bad := strings.Replace(valid, change[0], change[1], 1)
		if err := check(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestSilentReviewKeepsReferencesWithoutCallingJudge(t *testing.T) {
	var out bytes.Buffer
	input := `{"pr":"p","diff":"change","references":[{"id":"a","description":"lost edit","severity":"high"}],"claims":[]}`
	if err := judge(strings.NewReader(input), &out, "fixture", ""); err != nil {
		t.Fatal(err)
	}
	if got := score(t, out.String()); got.Published != (recall{Eligible: 1}) || got.Claims != 0 {
		t.Fatalf("unexpected score: %+v", got)
	}
}
