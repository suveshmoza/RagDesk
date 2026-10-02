import type { VariantProps } from 'class-variance-authority';
import {
  CheckIcon,
  CircleAlertIcon,
  CircleMinusIcon,
  ClockIcon,
  FileIcon,
  LoaderCircleIcon,
  type LucideIcon,
} from 'lucide-react';

import { Badge, type badgeVariants } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

type Tone = NonNullable<VariantProps<typeof badgeVariants>['variant']>;

const STATUS: Record<string, { tone: Tone; label: string; icon: LucideIcon; spin?: boolean }> = {
  pending: { tone: 'idle', label: 'Queued', icon: ClockIcon },
  indexing: { tone: 'info', label: 'Indexing', icon: LoaderCircleIcon, spin: true },
  ready: { tone: 'ok', label: 'Ready', icon: CheckIcon },
  failed: { tone: 'bad', label: 'Failed', icon: CircleAlertIcon },
  deleting: { tone: 'idle', label: 'Removing', icon: CircleMinusIcon },
};

export function StatusPill({ status }: { status: string }) {
  const {
    tone,
    label,
    icon: Icon,
    spin,
  } = STATUS[status] ?? {
    tone: 'idle',
    label: status,
    icon: CircleMinusIcon,
  };
  return (
    <Badge variant={tone}>
      <Icon
        aria-hidden
        className={cn(spin && 'animate-spin')}
      />
      {label}
    </Badge>
  );
}

export function TypeBadge({ sourceType }: { sourceType: string }) {
  const seed = sourceType === 'seed';
  return (
    <Badge variant={seed ? 'idle' : 'warn'}>
      <FileIcon aria-hidden />
      {seed ? 'Sample' : 'File'}
    </Badge>
  );
}

export function FileTile() {
  return (
    <span
      aria-hidden
      className='grid size-9.5 shrink-0 place-items-center rounded-xl bg-pri-soft text-pri'
    >
      <FileIcon
        strokeWidth={1.7}
        className='size-4.5'
      />
    </span>
  );
}
