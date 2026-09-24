# Retrieval and citations

## How answers are grounded

Northstar Desk embeds the question, retrieves top-k chunks from the current org only, then generates an answer with citations.
Citations reference heading paths such as `Billing and refunds > Refunds`.

## When evidence is thin

If retrieval confidence is low, the assistant should say it does not know rather than invent policy.
Ambiguous questions that could match multiple policies should ask a clarifying question.

## Models

Default local stack uses an Ollama-compatible embed model and generator.
Changing the embedding model requires re-indexing; dimension mismatches are rejected at startup when ready checks are enabled.
