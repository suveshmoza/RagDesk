import type { Metadata } from 'next';
import { Geist, Newsreader } from 'next/font/google';

import { AppShell } from '@/components/AppShell';
import { TooltipProvider } from '@/components/ui/tooltip';
import { QueryProvider } from '@/lib/query/provider';
import { cn } from '@/lib/utils';

// oxlint-disable-next-line no-unassigned-import
import './globals.css';

const display = Newsreader({
  variable: '--font-display',
  subsets: ['latin'],
  style: ['normal', 'italic'],
});

const geist = Geist({ subsets: ['latin'], variable: '--font-sans' });

export const metadata: Metadata = {
  title: 'RagDesk',
  description:
    'A self-hostable RAG support bot with grounded citations and a built-in eval harness.',
};

export default function RootLayout({ children }: LayoutProps<'/'>) {
  return (
    <html
      lang='en'
      className={cn('h-full', display.variable, 'font-sans', geist.variable)}
    >
      <body className='min-h-full antialiased'>
        <TooltipProvider>
          <QueryProvider>
            <AppShell>{children}</AppShell>
          </QueryProvider>
        </TooltipProvider>
      </body>
    </html>
  );
}
