package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

//go:embed judge.md
var rubric string

type judgeCase struct {
	PR              string
	Captured, Clean bool
	Base, Head      string
	Diff, Context   string
	References      []struct{ ID, Severity, Description string }
	Claims          []struct{ ID, Stage, Severity, Text string }
}

type packet struct {
	Diff       string            `json:"diff"`
	Context    string            `json:"context"`
	References map[string]string `json:"references"`
	Claims     map[string]string `json:"claims"`
}

type decision struct {
	Claim, Issue, Quote, Evidence, Reason string
	Grade                                 *int
}

type response struct {
	Lookups   []lookup
	Decisions []decision
	Sources   map[string]*sources
}

func judge(in io.Reader, out io.Writer, model, endpoint string) error {
	var c judgeCase
	if err := decode(in, &c); err != nil {
		return fmt.Errorf("read case: %w", err)
	}
	if strings.TrimSpace(c.PR) == "" || c.Claims == nil || c.References == nil || c.Clean != (len(c.References) == 0) {
		return errors.New("expected pr, claims and references (empty references only for clean controls)")
	}
	r := review{PR: c.PR, Status: "completed", Clean: c.Clean, Captured: c.Captured, Issues: []issue{}}
	p := packet{Context: c.Context, References: map[string]string{}, Claims: map[string]string{}}
	groups := map[string]int{}
	for n, ref := range c.References {
		if strings.TrimSpace(ref.Description) == "" || strings.HasPrefix(ref.ID, "pending:") {
			return fmt.Errorf("invalid reference %q", ref.ID)
		}
		key := fmt.Sprintf("r%d", n+1)
		p.References[key] = ref.Description
		groups[key] = n
		r.Issues = append(r.Issues, issue{ID: ref.ID, Kind: "reference", Severity: ref.Severity, Claims: []claim{}})
	}
	if err := r.validate(); err != nil {
		return err
	}
	if len(c.Claims) == 0 {
		return json.NewEncoder(out).Encode([]review{r})
	}

	// Mix claims reproducibly without revealing the reviewer's ranking or stage.
	order := make([]int, len(c.Claims))
	hashes := make([][sha256.Size]byte, len(c.Claims))
	seen := map[string]bool{}
	for n, x := range c.Claims {
		validStage := x.Stage == "published" || x.Stage == "withheld" && c.Captured
		if strings.TrimSpace(x.ID) == "" || seen[x.ID] || strings.TrimSpace(x.Text) == "" || (x.Severity != "" && !validSeverity(x.Severity)) || !validStage {
			return fmt.Errorf("invalid or repeated claim %q", x.ID)
		}
		seen[x.ID] = true
		order[n] = n
		hashes[n] = sha256.Sum256([]byte(x.Text))
	}
	slices.SortStableFunc(order, func(a, b int) int { return bytes.Compare(hashes[a][:], hashes[b][:]) })
	aliases := make([]string, len(order))
	for n, index := range order {
		key := fmt.Sprintf("c%d", n+1)
		aliases[index] = key
		p.Claims[key] = c.Claims[index].Text
	}
	s := snapshot{dir: os.Getenv("QUINCE_BENCH_REPO"), revs: map[string]string{"base": c.Base, "head": c.Head}}
	diff, err := s.diff()
	if err != nil {
		return err
	}
	if c.Diff != "" && c.Diff != diff {
		return errors.New("case diff does not match the pinned commits")
	}
	p.Diff = diff
	r.Base, r.Head = c.Base, c.Head
	answer, hash, err := ask(model, endpoint, p, s)
	if err != nil {
		return err
	}
	verdicts, err := p.check(answer.Decisions)
	if err != nil {
		return err
	}
	if len(answer.Sources) != len(verdicts) {
		return errors.New("expected one source comparison per claim")
	}
	r.Judge, r.RequestHash = model, hash
	for n, x := range c.Claims {
		d := verdicts[aliases[n]]
		src := answer.Sources[d.Claim]
		if err := s.verify(src); err != nil {
			return fmt.Errorf("claim %s: %w", d.Claim, err)
		}
		idx, ok := groups[d.Issue]
		if !ok {
			idx = len(r.Issues)
			groups[d.Issue] = idx
			kind := "pending"
			if src.Attribution == "pre-existing" {
				kind = "preexisting"
			}
			r.Issues = append(r.Issues, issue{ID: "pending:" + d.Issue, Kind: kind})
		}
		i := &r.Issues[idx]
		i.Claims = append(i.Claims, claim{ID: x.ID, Stage: x.Stage, Severity: x.Severity, Grade: d.Grade, Quote: d.Quote, Evidence: d.Evidence, Reason: d.Reason, Sources: src})
	}
	if err := r.validate(); err != nil {
		return err
	}
	return json.NewEncoder(out).Encode([]review{r})
}

