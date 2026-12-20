package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestJudgeToScorer(t *testing.T) {
	t.Setenv("QUINCE_BENCH_API_KEY", "")
	input, err := os.ReadFile("testdata/case.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != "fixture" || len(req.Messages) != 2 || req.Messages[0].Role != "system" || req.Messages[1].Role != "user" {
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
		var decisions []map[string]any
		for id, text := range packet.Claims {
			ref, grade := "r1", 1
			if strings.Contains(text, "500 ms") {
				grade = 3
			}
			if strings.Contains(text, "quota") {
				ref, grade = id, 1
			}
			decisions = append(decisions, map[string]any{"claim": id, "issue": ref, "grade": grade, "quote": text, "evidence": "clearTimeout(timer)", "reason": "fixture verdict"})
		}
		content, _ := json.Marshal(map[string]any{"decisions": decisions})
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": string(content)}}}})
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
}

func TestJudgeRejectsUnsupportedDecisions(t *testing.T) {
	p := packet{Diff: "cancel()", Context: "flush()", References: map[string]string{"r1": "lost edit"}, Claims: map[string]string{"c1": "first", "c2": "second"}}
	const first = `{"claim":"c1","issue":"c1","grade":2,"quote":"first","evidence":"cancel()","reason":"pending"}`
	const second = `{"claim":"c2","issue":"c1","grade":0,"quote":"second","evidence":"flush()","reason":"same cause"}`
	const valid = `{"decisions":[` + first + `,` + second + `]}`
	if _, err := p.check(valid); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{`,` + second, ``}, {`"claim":"c2"`, `"claim":"c1"`}, {`"issue":"c1"`, `"issue":"r2"`},
		{`"issue":"c1"`, `"issue":"c2"`}, {`"grade":2,`, ``}, {`"grade":2`, `"grade":4`},
		{`"first"`, `"second"`}, {`cancel()`, `invented()`}, {`"pending"`, `" "`},
	} {
		bad := strings.Replace(valid, change[0], change[1], 1)
		if _, err := p.check(bad); err == nil {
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
