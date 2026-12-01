'use client';

import {
  CheckIcon,
  Code2Icon,
  CopyIcon,
  ExternalLinkIcon,
  PlusIcon,
  RotateCwIcon,
  Trash2Icon,
  XIcon,
} from 'lucide-react';
import { useEffect, useId, useMemo, useRef, useState } from 'react';

import { CardHead } from '@/components/dashboard/components/parts';
import { Orb } from '@/components/orb';
import { PageHeader } from '@/components/page-header';
import { RequireAdmin } from '@/components/RequireAuth';
import { TopBarActions } from '@/components/top-bar';
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import { toast } from '@/components/ui/toast';
import type { EmbedToken } from '@/lib/api';
import {
  useCreateEmbedToken,
  useEmbedTokenList,
  useRevokeEmbedToken,
} from '@/lib/query/embed-tokens';
import { cn } from '@/lib/utils';

const INPUT =
  'w-full rounded-input bg-shell px-3.5 py-3.25 text-ink outline-none placeholder:text-mute focus:outline-2 focus:outline-offset-0 focus:outline-ring focus:outline-solid';

function hostOrigin(): string {
  return typeof window !== 'undefined' ? window.location.origin : 'https://your-ragdesk.example';
}

function installSnippet(token: string): string {
  return `<!-- RagDesk chat widget -->
<script
  src="${hostOrigin()}/embed.js"
  data-token="${token}"
  data-mode="bubble"
  data-position="bottom-right"
  async
></script>`;
}

function parseOrigin(raw: string): string | null {
  const trimmed = raw.trim();
  if (!trimmed) return null;
  try {
    const withScheme = /^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(trimmed) ? trimmed : `https://${trimmed}`;
    const u = new URL(withScheme);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return null;
    if (!u.host) return null;
    return u.origin;
  } catch {
    return null;
  }
}

function relativeCreated(iso: string): string {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return '—';
  const sec = Math.max(0, (Date.now() - then) / 1000);
  if (sec < 60) return 'Just now';
  if (sec < 3600) return `${Math.floor(sec / 60)} min ago`;
  if (sec < 86_400) return `${Math.floor(sec / 3600)} h ago`;
  return new Intl.DateTimeFormat(undefined, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(new Date(iso));
}

function useCopied(resetMs = 1800) {
  const [copied, setCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  function mark() {
    setCopied(true);
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => setCopied(false), resetMs);
  }
  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );
  return { copied, mark };
}

function OriginChips({
  origins,
  onChange,
  originError,
}: {
  origins: string[];
  onChange: (next: string[]) => void;
  originError: string | null;
}) {
  const [draft, setDraft] = useState('');
  const [localError, setLocalError] = useState<string | null>(null);
  const host = hostOrigin();
  const inputId = useId();

  function add(raw: string) {
    const origin = parseOrigin(raw);
    if (!origin) {
      setLocalError('Use a full origin like https://docs.example.com');
      return false;
    }
    if (origins.includes(origin)) {
      setLocalError('That origin is already allowed.');
      return false;
    }
    onChange([...origins, origin]);
    setDraft('');
    setLocalError(null);
    return true;
  }

  function remove(origin: string) {
    onChange(origins.filter((o) => o !== origin));
  }

  return (
    <div className='grid gap-1.5'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <label
          htmlFor={inputId}
          className='text-meta font-medium text-mute'
        >
          Sites that can load the widget
        </label>
        {!origins.includes(host) ? (
          <Button
            type='button'
            variant='ghost'
            size='pill'
            className='h-8 px-2.5 text-meta'
            onClick={() => add(host)}
          >
            <PlusIcon
              strokeWidth={1.7}
              className='size-3.5'
            />
            Add this RagDesk host
          </Button>
        ) : null}
      </div>

      <div
        className={cn(
          'flex min-h-14 flex-wrap items-center gap-1.5 rounded-input bg-shell px-2.5 py-2 focus-within:outline-2 focus-within:outline-offset-0 focus-within:outline-ring',
          (originError || localError) && 'outline-2 outline-offset-0 outline-bad',
        )}
      >
        {origins.map((origin) => (
          <span
            key={origin}
            className='inline-flex max-w-full items-center gap-1 rounded-full bg-surf py-1 pr-1 pl-2.5 text-sm shadow-segment'
          >
            <span className='truncate'>{origin}</span>
            <button
              type='button'
              aria-label={`Remove ${origin}`}
              onClick={() => remove(origin)}
              className='grid size-6 place-items-center rounded-full text-mute hover:bg-hover hover:text-ink'
            >
              <XIcon
                strokeWidth={1.7}
                className='size-3.5'
              />
            </button>
          </span>
        ))}
        <input
          id={inputId}
          value={draft}
          onChange={(e) => {
            setDraft(e.target.value);
            setLocalError(null);
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter' || e.key === ',') {
              e.preventDefault();
              if (draft.trim()) add(draft);
            }
            if (e.key === 'Backspace' && !draft && origins.length > 0) {
              remove(origins[origins.length - 1]!);
            }
          }}
          onBlur={() => {
            if (draft.trim()) add(draft);
          }}
          placeholder={origins.length === 0 ? 'https://docs.example.com' : 'Add another origin'}
          className='min-w-40 flex-1 bg-transparent px-1.5 py-1.5 text-sm outline-none placeholder:text-mute'
        />
      </div>
      <p
        role='alert'
        className='text-meta text-bad empty:hidden'
      >
        {originError || localError}
      </p>
      <p className='text-meta text-mute'>
        Press Enter after each site. Include this host if you want Preview to work.
      </p>
    </div>
  );
}

