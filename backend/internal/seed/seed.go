// Package seed loads sample Markdown into an organization and enqueues index jobs.
package seed

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
)

// Result summarizes one seed run (no document bodies).
type Result struct {
	OrgID     uuid.UUID
	OrgSlug   string
	Inserted  int
	Skipped   int
	Enqueued  int
	Processed int
}

// Options configures a seed run.
type Options struct {
	DataDir string
	OrgSlug string
}

// OrgLookup resolves an organization by slug.
type OrgLookup interface {
	GetOrganizationBySlug(ctx context.Context, slug string) (auth.Organization, error)
}

// Run imports Markdown under DataDir/docs (or DataDir if it contains .md files).
// Existing (org_id, content_hash) rows are skipped. New rows use source_type=seed
// and enqueue an index job. Eval fixtures are not imported into the DB.
func Run(ctx context.Context, orgs OrgLookup, docs *document.Service, opts Options) (Result, error) {
	var out Result
	if orgs == nil || docs == nil {
		return out, fmt.Errorf("org lookup and document service are required")
	}
	dir, err := resolveDocsDir(opts.DataDir)
	if err != nil {
		return out, err
	}
	slug := strings.TrimSpace(opts.OrgSlug)
	if slug == "" {
		return out, fmt.Errorf("org slug is required")
	}
	out.OrgSlug = slug

	org, err := orgs.GetOrganizationBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, auth.ErrOrganizationNotFound) {
			return out, fmt.Errorf("organization %q not found (bootstrap first or set SEED_ORG_SLUG)", slug)
		}
		return out, err
	}
	out.OrgID = org.ID

	paths, err := listMarkdown(dir)
	if err != nil {
		return out, err
	}
	if len(paths) == 0 {
		return out, fmt.Errorf("no markdown files under %s", dir)
	}

	for _, path := range paths {
		out.Processed++
		raw, err := os.ReadFile(path)
		if err != nil {
			return out, fmt.Errorf("read %s: %w", path, err)
		}
		canonical, err := ingestion.CanonicalForHash(raw)
		if err != nil {
			return out, fmt.Errorf("normalize %s: %w", path, err)
		}
		hash := ingestion.ContentHash(canonical)

		if _, err := docs.GetDocumentByContentHash(ctx, org.ID, hash); err == nil {
			out.Skipped++
			continue
		} else if !errors.Is(err, document.ErrDocumentNotFound) {
			return out, err
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			rel = filepath.Base(path)
		}
		rel = filepath.ToSlash(rel)
		title := titleFromContent(canonical, rel)
		uri := "seed://" + rel

		_, err = docs.ImportSeed(ctx, org.ID, title, canonical, uri)
		if err != nil {
			var dup *document.DuplicateError
			if errors.As(err, &dup) {
				out.Skipped++
				continue
			}
			return out, fmt.Errorf("insert %s: %w", path, err)
		}
		out.Inserted++
		out.Enqueued++
	}
	return out, nil
}

func resolveDocsDir(dataDir string) (string, error) {
	root := strings.TrimSpace(dataDir)
	if root == "" {
		root = "seed-data"
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	docs := filepath.Join(abs, "docs")
	if st, err := os.Stat(docs); err == nil && st.IsDir() {
		return docs, nil
	}
	if st, err := os.Stat(abs); err == nil && st.IsDir() {
		return abs, nil
	}
	return "", fmt.Errorf("seed data directory not found: %s", abs)
}

func listMarkdown(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown") || strings.HasSuffix(lower, ".txt") {
			out = append(out, filepath.Join(dir, name))
		}
	}
	return out, nil
}

func titleFromContent(canonical, rel string) string {
	for _, line := range strings.Split(canonical, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			t := strings.TrimSpace(strings.TrimPrefix(line, "# "))
			if t != "" {
				return t
			}
		}
	}
	base := filepath.Base(rel)
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext)
}
