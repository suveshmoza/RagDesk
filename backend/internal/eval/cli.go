package eval

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/queryrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/wiring"
)

// CLI runs the offline eval suite. args are flag arguments (no "eval" verb).
func CLI(args []string) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	dataset := fs.String("dataset", "", "path to a versioned eval dataset directory")
	orgSlug := fs.String("org", "", "eval org slug (default SEED_ORG_SLUG, BOOTSTRAP_ORG_SLUG, or local)")
	judge := fs.String("judge", "on", "on or off")
	baseline := fs.String("baseline", "", "optional baseline JSON; a missing file prints no baseline")
	strictBaseline := fs.Bool("strict-baseline", false, "fail when tenant_leaks or prompt_leaks rise vs --baseline")
	out := fs.String("out", "eval-report.json", "report JSON path")
	if err := fs.Parse(args); err != nil {
		return err
	}

	judgeOn, err := parseJudge(*judge)
	if err != nil {
		return err
	}
	dir := strings.TrimSpace(*dataset)
	if dir == "" {
		dir = defaultDatasetDir()
	}
	slug := strings.TrimSpace(*orgSlug)
	if slug == "" {
		slug = strings.TrimSpace(os.Getenv("SEED_ORG_SLUG"))
	}
	if slug == "" {
		slug = strings.TrimSpace(os.Getenv("BOOTSTRAP_ORG_SLUG"))
	}
	if slug == "" {
		slug = "local"
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := observability.NewLogger(cfg.LogLevel)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	pool, err := postgres.OpenPool(ctx, cfg.Database.URL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	db := postgres.NewStore(pool)

	org, err := db.GetOrganizationBySlug(ctx, slug)
	if err != nil {
		return fmt.Errorf("org %s: %w", slug, err)
	}
	user, err := db.GetAnyUserByOrg(ctx, org.ID)
	if err != nil {
		return fmt.Errorf("org %s has no user: %w", slug, err)
	}
	ds, err := Load(dir)
	if err != nil {
		return err
	}
	cat, err := LoadCatalog(ctx, db, org.ID)
	if err != nil {
		return err
	}

	emb, err := wiring.NewEmbeddingClient(cfg)
	if err != nil {
		return err
	}
	vec, err := wiring.NewVectorStore(cfg, pool)
	if err != nil {
		return err
	}
	llmClient, err := wiring.NewLLMClient(cfg)
	if err != nil {
		return err
	}
	docs := retrieval.AdaptStore(db)
	ret, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs: docs, Queries: docs, Embed: emb, Vector: vec, Config: cfg, Log: log,
	})
	if err != nil {
		return err
	}
	asm, err := generation.NewAssembler(cfg)
	if err != nil {
		return err
	}

	asker := query.NewService(queryrepo.NewQueryRepository(db.Queries()), WithRetry(ret), asm, WithRetryLLM(llmClient), log)

	info := llmClient.ModelInfo()
	runner := Runner{
		DB: db, Retrieval: ret, Query: asker, LLM: llmClient,
		OrgID: org.ID, UserID: user.ID, OtherOrgID: uuid.New(),
		TopK: cfg.Retrieval.TopK, JudgeOn: judgeOn,
		PromptRate: cfg.Dashboard.CostPromptUSDPer1M, CompletionRate: cfg.Dashboard.CostCompletionUSDPer1M,
		Snapshot: Snapshot{
			GitSHA:                 gitSHA(),
			DatasetName:            ds.Manifest.Name,
			DatasetVersion:         ds.Manifest.Version,
			DatasetHash:            ds.Hash,
			ChunkerVersion:         cfg.Ingest.ChunkerVersion,
			EmbeddingProvider:      cfg.Provider.Embedding.Name,
			EmbeddingModel:         cfg.Provider.Embedding.Model,
			VectorProvider:         cfg.Provider.Vector.Name,
			TopK:                   cfg.Retrieval.TopK,
			PromptVersion:          cfg.Generation.PromptVersion,
			LLMProvider:            info.Provider,
			LLMModel:               info.Model,
			Judge:                  PinJudge(llm.ModelInfo{Provider: info.Provider, Model: info.Model}, judgeOn),
			CostPromptUSDPer1M:     cfg.Dashboard.CostPromptUSDPer1M,
			CostCompletionUSDPer1M: cfg.Dashboard.CostCompletionUSDPer1M,
		},
	}
	rep, runErr := runner.Run(ctx, ds, cat)
	if rep.RunID != "" {
		WriteTable(os.Stdout, rep)
		if err := CompareBaseline(os.Stdout, *baseline, rep, *strictBaseline); err != nil {
			return err
		}
		if err := WriteReport(*out, rep); err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "wrote %s\n", *out)
	}
	if errors.Is(runErr, ErrSecurity) {
		return runErr
	}
	return runErr
}

func parseJudge(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on", "true", "1":
		return true, nil
	case "off", "false", "0":
		return false, nil
	default:
		return false, fmt.Errorf("--judge must be on or off")
	}
}

func defaultDatasetDir() string {
	for _, c := range []string{"seed-data/eval/v2", "../seed-data/eval/v2"} {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return "seed-data/eval/v2"
}

func gitSHA() string {
	if v := strings.TrimSpace(os.Getenv("GIT_SHA")); v != "" {
		return v
	}
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
