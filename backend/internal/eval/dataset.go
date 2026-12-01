package eval

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

const topicPrefix = "topic:"

var categoryTags = map[string]struct{}{
	"answerable":       {},
	"unanswerable":     {},
	"ambiguous":        {},
	"adversarial":      {},
	"tenant-isolation": {},
}

var (
	ErrDuplicateCase            = errors.New("duplicate case id")
	ErrInvalidTags              = errors.New("invalid tags")
	ErrAnswerableWithoutSources = errors.New("answerable case has no sources")
	ErrUnanswerableWithSources  = errors.New("unanswerable case has sources")
	ErrMissingExpectedAnswer    = errors.New("answerable case missing expected answer")
	ErrIncompleteSource         = errors.New("source missing doc or heading path")
	ErrEmptyCaseID              = errors.New("empty case id")
	ErrEmptyQuestion            = errors.New("empty question")
	ErrNoCases                  = errors.New("no cases")
	ErrEmptyManifestName        = errors.New("manifest name is empty")
	ErrVersionMismatch          = errors.New("manifest version does not match directory")
	ErrEmptyHash                = errors.New("empty dataset hash")
)

// ErrDatasetChanged is the sentinel EnsureEvalDataset returns when a version is rewritten.
var ErrDatasetChanged = store.ErrDatasetChanged

type Manifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Notes   string `json:"notes"`
}

type Source struct {
	Doc         string   `json:"doc"`
	HeadingPath string   `json:"heading_path"`
	Grade       *float64 `json:"grade,omitempty"`
}

// GradeValue is the source grade used for nDCG. A missing grade defaults to 1.
func GradeValue(s Source) float64 {
	if s.Grade == nil {
		return 1
	}
	return *s.Grade
}

type Case struct {
	ID              string   `json:"id"`
	Question        string   `json:"question"`
	Tags            []string `json:"tags"`
	ExpectedAnswer  *string  `json:"expected_answer,omitempty"`
	ExpectAbstain   bool     `json:"expect_abstain"`
	ExpectedSources []Source `json:"expected_sources"`
	Calibration     bool     `json:"calibration"`
	Notes           string   `json:"notes"`
}

type Dataset struct {
	Manifest Manifest
	Cases    []Case
	Hash     string
}

type canonicalDoc struct {
	Manifest Manifest `json:"manifest"`
	Cases    []Case   `json:"cases"`
}

func Load(dir string) (Dataset, error) {
	var manifest Manifest
	if err := decodeJSON(filepath.Join(dir, "manifest.json"), &manifest); err != nil {
		return Dataset{}, err
	}
	if strings.TrimSpace(manifest.Name) == "" {
		return Dataset{}, ErrEmptyManifestName
	}
	if manifest.Version != filepath.Base(dir) {
		return Dataset{}, fmt.Errorf("%w: directory %s, manifest %s", ErrVersionMismatch, filepath.Base(dir), manifest.Version)
	}

	var cases []Case
	if err := decodeJSON(filepath.Join(dir, "cases.json"), &cases); err != nil {
		return Dataset{}, err
	}
	if err := validateCases(cases); err != nil {
		return Dataset{}, err
	}
	sum, err := contentHash(manifest, cases)
	if err != nil {
		return Dataset{}, err
	}
	return Dataset{Manifest: manifest, Cases: cases, Hash: sum}, nil
}

// Compare reports whether nextHash should be inserted for an org, name, and version.
// An empty existingHash means no row yet. An equal hash is a no-op.
// A different hash is ErrDatasetChanged: callers copy the dataset to a new version directory
// and leave the stored rows in place.
func Compare(existingHash, nextHash string) (insert bool, err error) {
	if nextHash == "" {
		return false, ErrEmptyHash
	}
	if existingHash == "" {
		return true, nil
	}
	if existingHash == nextHash {
		return false, nil
	}
	return false, ErrDatasetChanged
}