func (p packet) check(decisions []decision) (map[string]decision, error) {
	if len(decisions) != len(p.Claims) {
		return nil, fmt.Errorf("got %d decisions for %d claims", len(decisions), len(p.Claims))
	}
	byID := map[string]decision{}
	for _, d := range decisions {
		text, ok := p.Claims[d.Claim]
		if !ok || byID[d.Claim].Claim != "" {
			return nil, fmt.Errorf("unknown or repeated claim %q", d.Claim)
		}
		if d.Grade == nil || *d.Grade < 0 || *d.Grade > 3 || strings.TrimSpace(d.Reason) == "" {
			return nil, fmt.Errorf("invalid grade or reason for %s", d.Claim)
		}
		if strings.TrimSpace(d.Quote) == "" || !strings.Contains(text, d.Quote) || strings.TrimSpace(d.Evidence) == "" || !(strings.Contains(p.Diff, d.Evidence) || strings.Contains(p.Context, d.Evidence)) {
			return nil, fmt.Errorf("unverifiable citation for %s", d.Claim)
		}
		byID[d.Claim] = d
	}
	for _, d := range byID {
		if _, ok := p.References[d.Issue]; ok {
			continue
		}
		if anchor, ok := byID[d.Issue]; !ok || anchor.Issue != d.Issue {
			return nil, fmt.Errorf("invalid issue %q for %s", d.Issue, d.Claim)
		}
	}
	return byID, nil
}

func ask(model, endpoint string, p packet, s snapshot) (*response, string, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return nil, "", err
	}
	messages := []map[string]string{{"role": "system", "content": rubric}, {"role": "user", "content": string(data)}}
	for round := 0; ; round++ {
		body, err := json.Marshal(map[string]any{"model": model, "messages": messages, "response_format": map[string]string{"type": "json_object"}})
		if err != nil {
			return nil, "", err
		}
		content, err := complete(endpoint, body)
		if err != nil {
			return nil, "", err
		}
		var answer response
		if err := decode(strings.NewReader(content), &answer); err != nil {
			return nil, "", fmt.Errorf("read judge response: %w", err)
		}
		if answer.Lookups == nil {
			return &answer, fmt.Sprintf("%x", sha256.Sum256(body)), nil
		}
		if round >= 12 || len(answer.Lookups) == 0 || len(answer.Lookups) > 8 || answer.Decisions != nil || answer.Sources != nil {
			return nil, "", errors.New("expected 1–8 lookups without verdicts, at most 12 rounds")
		}
		results := make([]page, len(answer.Lookups))
		for i, q := range answer.Lookups {
			results[i], err = s.lookup(q)
			if err != nil {
				return nil, "", err
			}
		}
		data, err = json.Marshal(map[string]any{"results": results, "rounds_left": 11 - round})
		if err != nil {
			return nil, "", err
		}
		messages = append(messages, map[string]string{"role": "assistant", "content": content}, map[string]string{"role": "user", "content": string(data)})
	}
}

func complete(endpoint string, body []byte) (string, error) {
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", errors.New("invalid judge URL")
	}
	host := req.URL.Hostname()
	local := host == "127.0.0.1" || host == "localhost" || host == "::1"
	if req.URL.User != nil || host == "" || !(req.URL.Scheme == "https" || req.URL.Scheme == "http" && local) {
		return "", errors.New("use HTTPS or local HTTP for the judge")
	}
	req.Header.Set("Content-Type", "application/json")
	if key := os.Getenv("QUINCE_BENCH_API_KEY"); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("judge request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("judge returned HTTP %d", resp.StatusCode)
	}
	var reply struct {
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct{ Content string }
		}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&reply); err != nil {
		return "", fmt.Errorf("judge response: %w", err)
	}
	if len(reply.Choices) != 1 || reply.Choices[0].Finish != "stop" {
		return "", errors.New("expected one complete judge response")
	}
	return reply.Choices[0].Message.Content, nil
}
