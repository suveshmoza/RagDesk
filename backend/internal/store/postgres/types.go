package postgres

import "github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"

type (
	Organization                      = sqlc.Organization
	User                              = sqlc.User
	Session                           = sqlc.Session
	SessionWithUser                   = sqlc.GetSessionWithUserRow
	Document                          = sqlc.Document
	Chunk                             = sqlc.Chunk
	IngestionJob                      = sqlc.IngestionJob
	Query                             = sqlc.Query
	QueryRetrieval                    = sqlc.QueryRetrieval
	Feedback                          = sqlc.Feedback
	CreateDocumentParams              = sqlc.CreateDocumentParams
	InsertChunksParams                = sqlc.InsertChunksParams
	CreateQueryParams                 = sqlc.CreateQueryParams
	FinishQueryParams                 = sqlc.FinishQueryParams
	InsertQueryRetrievalsParams       = sqlc.InsertQueryRetrievalsParams
	UpsertFeedbackParams              = sqlc.UpsertFeedbackParams
	DashboardLiveSummaryParams        = sqlc.DashboardLiveSummaryParams
	DashboardLiveSummaryRow           = sqlc.DashboardLiveSummaryRow
	DashboardLiveFeedbackTotalsParams = sqlc.DashboardLiveFeedbackTotalsParams
	DashboardLiveFeedbackTotalsRow    = sqlc.DashboardLiveFeedbackTotalsRow
	DashboardLiveFeedbackSeriesParams = sqlc.DashboardLiveFeedbackSeriesParams
	DashboardLiveFeedbackSeriesRow    = sqlc.DashboardLiveFeedbackSeriesRow
	DashboardLiveKnowledgeGapsParams  = sqlc.DashboardLiveKnowledgeGapsParams
	DashboardLiveKnowledgeGapsRow     = sqlc.DashboardLiveKnowledgeGapsRow
	EvalDataset                       = sqlc.EvalDataset
	EvalCase                          = sqlc.EvalCase
	EvalRun                           = sqlc.EvalRun
	EvalResult                        = sqlc.EvalResult
	InsertEvalRunParams               = sqlc.InsertEvalRunParams
	InsertEvalResultParams            = sqlc.InsertEvalResultParams
)