function SetupGuide({ className }: { className?: string }) {
  const steps = [
    {
      title: 'Allow your site',
      body: 'Add each customer origin (scheme + host). Include this RagDesk host if you want Preview.',
    },
    {
      title: 'Create a token',
      body: 'The raw secret is shown once. Copy the script right away — it won’t be shown again.',
    },
    {
      title: 'Paste one script tag',
      body: 'Drop it before </body> on that site. Visitors get the floating bubble immediately.',
    },
  ] as const;

  return (
    <Card
      variant='panel'
      className={cn('h-full', className)}
    >
      <CardHead
        title='How to set this up'
        description='Three steps. No npm package.'
      />
      <ol className='flex flex-col gap-3.5'>
        {steps.map((step, i) => (
          <li
            key={step.title}
            className='flex gap-3'
          >
            <span
              aria-hidden
              className='grid size-8 shrink-0 place-items-center rounded-full bg-pri-soft text-sm font-semibold text-pri'
            >
              {i + 1}
            </span>
            <div className='min-w-0 pt-0.5'>
              <b className='font-semibold'>{step.title}</b>
              <p className='mt-0.5 text-meta text-mute'>{step.body}</p>
            </div>
          </li>
        ))}
      </ol>
      <div className='mt-auto rounded-2xl bg-shell px-3.5 py-3'>
        <p className='text-meta font-medium text-mute'>Script URL</p>
        <code className='mt-1 block truncate text-sm text-ink'>{hostOrigin()}/embed.js</code>
        <p className='mt-2 text-meta text-mute'>
          Org comes from the token — never from the browser. Revoke anytime to cut off a leaked
          script.
        </p>
      </div>
    </Card>
  );
}

