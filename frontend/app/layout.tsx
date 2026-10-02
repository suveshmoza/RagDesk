import type { Metadata } from 'next';
import { Bricolage_Grotesque, Figtree } from 'next/font/google';

import { AppShell } from '@/components/AppShell';
import { ThemeProvider } from '@/components/theme-provider';
import { Toaster } from '@/components/ui/toast';
import { TooltipProvider } from '@/components/ui/tooltip';
import { QueryProvider } from '@/lib/query/provider';
import { cn } from '@/lib/utils';

// oxlint-disable-next-line no-unassigned-import
import './globals.css';

const figtree = Figtree({
  variable: '--font-figtree',
  subsets: ['latin'],
  weight: ['400', '500', '600'],
});

const bricolage = Bricolage_Grotesque({
  variable: '--font-bricolage',
  subsets: ['latin'],
  axes: ['opsz'],
});

export const metadata: Metadata = {
  title: 'RagDesk',
  description:
    'A self-hostable RAG support bot with grounded citations and a built-in eval harness.',
};

export default function RootLayout({ children }: LayoutProps<'/'>) {
  return (
    <html
      lang='en'
      className={cn('h-full', figtree.variable, bricolage.variable)}
      suppressHydrationWarning
    >
      <body className='min-h-full'>
        <ThemeProvider>
          <TooltipProvider>
            <QueryProvider>
              <Toaster>
                <AppShell>{children}</AppShell>
              </Toaster>
            </QueryProvider>
          </TooltipProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
