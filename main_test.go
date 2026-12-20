package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func score(t *testing.T, input string) report {
	t.Helper()
	var buf bytes.Buffer
	if err := run(strings.NewReader(input), &buf); err != nil {
		t.Fatal(err)
	}
	var got report
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSavedJudgments(t *testing.T) {
	b, err := os.ReadFile("testdata/reviews.json")
	if err != nil {
		t.Fatal(err)
	}
	got := score(t, string(b))
	want := report{
		Reviews: 1, Completed: 1, Captured: 1,
		Published:         recall{Eligible: 2, Detected: 1, Actionable: 1},
		CapturedPublished: recall{Eligible: 2, Detected: 1, Actionable: 1},
		High:              recall{Eligible: 1, Detected: 1, Actionable: 1},
		Candidates:        recall{Eligible: 2, Detected: 2, Actionable: 1},
		Lost:              []loss{{PR: "workspace-switch", Issue: "credential-fields", Claim: "adapter"}},
		Claims:            6, Duplicates: 3, Pending: 1, PrecisionMin: 1, PrecisionMax: 2, SeverityCompared: 1,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestControls(t *testing.T) {
	got := score(t, `[
 {"pr":"quiet","status":"completed","clean":true,"issues":[]},
 {"pr":"failed","status":"failed","clean":true,"issues":[]},
 {"pr":"noise","status":"completed","clean":true,"issues":[{"id":"a","kind":"unsupported","claims":[{"id":"1","stage":"published","grade":0},{"id":"2","stage":"published","grade":0}]}]},
 {"pr":"open","status":"completed","clean":true,"issues":[{"id":"a","kind":"pending","claims":[{"id":"1","stage":"published","grade":2},{"id":"2","stage":"published","grade":3}]}]},
 {"pr":"confirmed","status":"completed","clean":true,"issues":[{"id":"a","kind":"novel","claims":[{"id":"1","stage":"published","grade":3}]}]},
 {"pr":"pooled","status":"completed","clean":true,"issues":[{"id":"a","kind":"novel","claims":[]}]}
 ]`)
	if got.Clean != 2 || got.FalseAlarms != 1 || got.PendingControls != 1 || got.Quarantined != 2 || got.Completed != 5 {
		t.Fatalf("controls: %+v", got)
	}
	if got.Published.Eligible != 0 || got.Novel != 1 || got.PrecisionMin != 1 || got.PrecisionMax != 2 || got.Claims != 5 {
		t.Fatalf("precision: %+v", got)
	}
}

func TestPartialCapture(t *testing.T) {
	got := score(t, `[
 {"pr":"failed","status":"failed","issues":[{"id":"x","kind":"reference","severity":"critical","claims":[]}]},
 {"pr":"hit","status":"completed","captured":true,"issues":[{"id":"x","kind":"reference","severity":"low","claims":[
 {"id":"a","stage":"published","grade":1}, {"id":"b","stage":"published","grade":2,"severity":"low"}, {"id":"c","stage":"withheld","grade":3}]}]}
 ]`)
	if got.Published != (recall{Eligible: 2, Detected: 1}) || got.High != (recall{Eligible: 1}) || got.SeverityAgreed != 1 {
		t.Fatalf("published: %+v", got)
	}
	if got.Candidates != (recall{Eligible: 1, Detected: 1, Actionable: 1}) || got.CapturedPublished != (recall{Eligible: 1, Detected: 1}) || len(got.Lost) != 0 {
		t.Fatalf("candidates: %+v", got)
	}
}

func TestInvalidBatchProducesNoScore(t *testing.T) {
	const valid = `{"pr":"ok","status":"completed","issues":[]}`
	const claim = `{"id":"a","grade":2,"stage":"published"}`
	for _, bad := range []string{valid, `{"pr":"bad","status":"completed","issues":[],"typo":true}`, `{"pr":"bad","status":"completed"}`} {
		reject(t, `[`+valid+`,`+bad+`]`)
	}
	reject(t, `[`+valid+`] []`)
	for _, claims := range []string{claim + `,` + claim, `{"id":"a","stage":"published"}`, `{"id":"a","stage":"published","grade":4}`, `{"id":"a","stage":"withheld","grade":3}`} {
		reject(t, `[{"pr":"bad","status":"completed","issues":[{"id":"i","kind":"pending","claims":[`+claims+`]}]}]`)
	}
}

func reject(t *testing.T, input string) {
	t.Helper()
	var buf bytes.Buffer
	if err := run(strings.NewReader(input), &buf); err == nil || buf.Len() != 0 {
		t.Errorf("input %s: error %v, output %q", input, err, buf.String())
	}
}
