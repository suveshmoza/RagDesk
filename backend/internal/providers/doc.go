// Package providers defines shared provider error kinds and helpers.
//
// This package must remain a leaf (stdlib only). Adapter packages such as
// embedding/ollama and store/vector/pgvector import providers for error mapping.
// Do not import those adapters from this package — that creates an import cycle.
package providers
