export function PageHeader({
  title,
  description,
  meta,
}: {
  title: string;
  description: string;
  meta?: React.ReactNode;
}) {
  return (
    <div className='flex flex-wrap items-end justify-between gap-4 px-1.5 pt-1.5 pb-4'>
      <div>
        <h1 className='text-display font-bold'>{title}</h1>
        <p className='mt-1.5 max-w-[60ch] text-mute'>{description}</p>
      </div>
      {meta ? <div className='text-right text-meta text-mute max-nav:text-left'>{meta}</div> : null}
    </div>
  );
}
