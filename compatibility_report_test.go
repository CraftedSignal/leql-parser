package leql

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

type corpusSource struct {
	Query       string `json:"query"`
	Description string `json:"description"`
}
type corpusCase struct {
	ID             string   `json:"case_id"`
	InputSHA       string   `json:"input_sha256"`
	Classification string   `json:"classification"`
	Provenance     string   `json:"provenance"`
	APIs           []string `json:"apis"`
}
type corpusManifest struct {
	SchemaVersion int               `json:"schema_version"`
	Language      string            `json:"language"`
	SourceFiles   map[string]string `json:"source_files"`
	Cases         []corpusCase      `json:"cases"`
}
type corpusInput struct{ ID, Query string }
type compatibilityRow struct {
	CaseID               string   `json:"case_id"`
	API                  string   `json:"api"`
	InputSHA             string   `json:"input_sha256"`
	Revision             string   `json:"parser_revision"`
	Errors               []string `json:"errors"`
	ExpressionIncomplete bool     `json:"expression_incomplete"`
	ExpressionPresent    bool     `json:"expression_present"`
	ConditionCount       int      `json:"condition_count"`
	InternalFailure      bool     `json:"internal_failure"`
	Consumption          string   `json:"consumption"`
	Correctness          string   `json:"correctness"`
	ExpectationID        *string  `json:"expectation_id"`
	EvidenceRefs         []string `json:"evidence_refs"`
	RawResult            any      `json:"raw_result"`
}

var corpusPaths = []string{"testdata/corpus.json", "testdata/rapid7_docs_corpus.json", "testdata/scraped_queries.json"}
var corpusAPIs = []string{"ExtractConditions", "AnalyzeQuery"}