function InstallPanel({ token, onDone }: { token: string; onDone: () => void }) {
  const panelRef = useRef<HTMLDivElement>(null);
  const { copied, mark } = useCopied();
  const snippet = installSnippet(token);

  useEffect(() => {
    panelRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, []);

  async function copySnippet() {
    try {
      await navigator.clipboard.writeText(snippet);
      mark();
      toast.add({ title: 'Snippet copied', description: 'Paste it before </body> on your site.' });
    } catch {
      toast.add({ title: 'Could not copy', type: 'error' });
    }
  }

  return (
    <Card
      ref={panelRef}
      variant='panel'
      className='scroll-mt-4 bg-grad-insight text-on-grad'
    >
      <Badge
        variant='hero'
        className='self-start'
      >
        Do this next
      </Badge>
      <h2 className='mt-2.5 mb-2 font-heading text-xl font-semibold'>Install the widget</h2>
      <p className='text-on-insight-mute'>
        Copy the script once — the secret is inside and won’t be shown again. Then paste it on your
        site, or Preview it here first.
      </p>
      <pre className='mt-4 overflow-x-auto rounded-2xl bg-deep/25 p-3.5 text-xs leading-relaxed whitespace-pre-wrap text-on-grad'>
        {snippet}
      </pre>
      <div className='mt-4.5 flex flex-wrap gap-2'>
        <Button
          type='button'
          size='pill'
          className='rounded-full bg-on-grad px-4.5 py-2.5 font-semibold text-deep hover:brightness-95'
          onClick={() => void copySnippet()}
        >
          {copied ? (
            <CheckIcon
              strokeWidth={1.7}
              className='size-4'
            />
          ) : (
            <CopyIcon strokeWidth={1.7} />
          )}
          {copied ? 'Copied' : 'Copy script'}
        </Button>
        <Button
          type='button'
          variant='surface'
          size='pill'
          onClick={() =>
            window.open(
              `/widget-demo.html?token=${encodeURIComponent(token)}`,
              '_blank',
              'noopener,noreferrer',
            )
          }
        >
          <ExternalLinkIcon strokeWidth={1.7} />
          Preview
        </Button>
        <Button
          type='button'
          variant='ghost'
          size='pill'
          className='text-on-grad hover:bg-on-grad/10 hover:text-on-grad'
          onClick={onDone}
        >
          Done
        </Button>
      </div>
    </Card>
  );
}

function EmbedWorkspace() {
  const list = useEmbedTokenList();
  const create = useCreateEmbedToken();
  const revoke = useRevokeEmbedToken();
  const nameRef = useRef<HTMLInputElement>(null);
  const createCardRef = useRef<HTMLDivElement>(null);

  const [name, setName] = useState('Website widget');
  const [origins, setOrigins] = useState<string[]>(() =>
    typeof window !== 'undefined' ? [window.location.origin] : [],
  );
  const [originError, setOriginError] = useState<string | null>(null);
  const [rate, setRate] = useState('30');
  const [freshRaw, setFreshRaw] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const [showRevoked, setShowRevoked] = useState(false);
  const [pendingRevoke, setPendingRevoke] = useState<EmbedToken | null>(null);

  const items = useMemo(() => list.data?.items ?? [], [list.data?.items]);
  const active = items.filter((t) => !t.revoked_at);
  const revoked = items.filter((t) => t.revoked_at);
  const visible = showRevoked ? revoked : active;

  async function refresh() {
    setRefreshing(true);
    try {
      await list.refetch();
    } finally {
      setRefreshing(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (origins.length === 0) {
      setOriginError('Add at least one site origin.');
      return;
    }
    setOriginError(null);
    try {
      const tok = await create.mutateAsync({
        name: name.trim() || 'Website widget',
        allowed_origins: origins,
        rate_limit_per_minute: Number(rate) || 30,
      });
      if (tok.raw_token) setFreshRaw(tok.raw_token);
      setShowRevoked(false);
    } catch (err) {
      toast.add({
        title: 'Could not create token',
        description: err instanceof Error ? err.message : 'Try again',
        type: 'error',
      });
    }
  }

  async function confirmRevoke() {
    if (!pendingRevoke) return;
    const tok = pendingRevoke;
    setPendingRevoke(null);
    try {
      await revoke.mutateAsync(tok.id);
      toast.add({
        title: 'Token revoked',
        description: 'Existing scripts with this token stop working.',
      });
    } catch (err) {
      toast.add({
        title: 'Could not revoke',
        description: err instanceof Error ? err.message : 'Try again',
        type: 'error',
      });
    }
  }

  function focusCreate() {
    createCardRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    requestAnimationFrame(() => nameRef.current?.focus());
  }

  return (
    <>
      <TopBarActions>
        <Button
          type='button'
          variant='surface'
          size='round'
          aria-label='Refresh tokens'
          disabled={refreshing || list.isFetching}
          onClick={() => void refresh()}
        >
          <RotateCwIcon
            aria-hidden
            className={cn((refreshing || list.isFetching) && 'animate-spin')}
          />
        </Button>
      </TopBarActions>

      <PageHeader
        title='Embed'
        description='One script tag adds a floating chat bubble to any website.'
      />

      {freshRaw ? (
        <div className='mb-3'>
          <InstallPanel
            token={freshRaw}
            onDone={() => setFreshRaw(null)}
          />
        </div>
      ) : null}

      <div className='grid grid-cols-12 items-stretch gap-3'>
        <Card
          ref={createCardRef}
          variant='panel'
          className='col-span-7 h-full scroll-mt-4 max-wide:col-span-12'
        >
          <CardHead
            title={freshRaw ? 'Create another token' : 'New widget'}
            description='Name it, allow the sites that will host it, then create.'
          />
          <form
            className='flex flex-col gap-4'
            onSubmit={(e) => void onCreate(e)}
          >
            <label className='grid gap-1.5'>
              <span className='text-meta font-medium text-mute'>Name</span>
              <input
                ref={nameRef}
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
                className={INPUT}
                placeholder='Docs site'
              />
            </label>

            <OriginChips
              origins={origins}
              onChange={(next) => {
                setOrigins(next);
                setOriginError(null);
              }}
              originError={originError}
            />

            <label className='grid max-w-40 gap-1.5'>
              <span className='text-meta font-medium text-mute'>Rate limit / minute</span>
              <input
                type='number'
                min={1}
                value={rate}
                onChange={(e) => setRate(e.target.value)}
                className={INPUT}
              />
            </label>

            <div className='flex flex-wrap items-center gap-2.5'>
              <Button
                type='submit'
                variant='brand'
                size='cta'
                disabled={create.isPending}
              >
                {create.isPending ? <Spinner /> : <PlusIcon strokeWidth={1.7} />}
                {create.isPending ? 'Creating…' : 'Create token'}
              </Button>
            </div>
          </form>
        </Card>

        <SetupGuide className='col-span-5 max-wide:col-span-12' />
      </div>

      <Card
        variant='panel'
        className='mt-3 p-0'
      >
        <div className='flex flex-wrap items-center justify-between gap-3 px-5 py-4'>
          <div
            role='radiogroup'
            aria-label='Filter tokens'
            className='inline-flex max-w-full gap-0.5 overflow-x-auto rounded-full bg-shell p-0.75 [scrollbar-width:none]'
          >
            {(
              [
                { id: 'active', label: 'Active', count: active.length },
                { id: 'revoked', label: 'Revoked', count: revoked.length },
              ] as const
            ).map((tab) => {
              const selected = showRevoked ? tab.id === 'revoked' : tab.id === 'active';
              return (
                <button
                  key={tab.id}
                  type='button'
                  role='radio'
                  aria-checked={selected}
                  onClick={() => setShowRevoked(tab.id === 'revoked')}
                  className='inline-flex shrink-0 gap-1.5 rounded-full px-3.5 py-1.5 font-medium text-mute transition-colors hover:text-ink aria-checked:bg-surf aria-checked:text-ink aria-checked:shadow-segment'
                >
                  {tab.label}
                  <span className={cn(selected && 'font-semibold text-pri')}>{tab.count}</span>
                </button>
              );
            })}
          </div>
        </div>

        {list.error ? (
          <p
            role='alert'
            className='mx-5 mb-4 rounded-input bg-bad-bg px-3.5 py-3 text-bad'
          >
            <b className='font-semibold'>Couldn’t load tokens.</b>{' '}
            {list.error instanceof Error ? list.error.message : 'Try refresh.'}
          </p>
        ) : null}

        {list.isPending ? (
          <div className='flex items-center gap-2 px-5 pb-8 text-sm text-mute'>
            <Spinner />
            Loading tokens…
          </div>
        ) : null}

        {!list.isPending && !list.error && visible.length === 0 ? (
          <div className='px-5 py-14 text-center text-mute'>
            <Orb
              icon={Code2Icon}
              size='md'
              className='mx-auto mb-4.5'
            />
            <p className='mb-1.5 font-heading text-lg font-semibold text-ink'>
              {showRevoked ? 'No revoked tokens' : 'No widgets yet'}
            </p>
            <p className='mb-4.5'>
              {showRevoked
                ? 'Revoked tokens will show up here.'
                : 'Create a token, copy the script, and paste it on your site.'}
            </p>
            {!showRevoked ? (
              <Button
                type='button'
                variant='brand'
                size='cta'
                onClick={focusCreate}
              >
                <PlusIcon strokeWidth={1.7} />
                Create a token
              </Button>
            ) : null}
          </div>
        ) : null}

        {visible.length > 0 ? (
          <ul className='divide-y divide-line border-t border-line'>
            {visible.map((tok) => (
              <li
                key={tok.id}
                className='flex flex-wrap items-start justify-between gap-3 px-5 py-4'
              >
                <div className='min-w-0 flex-1'>
                  <div className='flex flex-wrap items-center gap-2'>
                    <b className='font-semibold'>{tok.name}</b>
                    <Badge variant='idle'>{tok.token_prefix}…</Badge>
                    <span className='text-meta text-mute'>{tok.rate_limit_per_minute}/min</span>
                  </div>
                  <p className='mt-1 text-meta text-mute'>
                    {showRevoked ? 'Revoked' : 'Created'} {relativeCreated(tok.created_at)}
                  </p>
                  <div className='mt-2 flex flex-wrap gap-1.5'>
                    {tok.allowed_origins.map((origin) => (
                      <span
                        key={origin}
                        className='rounded-full bg-shell px-2.5 py-1 text-xs text-mute'
                      >
                        {origin}
                      </span>
                    ))}
                  </div>
                </div>
                {!showRevoked ? (
                  <Button
                    type='button'
                    variant='ghost'
                    size='pill'
                    className='text-mute hover:text-bad'
                    disabled={revoke.isPending}
                    onClick={() => setPendingRevoke(tok)}
                  >
                    <Trash2Icon strokeWidth={1.7} />
                    Revoke
                  </Button>
                ) : null}
              </li>
            ))}
          </ul>
        ) : null}
      </Card>

      <AlertDialog
        open={pendingRevoke !== null}
        onOpenChange={(open) => {
          if (!open) setPendingRevoke(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Revoke “{pendingRevoke?.name}”?</AlertDialogTitle>
            <AlertDialogDescription>
              Sites using this token will stop answering immediately. You’ll need a new token and
              script to restore the widget.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel variant='surface'>Cancel</AlertDialogCancel>
            <Button
              variant='destructive'
              onClick={() => void confirmRevoke()}
            >
              Revoke token
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}

export default function AdminEmbedPage() {
  return (
    <RequireAdmin>
      <EmbedWorkspace />
    </RequireAdmin>
  );
}
