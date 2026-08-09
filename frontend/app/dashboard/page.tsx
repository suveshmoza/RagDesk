export default function DashboardPage() {
  return (
    <section className='space-y-4'>
      <h1 className='font-[family-name:var(--font-display)] text-4xl text-ink'>Dashboard</h1>
      <p className='max-w-2xl text-lg text-ink-muted'>
        Live feedback trends and offline eval summaries will appear here. System telemetry stays in
        Grafana via the observability profile.
      </p>
    </section>
  );
}
