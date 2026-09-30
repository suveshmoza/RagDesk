package llm

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"

	"github.com/suveshmoza/ragdesk/backend/internal/observability"
)

// Traced records spans and metrics around a real generation client.
// Prompts and completions are not span attributes.
func Traced(inner Client) Client {
	if inner == nil {
		return nil
	}
	return tracedClient{inner: inner}
}

type tracedClient struct {
	inner Client
}

func (t tracedClient) ModelInfo() ModelInfo { return t.inner.ModelInfo() }

func (t tracedClient) Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error) {
	info := t.inner.ModelInfo()
	ctx, span := observability.Start(ctx, "llm.generate", llmAttrs(info)...)
	start := time.Now()
	res, err := t.inner.Generate(ctx, req)
	observability.DefaultMetrics.ObserveProvider("llm", info.Provider, "generate", time.Since(start), err)
	if err == nil {
		observability.DefaultMetrics.ObserveTokens(info.Provider, info.Model, "prompt", res.Usage.PromptTokens)
		observability.DefaultMetrics.ObserveTokens(info.Provider, info.Model, "completion", res.Usage.CompletionTokens)
		span.SetAttributes(usageAttrs(res.Usage)...)
	}
	observability.End(span, err)
	return res, err
}

func (t tracedClient) Stream(ctx context.Context, req GenerateRequest) (<-chan StreamEvent, error) {
	info := t.inner.ModelInfo()
	ctx, span := observability.Start(ctx, "llm.stream", llmAttrs(info)...)
	start := time.Now()
	ch, err := t.inner.Stream(ctx, req)
	if err != nil {
		observability.DefaultMetrics.ObserveProvider("llm", info.Provider, "stream", time.Since(start), err)
		observability.End(span, err)
		return nil, err
	}
	out := make(chan StreamEvent)
	go func() {
		defer close(out)
		var streamErr error
		var usage Usage
		forwarding := true
		for ev := range ch {
			if ev.Err != nil && streamErr == nil {
				streamErr = ev.Err
			}
			if ev.Done != nil {
				usage = *ev.Done
			}
			if !forwarding {
				continue
			}
			select {
			case <-ctx.Done():
				forwarding = false
				if streamErr == nil {
					streamErr = ctx.Err()
				}
			case out <- ev:
			}
		}
		observability.DefaultMetrics.ObserveProvider("llm", info.Provider, "stream", time.Since(start), streamErr)
		observability.DefaultMetrics.ObserveTokens(info.Provider, info.Model, "prompt", usage.PromptTokens)
		observability.DefaultMetrics.ObserveTokens(info.Provider, info.Model, "completion", usage.CompletionTokens)
		span.SetAttributes(usageAttrs(usage)...)
		observability.End(span, streamErr)
	}()
	return out, nil
}

func llmAttrs(info ModelInfo) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String("gen_ai.system", info.Provider),
		semconv.GenAIRequestModel(info.Model),
	}
}

func usageAttrs(usage Usage) []attribute.KeyValue {
	attrs := make([]attribute.KeyValue, 0, 2)
	if usage.PromptTokens > 0 {
		attrs = append(attrs, semconv.GenAIUsageInputTokens(usage.PromptTokens))
	}
	if usage.CompletionTokens > 0 {
		attrs = append(attrs, semconv.GenAIUsageOutputTokens(usage.CompletionTokens))
	}
	return attrs
}