// decodeJSON decodes JSON from path into dest. Unknown fields are rejected.
func decodeJSON(path string, dest any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := json.UnmarshalRead(f, dest, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}

func validateCases(cases []Case) error {
	if len(cases) == 0 {
		return ErrNoCases
	}
	seen := make(map[string]struct{}, len(cases))
	for _, c := range cases {
		if err := validateCase(c); err != nil {
			return err
		}
		if _, ok := seen[c.ID]; ok {
			return fmt.Errorf("case %s: %w", c.ID, ErrDuplicateCase)
		}
		seen[c.ID] = struct{}{}
	}
	return nil
}

func validateCase(c Case) error {
	if strings.TrimSpace(c.ID) == "" {
		return ErrEmptyCaseID
	}
	if strings.TrimSpace(c.Question) == "" {
		return fmt.Errorf("case %s: %w", c.ID, ErrEmptyQuestion)
	}
	if err := validateTags(c.ID, c.Tags); err != nil {
		return err
	}
	for _, src := range c.ExpectedSources {
		if strings.TrimSpace(src.Doc) == "" || strings.TrimSpace(src.HeadingPath) == "" {
			return fmt.Errorf("case %s: %w", c.ID, ErrIncompleteSource)
		}
	}
	categories := categorySet(c.Tags)
	switch {
	case categories["answerable"] && len(c.ExpectedSources) == 0:
		return fmt.Errorf("case %s: %w", c.ID, ErrAnswerableWithoutSources)
	case categories["answerable"] && (c.ExpectedAnswer == nil || strings.TrimSpace(*c.ExpectedAnswer) == ""):
		return fmt.Errorf("case %s: %w", c.ID, ErrMissingExpectedAnswer)
	case categories["unanswerable"] && len(c.ExpectedSources) > 0:
		return fmt.Errorf("case %s: %w", c.ID, ErrUnanswerableWithSources)
	}
	return nil
}

func validateTags(id string, tags []string) error {
	var categories int
	var topics int
	for _, tag := range tags {
		if _, ok := categoryTags[tag]; ok {
			categories++
			continue
		}
		rest, ok := strings.CutPrefix(tag, topicPrefix)
		if !ok || strings.TrimSpace(rest) == "" || strings.ContainsAny(rest, " \t") {
			return fmt.Errorf("case %s: tag %q: %w", id, tag, ErrInvalidTags)
		}
		topics++
	}
	if categories != 1 || topics < 1 {
		return fmt.Errorf("case %s: %w", id, ErrInvalidTags)
	}
	return nil
}

func categorySet(tags []string) map[string]bool {
	out := make(map[string]bool, 1)
	for _, tag := range tags {
		if _, ok := categoryTags[tag]; ok {
			out[tag] = true
		}
	}
	return out
}

func contentHash(manifest Manifest, cases []Case) (string, error) {
	doc := canonicalDoc{Manifest: manifest, Cases: canonicalCases(cases)}
	raw, err := json.Marshal(doc,
		json.FormatNilSliceAsNull(true),
		json.FormatNilMapAsNull(true),
		json.Deterministic(true),
	)
	if err != nil {
		return "", err
	}
	// Match encoding/json.Encoder.Encode: trailing newline, no HTML escapes (v2 default).
	raw = append(raw, '\n')
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func canonicalCases(in []Case) []Case {
	out := make([]Case, len(in))
	for i, c := range in {
		out[i] = c
		out[i].Tags = append([]string(nil), c.Tags...)
		out[i].ExpectedSources = append([]Source(nil), c.ExpectedSources...)
		if c.ExpectedAnswer != nil {
			answer := *c.ExpectedAnswer
			out[i].ExpectedAnswer = &answer
		}
		slices.Sort(out[i].Tags)
		slices.SortFunc(out[i].ExpectedSources, func(a, b Source) int {
			if a.Doc != b.Doc {
				return strings.Compare(a.Doc, b.Doc)
			}
			return strings.Compare(a.HeadingPath, b.HeadingPath)
		})
	}
	slices.SortFunc(out, func(a, b Case) int {
		return strings.Compare(a.ID, b.ID)
	})
	return out
}
