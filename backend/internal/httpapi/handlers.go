package httpapi

import (
	"log/slog"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/feedback"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/authrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/dashboardrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/documentrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/feedbackrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/queryrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

type routeHandlers struct {
	sessions  *auth.Service
	auth      *auth.Handler
	document  *document.DocumentHandler
	query     *query.QueryHandler
	feedback  *feedback.FeedbackHandler
	dashboard *dashboard.DashboardHandler
}

func newStubRouteHandlers(cfg config.Config) routeHandlers {
	cookies := cookieOpts(cfg)
	return routeHandlers{
		auth:      auth.NewHandler(nil, cookies),
		document:  document.NewDocumentHandler(nil, cfg.HTTP.MaxUploadBytes),
		feedback:  feedback.NewFeedbackHandler(nil),
		dashboard: dashboard.NewDashboardHandler(dashboard.HandlerConfig{MaxRangeDays: cfg.Dashboard.MaxRangeDays}),
		query: query.NewQueryHandler(query.HandlerConfig{
			MaxQuestionChars:       cfg.Retrieval.MaxQuestionChars,
			MaxTokens:              cfg.Generation.MaxTokens,
			PromptVersion:          cfg.Generation.PromptVersion,
			CostPromptUSDPer1M:     cfg.Dashboard.CostPromptUSDPer1M,
			CostCompletionUSDPer1M: cfg.Dashboard.CostCompletionUSDPer1M,
		}),
	}
}

func newRouteHandlers(cfg config.Config, log *slog.Logger, db *postgres.Store, pipeline *QueryPipeline) routeHandlers {
	cookies := cookieOpts(cfg)
	queries := db.Queries()
	out := routeHandlers{
		sessions: auth.NewService(authrepo.NewRepository(queries)),
	}
	out.auth = auth.NewHandler(out.sessions, cookies)
	out.document = document.NewDocumentHandler(
		document.NewService(documentrepo.NewDocumentRepository(queries), document.JobsFrom(db.Jobs())).
			WithTx(documentrepo.NewTxRunner(db)),
		cfg.HTTP.MaxUploadBytes,
	)
	out.feedback = feedback.NewFeedbackHandler(feedback.NewService(feedbackrepo.NewFeedbackRepository(queries)))
	out.dashboard = dashboard.NewDashboardHandler(dashboard.HandlerConfig{
		Service: dashboard.NewService(dashboardrepo.NewDashboardRepository(queries), dashboard.Options{
			MinSample:              int64(cfg.Dashboard.MinSample),
			LowAnswerability:       cfg.Dashboard.LowAnswerability,
			CostPromptUSDPer1M:     cfg.Dashboard.CostPromptUSDPer1M,
			CostCompletionUSDPer1M: cfg.Dashboard.CostCompletionUSDPer1M,
		}),
		MaxRangeDays: cfg.Dashboard.MaxRangeDays,
	})

	var (
		retrieve  query.Retriever
		assemble  query.Assembler
		generator llm.Client
	)
	if pipeline != nil {
		retrieve = pipeline.Retrieve
		assemble = pipeline.Assemble
		generator = pipeline.LLM
	}
	out.query = query.NewQueryHandler(query.HandlerConfig{
		Service:                query.NewService(queryrepo.NewQueryRepository(queries), retrieve, assemble, generator, log),
		MaxQuestionChars:       cfg.Retrieval.MaxQuestionChars,
		MaxTokens:              cfg.Generation.MaxTokens,
		PromptVersion:          cfg.Generation.PromptVersion,
		CostPromptUSDPer1M:     cfg.Dashboard.CostPromptUSDPer1M,
		CostCompletionUSDPer1M: cfg.Dashboard.CostCompletionUSDPer1M,
	})
	return out
}
