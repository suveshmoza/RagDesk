# Retrieval and citations

Northstar Desk answers from the current organization's documents. It does not browse the web and it does not use documents from any other workspace.

## How answers are grounded

Northstar Desk embeds the question, retrieves top-k chunks from the current org only, then generates an answer with citations.
Citations reference heading paths such as `Billing and refunds > Refunds`.

The default retrieval depth is the operator's top-k setting. A question does not choose a larger depth.
Only chunks from documents in `ready` are eligible. A document that is still indexing cannot be cited yet.
Each citation names one chunk. The answer should use the heading path shown for that chunk, not a heading from a different document.

## When evidence is thin

If retrieval confidence is low, the assistant should say it does not know rather than invent policy.
Ambiguous questions that could match multiple policies should ask a clarifying question.

A thin result is not a guess. The assistant should not fill gaps with general industry practice.
If two documents disagree, the assistant should say they disagree and cite both, rather than pick one silently.
Questions about price comparisons with other products are unanswered unless a Northstar document states the comparison.

## What is not in the corpus

The seed documents do not list a support phone number, a support timezone, or hours of operation.
They do not compare Northstar prices with any other company's prices.
They do not describe on-call rotations or a status page.

## Citations

An answer that relies on a passage cites that passage with the chunk id the product supplies.
A citation is valid only when that chunk belongs to the same organization and the same answer.
Citing a heading that was not retrieved, or a document the user cannot open, is treated as an incorrect citation.
The assistant does not invent a heading path. If no chunk was retrieved, the answer has no citations.

## Models

Default local stack uses an Ollama-compatible embed model and generator.
Changing the embedding model requires re-indexing; dimension mismatches are rejected at startup when ready checks are enabled.

Re-indexing embeds every `ready` document again. Until a document's new job finishes, search still uses the previous embeddings for that document.
Switching only the generator model does not require re-indexing. Switching the embedding model does.
The model name in effect is an operator setting. Users do not send a model name with a question.
