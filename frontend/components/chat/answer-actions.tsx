'use client';

import { CopyIcon, ThumbsDownIcon, ThumbsUpIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { toast } from '@/components/ui/toast';
import { ApiError } from '@/lib/api';
import { useSubmitFeedback } from '@/lib/query/feedback';

const ACTION =
  'size-8 rounded-[10px] text-mute hover:bg-hover hover:text-ink aria-pressed:bg-pri-soft aria-pressed:text-pri';

type Rating = 1 | -1;

export function AnswerActions({
  queryId,
  copyText,
  allowFeedback = true,
}: {
  /** Feedback is only offered once the server has assigned a query id. */
  queryId: string | null;
  copyText: string;
  /** Embed widget hides thumbs until public feedback exists. */
  allowFeedback?: boolean;
}) {
  const submit = useSubmitFeedback();
  const [rating, setRating] = useState<Rating | null>(null);

  function rate(next: Rating) {
    // The API can change a rating but not clear one, so the pressed button stays pressed.
    if (!queryId || rating === next) return;
    const previous = rating;
    setRating(next);
    submit.mutate(
      { queryId, rating: next },
      {
        onSuccess: () => toast.add({ title: 'Thanks. Feedback shows up on the dashboard.' }),
        onError: (err) => {
          setRating(previous);
          toast.add({
            title: 'Couldn’t save feedback',
            description: err instanceof ApiError ? err.message : 'Try again.',
            type: 'error',
          });
        },
      },
    );
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(copyText);
      toast.add({ title: 'Copied' });
    } catch {
      toast.add({ title: 'Couldn’t copy to the clipboard', type: 'error' });
    }
  }

  return (
    <div className='mt-2.5 flex gap-0.5'>
      {allowFeedback && queryId ? (
        <>
          <Button
            type='button'
            variant='ghost'
            size='icon'
            aria-label='Good answer'
            title='Good answer'
            aria-pressed={rating === 1}
            className={ACTION}
            onClick={() => rate(1)}
          >
            <ThumbsUpIcon strokeWidth={1.7} />
          </Button>
          <Button
            type='button'
            variant='ghost'
            size='icon'
            aria-label='Bad answer'
            title='Bad answer'
            aria-pressed={rating === -1}
            className={ACTION}
            onClick={() => rate(-1)}
          >
            <ThumbsDownIcon strokeWidth={1.7} />
          </Button>
        </>
      ) : null}
      {copyText ? (
        <Button
          type='button'
          variant='ghost'
          size='icon'
          aria-label='Copy answer'
          title='Copy answer'
          className={ACTION}
          onClick={() => void copy()}
        >
          <CopyIcon strokeWidth={1.7} />
        </Button>
      ) : null}
    </div>
  );
}
