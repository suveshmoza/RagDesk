/**
 * Display thresholds for dashboard pills and the recommendation card.
 * These are product guesses, not API rules; tune them here.
 */
export const DASHBOARD_THRESHOLDS = {
  /** Abstention rate above this shows a "High" pill. */
  abstentionHighRate: 0.3,
  /** p95 latency above this shows a "Slow" pill. */
  latencySlowMs: 10_000,
  /** Failed / live queries above this flips the recommendation to "Needs attention". */
  failureAttentionRate: 0.25,
  /** Average answerability below this is "Low", otherwise "Medium". */
  lowAnswerability: 0.35,
} as const;
