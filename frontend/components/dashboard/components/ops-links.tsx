import { ExternalLinkIcon } from 'lucide-react';

import { Card } from '@/components/ui/card';
import { getOpsLinks } from '@/lib/env';
import { cn } from '@/lib/utils';

import { CardHead } from './parts';

const LINKS = [
  { key: 'grafana' as const, label: 'Grafana', blurb: 'Overview dashboards' },
  { key: 'jaeger' as const, label: 'Jaeger', blurb: 'Traces for asks & ingest' },
  { key: 'prometheus' as const, label: 'Prometheus', blurb: 'Metrics & alerts' },
];

export function OpsLinks({ className }: { className?: string }) {
  const urls = getOpsLinks();

  return (
    <Card
      variant='panel'
      role='region'
      aria-label='Operations'
      className={cn(className)}
    >
      <CardHead
        title='Operations'
        description='Local observe stack (make up-observe)'
      />
      <ul className='mt-3 flex flex-col gap-2'>
        {LINKS.map((link) => (
          <li key={link.key}>
            <a
              href={urls[link.key]}
              target='_blank'
              rel='noreferrer'
              className='flex items-center justify-between gap-3 rounded-xl bg-shell px-3.5 py-3 text-sm outline-none hover:bg-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-pri'
            >
              <span>
                <b className='font-semibold'>{link.label}</b>
                <span className='mt-0.5 block text-xs text-mute'>{link.blurb}</span>
              </span>
              <ExternalLinkIcon
                aria-hidden
                strokeWidth={1.7}
                className='size-4 shrink-0 text-mute'
              />
            </a>
          </li>
        ))}
      </ul>
    </Card>
  );
}
