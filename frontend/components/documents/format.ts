import { ApiError } from '@/lib/api';

/** Statuses the worker has not finished with; the list polls while any are present. */
export function isWorkingStatus(status: string): boolean {
  return status === 'pending' || status === 'indexing' || status === 'deleting';
}

export function isIndexingStatus(status: string): boolean {
  return status === 'pending' || status === 'indexing';
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  const kb = bytes / 1024;
  if (kb < 1024) return `${kb.toFixed(1)} KB`;
  return `${(kb / 1024).toFixed(1)} MB`;
}

export function relativeTime(iso: string, now = Date.now()): string {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return '—';
  const sec = Math.max(0, (now - then) / 1000);
  if (sec < 60) return 'Just now';
  if (sec < 3600) return `${Math.floor(sec / 60)} min ago`;
  if (sec < 86_400) return `${Math.floor(sec / 3600)} h ago`;
  return `${Math.floor(sec / 86_400)} d ago`;
}

export function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat(undefined, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(d);
}

/** Client-side check before upload; the server validates again. */
export function fileProblem(file: File): string | null {
  if (!/\.(md|txt)$/i.test(file.name)) return 'Only .md and .txt files are supported.';
  if (file.size === 0) return 'This file is empty.';
  return null;
}

export function uploadErrorText(err: unknown): string {
  if (!(err instanceof ApiError)) return 'Upload failed. Try again.';
  switch (err.status) {
    case 409:
      return 'This file is already in your knowledge base.';
    case 413:
      return 'This file is too large to upload.';
    case 415:
      return 'Only .md and .txt files are supported.';
    case 429:
      return 'Too many uploads. Wait a moment and try again.';
    default:
      return err.message || 'Upload failed. Try again.';
  }
}

export function errorText(err: unknown, fallback: string): string {
  return err instanceof ApiError ? err.message : fallback;
}
