import Image from 'next/image';

import { cn } from '@/lib/utils';

const SIZES = {
  sm: { px: 32, className: 'size-8' },
  md: { px: 40, className: 'size-10' },
  lg: { px: 48, className: 'size-12' },
} as const;

type BrandLogoProps = {
  size?: keyof typeof SIZES;
  className?: string;
  /** Show the wordmark next to the mark. */
  withWordmark?: boolean;
  wordmarkClassName?: string;
};

export function BrandLogo({
  size = 'sm',
  className,
  withWordmark = false,
  wordmarkClassName,
}: BrandLogoProps) {
  const { px, className: sizeClass } = SIZES[size];

  return (
    <span
      className={cn(
        'inline-flex items-center gap-2.5 font-heading text-[19px] font-bold text-ink',
        className,
      )}
    >
      <Image
        src='/logo.png'
        alt={withWordmark ? '' : 'RagDesk'}
        width={px}
        height={px}
        priority
        className={cn(sizeClass, 'shrink-0 rounded-[10px]')}
      />
      {withWordmark ? <span className={wordmarkClassName}>RagDesk</span> : null}
    </span>
  );
}
