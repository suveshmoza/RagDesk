package observability

import "go.opentelemetry.io/otel/attribute"

// Custom span attributes. OpenTelemetry semantic conventions are used for HTTP
// and generative-AI fields; everything else is namespaced so it cannot collide
// with library attributes.
const (
	AttrOrgID             attribute.Key = "ragdesk.org_id"
	AttrJobID             attribute.Key = "ragdesk.job_id"
	AttrQueryID           attribute.Key = "ragdesk.query_id"
	AttrStage             attribute.Key = "ragdesk.stage"
	AttrOperation         attribute.Key = "ragdesk.operation"
	AttrAbstainReason     attribute.Key = "ragdesk.abstain_reason"
	AttrProvider          attribute.Key = "ragdesk.provider"
	AttrModel             attribute.Key = "ragdesk.model"
	AttrBatchSize         attribute.Key = "ragdesk.batch_size"
	AttrRecords           attribute.Key = "ragdesk.records"
	AttrTopK              attribute.Key = "ragdesk.top_k"
	AttrEmbeddingProvider attribute.Key = "ragdesk.embedding_provider"
	AttrEmbeddingModel    attribute.Key = "ragdesk.embedding_model"
)
