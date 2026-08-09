import { getPublicEnv } from '@/lib/env';

export default function ChatPage() {
  const { apiBaseUrl } = getPublicEnv();

  return (
    <section className='space-y-6'>
      <div>
        <p className='text-sm uppercase tracking-[0.14em] text-ink-muted'>Workspace</p>
        <h1 className='mt-2 font-[family-name:var(--font-display)] text-4xl leading-tight text-ink sm:text-5xl'>
          Ask with grounded citations
        </h1>
        <p className='mt-4 max-w-2xl text-lg text-ink-muted'>
          Chat streaming lands in a later phase. This shell confirms navigation, typography, and API
          base configuration.
        </p>
      </div>

      <div
        className='rounded-sm border border-line/70 bg-panel p-5'
        role='status'
        aria-live='polite'
      >
        <p className='text-sm text-ink-muted'>Configured API</p>
        <p className='mt-1 font-mono text-sm text-ink'>{apiBaseUrl}</p>
        <p className='mt-4 text-ink'>
          Empty state: no conversation yet. Connect the query API to begin.
        </p>
      </div>
    </section>
  );
}
