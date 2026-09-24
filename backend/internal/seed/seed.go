// Package seed loads sample Markdown into an organization and enqueues index jobs.
package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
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

// Run imports Markdown under DataDir/docs (or DataDir if it contains .md files).
// Existing (org_id, content_hash) rows are skipped. New rows use source_type=seed
// and enqueue an index job. Eval fixtures are not imported into the DB.
func Run(ctx context.Context, db *postgres.Store, opts Options) (Result, error) {
	var out Result
	if db == nil {
		return out, fmt.Errorf("store is required")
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

	org, err := db.GetOrganizationBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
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

		if _, err := db.GetDocumentByContentHash(ctx, org.ID, hash); err == nil {
			out.Skipped++
			continue
		} else if !errors.Is(err, store.ErrNotFound) {
			return out, err
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			rel = filepath.Base(path)
		}
		rel = filepath.ToSlash(rel)
		title := titleFromContent(canonical, rel)
		uri := "seed://" + rel

		err = db.InTx(ctx, func(tx *postgres.Store) error {
			created, err := tx.CreateDocument(ctx, postgres.CreateDocumentParams{
				OrgID:       org.ID,
				SourceType:  "seed",
				SourceUri:   &uri,
				Title:       title,
				RawContent:  canonical,
				ContentHash: hash,
				Status:      "pending",
				Version:     1,
				Metadata:    json.RawMessage(`{"seed":true}`),
			})
			if err != nil {
				return err
			}
			_, err = jobs.NewService(tx).Enqueue(ctx, org.ID, created.ID, "index")
			return err
		})
		if err != nil {
			// Race: another seed process inserted the same hash.
			if errors.Is(err, store.ErrConflict) {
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
