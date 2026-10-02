import { SparkleIcon } from 'lucide-react';

import { Orb } from '@/components/orb';

const STARTERS = [
  { label: 'Overview', question: 'Summarize all the documents.' },
  { label: 'Test a gap', question: 'What do you know?' },
] as const;

export function ChatEmpty({ onAsk }: { onAsk: (question: string) => void }) {
  return (
    <div className='flex min-h-[calc(100dvh-330px)] flex-col items-center justify-center px-1.5 py-4 text-center max-chat:min-h-0 max-chat:py-6'>
      <Orb icon={SparkleIcon} />
      <h1 className='mt-5.5 mb-2 text-display font-bold'>Ask your documents</h1>
      <p className='mb-7 max-w-[48ch] text-mute'>
        Answers come from the files you’ve uploaded, with sources. If the answer isn’t in them,
        RagDesk says so instead of guessing.
      </p>
      <div className='grid w-full max-w-150 grid-cols-2 gap-2.5 max-chat:grid-cols-1'>
        {STARTERS.map((starter) => (
          <button
            key={starter.question}
            type='button'
            onClick={() => onAsk(starter.question)}
            className='flex flex-col gap-1.5 rounded-[18px] bg-surf px-4 py-3.5 text-left shadow-starter transition-[translate] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] fine-hover:hover:-translate-y-0.5'
          >
            <small className='text-xs font-semibold text-pri'>{starter.label}</small>
            <span className='font-medium'>{starter.question}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
