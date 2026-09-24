'use client';

import type { Components } from 'react-markdown';
import ReactMarkdown from 'react-markdown';
import rehypeSanitize, { defaultSchema } from 'rehype-sanitize';
import remarkGfm from 'remark-gfm';

const schema = {
  ...defaultSchema,
  tagNames: (defaultSchema.tagNames || []).filter(
    (t) => !['img', 'iframe', 'script', 'style', 'object', 'embed'].includes(t),
  ),
};

const components: Components = {
  a: ({ href, children }) => (
    <a
      href={href}
      rel='noopener noreferrer'
      target='_blank'
      className='text-signal-ink underline'
    >
      {children}
    </a>
  ),
};

/** Renders model Markdown with a strict sanitize allowlist — never raw HTML. */
export function SafeMarkdown({ content }: { content: string }) {
  return (
    <div className='prose prose-neutral max-w-none text-ink'>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        rehypePlugins={[[rehypeSanitize, schema]]}
        components={components}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
}
