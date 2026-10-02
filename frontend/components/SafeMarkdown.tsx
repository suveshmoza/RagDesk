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
  a: ({ href, children }) =>
    href?.startsWith('#source-') ? (
      <a
        href={href}
        className='relative mx-0.5 inline-grid min-w-4.5 place-items-center rounded-md bg-pri-soft px-1 after:absolute after:-inset-1.5 after:content-[""] align-[0.1em] text-[11px] leading-4.5 font-bold text-pri'
      >
        <span className='sr-only'>Source </span>
        {children}
      </a>
    ) : (
      <a
        href={href}
        rel='noopener noreferrer'
        target='_blank'
        className='font-medium text-pri underline underline-offset-2'
      >
        {children}
      </a>
    ),
};

/**
 * Renders model Markdown with a strict sanitize allowlist — never raw HTML.
 * Links to `#source-…` render as numbered citation markers.
 */
export function SafeMarkdown({ content }: { content: string }) {
  return (
    <div className='text-ink [&_:is(h1,h2,h3,h4)]:font-heading [&_:is(h1,h2,h3,h4)]:font-semibold [&_:is(ul,ol)]:pl-5 [&_blockquote]:border-l-2 [&_blockquote]:border-line [&_blockquote]:pl-3 [&_blockquote]:text-mute [&_code]:rounded-md [&_code]:bg-hover [&_code]:px-1 [&_code]:text-[0.9em] [&_li+li]:mt-1 [&_li>:is(ul,ol)]:mt-1 [&_ol]:list-decimal [&_pre]:overflow-x-auto [&_pre]:rounded-xl [&_pre]:bg-surf [&_pre]:p-3 [&_pre]:text-[13px] [&_pre_code]:bg-transparent [&_pre_code]:p-0 [&_strong]:font-semibold [&_ul]:list-disc [&>*+*]:mt-3'>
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
