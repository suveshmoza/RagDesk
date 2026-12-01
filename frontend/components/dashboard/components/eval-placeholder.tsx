import Link from 'next/link';

import { Card } from '@/components/ui/card';
import { cn } from '@/lib/utils';

import { CardHead } from './parts';

/** Eval history API is still Phase 11; this card points operators at the CLI gate. */
export function EvalPlaceholder({ className }: { className?: string }) {
  return (
    <Card
      variant='panel'
      role='region'
      aria-label='Evaluation'
      className={cn(className)}
    >
      <CardHead
        title='Evaluation'
        description='Regression gate'
      />
      <p className='mt-3 text-sm text-mute'>
        Live eval history is not in the UI yet. Run{' '}
        <code className='rounded-md bg-shell px-1.5 py-0.5 text-ink'>make eval</code> locally, then
        pin a baseline when the report is clean.
      </p>
      <p className='mt-3 text-sm'>
        <Link
          href='/admin/documents'
          className='font-semibold text-pri underline-offset-2 hover:underline'
        >
          Fix the knowledge base
        </Link>{' '}
        when gaps or failures show up above.
      </p>
    </Card>
  );
}
