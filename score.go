package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type review struct {
	PR          string  `json:"pr"`
	Base        string  `json:"base,omitempty"`
	Head        string  `json:"head,omitempty"`
	Judge       string  `json:"judge,omitempty"`
	RequestHash string  `json:"request_sha256,omitempty"`
	Status      string  `json:"status"`
	Clean       bool    `json:"clean"`
	Captured    bool    `json:"captured"`
	Issues      []issue `json:"issues"`
}

type issue struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	Severity string  `json:"severity"`
	Claims   []claim `json:"claims"`
}

type claim struct {
	ID       string   `json:"id"`
	Stage    string   `json:"stage"`
	Grade    *int     `json:"grade"`
	Severity string   `json:"severity"`
	Quote    string   `json:"quote,omitempty"`
	Evidence string   `json:"evidence,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Sources  *sources `json:"sources,omitempty"`
}

type recall struct {
	Eligible   int `json:"eligible"`
	Detected   int `json:"detected"`
	Actionable int `json:"actionable"`
}

func (r *recall) add(grade int) {
	r.Eligible++
	if grade >= 2 {
		r.Detected++
	}
	if grade == 3 {
		r.Actionable++
	}
}

type loss struct {
	PR    string `json:"pr"`
	Issue string `json:"issue"`
	Claim string `json:"claim"`
}

type report struct {
	Reviews           int    `json:"reviews"`
	Completed         int    `json:"completed"`
	Published         recall `json:"published"`
	High              recall `json:"published_high_or_critical"`
	Captured          int    `json:"captured_reviews"`
	Candidates        recall `json:"candidates"`
	CapturedPublished recall `json:"published_with_capture"`
	Lost              []loss `json:"lost,omitempty"`
	Claims            int    `json:"published_claims"`
	Duplicates        int    `json:"duplicates"`
	PrecisionMin      int    `json:"precision_numerator_min"`
	PrecisionMax      int    `json:"precision_numerator_max"`
	Pending           int    `json:"pending_claims"`
	Novel             int    `json:"novel_detections"`
	SeverityCompared  int    `json:"severity_compared"`
	SeverityAgreed    int    `json:"severity_agreed"`
	Clean             int    `json:"completed_clean"`
	FalseAlarms       int    `json:"clean_with_false_alarm"`
	Quarantined       int    `json:"quarantined_controls"`
	PendingControls   int    `json:"pending_controls"`
}

func validSeverity(s string) bool {
	return slices.Contains([]string{"low", "medium", "high", "critical"}, s)
}

func (r review) validate() error {
	if r.Status != "completed" && r.Status != "failed" {
		return errors.New("status must be completed or failed")
	}
	if r.Issues == nil {
		return errors.New("missing issues array")
	}
	if (r.Base == "") != (r.Head == "") {
		return errors.New("expected both base and head")
	}
	seenIssues, seenClaims := map[string]bool{}, map[string]bool{}
	for _, i := range r.Issues {
		if i.ID == "" || seenIssues[i.ID] {
			return fmt.Errorf("empty or repeated issue %q", i.ID)
		}
		seenIssues[i.ID] = true
		var attributions []string
		switch i.Kind {
		case "reference":
			if r.Clean || !validSeverity(i.Severity) {
				return fmt.Errorf("reference %q needs a non-clean PR and valid severity", i.ID)
			}
			fallthrough
		case "novel":
			attributions = []string{"introduced"}
		case "pending":
			attributions = []string{"introduced", "uncertain"}
		case "preexisting":
			attributions = []string{"pre-existing"}
		case "unsupported":
			attributions = []string{"introduced", "pre-existing", "uncertain"}
		default:
			return fmt.Errorf("issue %q: unknown kind %q", i.ID, i.Kind)
		}
		if i.Claims == nil {
			return fmt.Errorf("issue %q: missing claims array", i.ID)
		}
		for _, c := range i.Claims {
			if c.ID == "" || seenClaims[c.ID] {
				return fmt.Errorf("empty or repeated claim %q", c.ID)
			}
			seenClaims[c.ID] = true
			if c.Grade == nil || *c.Grade < 0 || *c.Grade > 3 {
				return fmt.Errorf("claim %q: expected grade 0 to 3", c.ID)
			}
			if (r.Base != "") != (c.Sources != nil) {
				return fmt.Errorf("claim %q: expected source comparison and revisions together", c.ID)
			}
			if src := c.Sources; src != nil {
				if !slices.Contains(attributions, src.Attribution) {
					return fmt.Errorf("claim %q: invalid attribution %q for %s", c.ID, src.Attribution, i.Kind)
				}
				if strings.TrimSpace(src.Comparison) == "" || len(src.Base) == 0 || len(src.Head) == 0 {
					return fmt.Errorf("claim %q: expected a comparison with both base and head citations", c.ID)
				}
			}
			if c.Severity != "" && !validSeverity(c.Severity) {
				return fmt.Errorf("claim %q: invalid severity", c.ID)
			}
			if !(c.Stage == "withheld" && r.Captured || c.Stage == "published" && r.Status == "completed") {
				return fmt.Errorf("claim %q: invalid stage %q for this review", c.ID, c.Stage)
			}
		}
	}
	return nil
}

func (t *report) add(r review) {
	t.Reviews++
	if r.Status == "completed" {
		t.Completed++
	}
	if r.Captured {
		t.Captured++
	}
	var alarm, quarantine, pending bool
	for _, i := range r.Issues {
		var published, best int
		var severity, bestID string
		n := 0
		for _, c := range i.Claims {
			grade := *c.Grade
			if grade > best {
				best, bestID = grade, c.ID
			}
			if c.Stage == "withheld" {
				continue
			}
			n++
			if grade > published {
				published, severity = grade, c.Severity
			}
		}
		t.Claims += n
		if n > 1 {
			t.Duplicates += n - 1
		}
		if i.Kind == "reference" {
			t.Published.add(published)
			if i.Severity == "high" || i.Severity == "critical" {
				t.High.add(published)
			}
			if published >= 2 && severity != "" {
				t.SeverityCompared++
				if severity == i.Severity {
					t.SeverityAgreed++
				}
			}
			if r.Captured {
				t.Candidates.add(best)
				t.CapturedPublished.add(published)
				if best >= 2 && published < 2 {
					t.Lost = append(t.Lost, loss{PR: r.PR, Issue: i.ID, Claim: bestID})
				}
			}
		}
		switch i.Kind {
		case "pending":
			pending = true
			t.Pending += n
			if published >= 2 {
				t.PrecisionMax++
			}
		case "reference", "novel":
			quarantine = quarantine || i.Kind == "novel"
			if published >= 2 {
				t.PrecisionMin++
				t.PrecisionMax++
				if i.Kind == "novel" {
					t.Novel++
				}
			}
		case "unsupported", "preexisting":
			alarm = alarm || n > 0
		}
	}
	if r.Clean {
		if quarantine {
			t.Quarantined++
		} else if pending {
			t.PendingControls++
		} else if r.Status == "completed" {
			t.Clean++
			if alarm {
				t.FalseAlarms++
			}
		}
	}
}
