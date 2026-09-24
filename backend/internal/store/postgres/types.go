package postgres

import "github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"

type (
	Organization                = sqlc.Organization
	User                        = sqlc.User
	Session                     = sqlc.Session
	SessionWithUser             = sqlc.GetSessionWithUserRow
	Document                    = sqlc.Document
	Chunk                       = sqlc.Chunk
	IngestionJob                = sqlc.IngestionJob
	Query                       = sqlc.Query
	QueryRetrieval              = sqlc.QueryRetrieval
	CreateDocumentParams        = sqlc.CreateDocumentParams
	InsertChunksParams          = sqlc.InsertChunksParams
	CreateQueryParams           = sqlc.CreateQueryParams
	FinishQueryParams           = sqlc.FinishQueryParams
	InsertQueryRetrievalsParams = sqlc.InsertQueryRetrievalsParams
)
