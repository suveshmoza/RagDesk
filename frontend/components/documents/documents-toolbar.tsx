'use client';

export const DOCUMENT_FILTERS = ['all', 'ready', 'working', 'failed'] as const;
export type DocumentFilter = (typeof DOCUMENT_FILTERS)[number];

const FILTER_LABEL: Record<DocumentFilter, string> = {
  all: 'All',
  ready: 'Ready',
  working: 'Working',
  failed: 'Failed',
};

export function DocumentsToolbar({
  filter,
  onFilterChange,
  counts,
}: {
  filter: DocumentFilter;
  onFilterChange: (filter: DocumentFilter) => void;
  counts: Record<DocumentFilter, number | null>;
}) {
  function onKeyDown(event: React.KeyboardEvent<HTMLDivElement>) {
    const delta = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key];
    if (!delta) return;
    event.preventDefault();
    const index = DOCUMENT_FILTERS.indexOf(filter);
    const next = DOCUMENT_FILTERS.at((index + delta) % DOCUMENT_FILTERS.length);
    if (!next) return;
    onFilterChange(next);
    requestAnimationFrame(() => document.getElementById(`document-filter-${next}`)?.focus());
  }

  return (
    <div className='flex px-5 py-4'>
      <div
        role='radiogroup'
        aria-label='Filter by status'
        onKeyDown={onKeyDown}
        className='inline-flex max-w-full gap-0.5 overflow-x-auto rounded-full bg-shell p-0.75 [scrollbar-width:none]'
      >
        {DOCUMENT_FILTERS.map((id) => {
          const selected = filter === id;
          const count = counts[id];
          return (
            <button
              key={id}
              id={`document-filter-${id}`}
              type='button'
              role='radio'
              aria-checked={selected}
              tabIndex={selected ? 0 : -1}
              onClick={() => onFilterChange(id)}
              className='group inline-flex shrink-0 gap-1.5 rounded-full px-3.5 py-1.5 focus-visible:-outline-offset-2 max-narrow:px-3 font-medium text-mute transition-colors hover:text-ink aria-checked:bg-surf aria-checked:text-ink aria-checked:shadow-segment'
            >
              {FILTER_LABEL[id]}
              {count === null ? null : (
                <span className='group-aria-checked:font-semibold group-aria-checked:text-pri'>
                  {count}
                </span>
              )}
            </button>
          );
        })}
      </div>
    </div>
  );
}