func corpusDigest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func loadCorpus() (corpusManifest, []corpusInput, error) {
	var m corpusManifest
	b, err := os.ReadFile(".github/real-query-corpus.json")
	if err != nil {
		return m, nil, err
	}
	if err = json.Unmarshal(b, &m); err != nil {
		return m, nil, err
	}
	var inputs []corpusInput
	for _, path := range corpusPaths {
		b, err = os.ReadFile(path)
		if err != nil {
			return m, nil, err
		}
		if strings.HasPrefix(string(b), "version https://git-lfs.github.com/spec/") {
			return m, nil, fmt.Errorf("LFS pointer: %s", path)
		}
		if m.SourceFiles[path] != corpusDigest(b) {
			return m, nil, fmt.Errorf("source hash: %s", path)
		}
		var source []corpusSource
		if err = json.Unmarshal(b, &source); err != nil {
			return m, nil, err
		}
		for i, c := range source {
			if c.Query == "" {
				return m, nil, fmt.Errorf("empty query: %s:%d", path, i)
			}
			inputs = append(inputs, corpusInput{fmt.Sprintf("%s:%d", path, i), c.Query})
		}
	}
	return m, inputs, validateCorpus(m, inputs)
}
func validateCorpus(m corpusManifest, inputs []corpusInput) error {
	if m.SchemaVersion != 1 || m.Language != "leql" || len(m.SourceFiles) != len(corpusPaths) || len(inputs) != len(m.Cases) {
		return fmt.Errorf("inventory mismatch")
	}
	for i, c := range inputs {
		e := m.Cases[i]
		if e.ID != c.ID || e.InputSHA != corpusDigest([]byte(c.Query)) || e.Classification != "unresolved" || e.Provenance != "unresolved" || !reflect.DeepEqual(e.APIs, corpusAPIs) {
			return fmt.Errorf("case mismatch: %s", c.ID)
		}
	}
	return nil
}
func extractionDiagnostics(r *ParseResult, row *compatibilityRow) {
	if r == nil {
		row.InternalFailure = true
		return
	}
	row.Errors = append(row.Errors, r.Errors...)
	row.ExpressionIncomplete = row.ExpressionIncomplete || r.ExpressionIncomplete
	for _, j := range r.Joins {
		if j.Subsearch != nil {
			extractionDiagnostics(j.Subsearch, row)
		}
	}
}
func semanticDiagnostics(r *SemanticQuery, row *compatibilityRow) {
	if r == nil {
		row.InternalFailure = true
		return
	}
	row.Errors = append(row.Errors, r.Errors...)
	row.ExpressionIncomplete = row.ExpressionIncomplete || r.ExpressionIncomplete
	for _, j := range r.Joins {
		if j.Subquery != nil {
			semanticDiagnostics(j.Subquery, row)
		}
	}
}
func runCorpusCase(c corpusInput, api, revision string) (row compatibilityRow) {
	row = compatibilityRow{CaseID: c.ID, API: api, InputSHA: corpusDigest([]byte(c.Query)), Revision: revision, Errors: []string{}, Consumption: "unverified", Correctness: "unverified", EvidenceRefs: []string{"LEQLParser.g4:query", "extractor.go:extractConditions"}, RawResult: map[string]any{"error": "no result"}}
	defer func() {
		if r := recover(); r != nil {
			row.InternalFailure = true
			row.Errors = append(row.Errors, fmt.Sprint(r))
			row.RawResult = map[string]any{"panic": fmt.Sprint(r)}
		}
	}()
	if api == "ExtractConditions" {
		r := ExtractConditions(c.Query)
		extractionDiagnostics(r, &row)
		if r != nil {
			row.RawResult = r
			row.ExpressionPresent = r.Expression != nil
			row.ConditionCount = len(r.Conditions)
		}
	} else {
		r := AnalyzeQuery(c.Query)
		semanticDiagnostics(r, &row)
		if r != nil {
			row.RawResult = r
			row.ExpressionPresent = r.Expression != nil
			row.ConditionCount = len(r.Conditions)
		}
	}
	for _, e := range row.Errors {
		if strings.HasPrefix(e, "parser panic: ") {
			row.InternalFailure = true
		}
	}
	if len(row.Errors) == 0 && !row.InternalFailure {
		row.Consumption = "verified"
	}
	return
}
func TestCompatibilityInventoryFaults(t *testing.T) {
	m, inputs, err := loadCorpus()
	if err != nil {
		t.Fatal(err)
	}
	if err = validateCorpus(m, inputs[:len(inputs)-1]); err == nil {
		t.Fatal("missing case accepted")
	}
	changed := append([]corpusInput(nil), inputs...)
	changed[0].Query += " "
	if err = validateCorpus(m, changed); err == nil {
		t.Fatal("changed input accepted")
	}
	changed = append([]corpusInput(nil), inputs...)
	changed[1] = changed[0]
	if err = validateCorpus(m, changed); err == nil {
		t.Fatal("duplicate accepted")
	}
}
func TestCompatibilityContinuesAfterDiagnostic(t *testing.T) {
	a := runCorpusCase(corpusInput{"x:0", "where("}, corpusAPIs[0], strings.Repeat("0", 40))
	b := runCorpusCase(corpusInput{"x:1", "where(x=1)"}, corpusAPIs[1], strings.Repeat("0", 40))
	if len(a.Errors) == 0 || len(b.Errors) != 0 || b.CaseID != "x:1" {
		t.Fatalf("unexpected rows: %+v %+v", a, b)
	}
}
func TestCompatibilityOwnedChildDiagnostics(t *testing.T) {
	row := compatibilityRow{Errors: []string{}}
	extractionDiagnostics(&ParseResult{Joins: []JoinInfo{{Subsearch: &ParseResult{ExpressionIncomplete: true, Errors: []string{"parser panic: child"}}}}}, &row)
	if !row.ExpressionIncomplete || len(row.Errors) != 1 {
		t.Fatalf("child lost: %+v", row)
	}
}
func TestCompatibilityReport(t *testing.T) {
	_, inputs, err := loadCorpus()
	if err != nil {
		t.Fatal(err)
	}
	path := os.Getenv("LEQL_COMPATIBILITY_RESULTS")
	if path == "" {
		return
	}
	rev, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	for _, c := range inputs {
		for _, api := range corpusAPIs {
			if err = enc.Encode(runCorpusCase(c, api, strings.TrimSpace(string(rev)))); err != nil {
				_ = f.Close()
				t.Fatal(err)
			}
		}
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}
