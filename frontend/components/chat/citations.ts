import type { QuerySSECitation } from '@/lib/api';

const MARKER = /\[cite:([0-9a-f-]{36})\]/gi;
/** A marker still arriving at the end of a streamed answer. */
const PARTIAL_MARKER = /\[cite:[^\]]*$/i;

export function sourceAnchor(turnId: string, n: number): string {
  return `source-${turnId}-${n}`;
}

/**
 * Replaces the model's `[cite:<chunk id>]` markers with numbers matching the source chips.
 * Markers for citations the server didn't emit are dropped.
 */
function replaceMarkers(
  answer: string,
  citations: readonly QuerySSECitation[],
  render: (n: number) => string,
): string {
  const numbers = new Map(citations.map((c, i) => [c.chunk_id.toLowerCase(), i + 1]));
  return answer.replace(PARTIAL_MARKER, '').replace(MARKER, (_, id: string) => {
    const n = numbers.get(id.toLowerCase());
    return n ? render(n) : '';
  });
}

/** Markdown with each marker as a `#source-…` link, which SafeMarkdown renders as a citation. */
export function linkCitations(
  answer: string,
  citations: readonly QuerySSECitation[],
  turnId: string,
): string {
  return replaceMarkers(answer, citations, (n) => `[${n}](#${sourceAnchor(turnId, n)})`);
}

export function plainCitations(answer: string, citations: readonly QuerySSECitation[]): string {
  return replaceMarkers(answer, citations, (n) => `[${n}]`);
}
