// oxlint-disable next/no-img-element
import { ActivityIcon, ChartNoAxesCombinedIcon, FilesIcon, MessageSquareIcon } from 'lucide-react';
import Link from 'next/link';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty';

const OPS_LINKS: readonly {
  title: string;
  href: string;
  detail: string;
  icon: string;
}[] = [
  {
    title: 'Grafana',
    href: 'http://127.0.0.1:3001',
    detail: 'System metrics',
    icon: '/grafana.webp',
  },
  {
    title: 'Jaeger',
    href: 'http://127.0.0.1:16686',
    detail: 'Request traces',
    icon: '/jaeger.webp',
  },
  {
    title: 'Prometheus',
    href: 'http://127.0.0.1:9090',
    detail: 'Raw metrics',
    icon: '/prometheus.webp',
  },
];

export function OpsLinks({ isAdmin }: { isAdmin: boolean }) {
  return (
    <div className='grid min-w-0 gap-4 @4xl:grid-cols-2'>
      <Card>
        <CardHeader>
          <CardTitle className='flex items-center gap-2'>
            <ChartNoAxesCombinedIcon
              aria-hidden
              className='size-4 shrink-0 text-muted-foreground'
            />
            Eval history
          </CardTitle>

          <CardDescription>
            Offline eval runs are separate from live feedback. Results land when Phase 11 /
            <code className='mx-1 rounded bg-muted px-1 py-0.5 text-xs'>make eval</code>
            is available.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Empty className='border'>
            <EmptyHeader>
              <EmptyMedia variant='icon'>
                <ChartNoAxesCombinedIcon />
              </EmptyMedia>
              <EmptyTitle>No eval runs yet</EmptyTitle>
              <EmptyDescription>
                Product analytics on this page stay distinct from the offline harness and system
                telemetry.
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className='flex items-center gap-2'>
            <ActivityIcon
              aria-hidden
              className='size-4 shrink-0 text-muted-foreground'
            />
            Operational links
          </CardTitle>
          <CardDescription>
            Local observability profile endpoints (localhost only). Product metrics stay above.
          </CardDescription>
        </CardHeader>
        <CardContent className='space-y-3'>
          <ul className='grid grid-cols-2 gap-2'>
            {OPS_LINKS.map((link) => (
              <li
                key={link.href}
                className='min-w-0'
              >
                <a
                  href={link.href}
                  target='_blank'
                  rel='noreferrer'
                  className='flex h-full min-w-0 items-start gap-2.5 rounded-lg border bg-muted/40 p-2.5 transition-colors hover:bg-muted focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none'
                >
                  <img
                    src={link.icon}
                    alt=''
                    className='size-8 shrink-0 rounded-md object-contain'
                  />
                  <span className='min-w-0 flex-1'>
                    <span className='flex items-center gap-1 text-sm font-medium text-foreground'>
                      <span className='truncate'>{link.title}</span>
                    </span>
                    <span className='mt-0.5 block truncate text-xs font-normal text-muted-foreground'>
                      {link.detail}
                    </span>
                  </span>
                </a>
              </li>
            ))}
          </ul>
          <div className='flex flex-wrap gap-2 pt-1'>
            <Button
              variant='outline'
              size='sm'
              nativeButton={false}
              render={<Link href='/' />}
            >
              <MessageSquareIcon />
              Open Chat
            </Button>
            {isAdmin ? (
              <Button
                variant='outline'
                size='sm'
                nativeButton={false}
                render={<Link href='/admin/documents' />}
              >
                <FilesIcon />
                Documents
              </Button>
            ) : null}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
