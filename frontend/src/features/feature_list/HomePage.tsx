import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useAuth } from '../../lib/authContext';
import { useFeatureList } from './useFeatureList';
import { Hero } from './Hero';
import { SearchBar } from './SearchBar';
import { SortTabs } from './SortTabs';
import { FeatureCard } from './FeatureCard';
import { SubmitForm } from '../submit/SubmitForm';
import type { SortMode } from '../../lib/types';

const VALID_SORTS: SortMode[] = ['trending', 'most_voted', 'newest'];

function parseSort(s: string | null): SortMode {
  if (s && (VALID_SORTS as string[]).includes(s)) return s as SortMode;
  return 'trending';
}

function parsePage(s: string | null): number {
  const n = Number(s);
  if (!Number.isFinite(n) || n < 1) return 1;
  return Math.floor(n);
}

export function HomePage() {
  const { status } = useAuth();
  const [search, setSearch] = useSearchParams();
  const q = search.get('q') ?? '';
  const sort = parseSort(search.get('sort'));
  const page = parsePage(search.get('page'));
  const [submitOpen, setSubmitOpen] = useState(false);
  const { data, isLoading, isError, error, refetch } = useFeatureList({ q, sort, page });

  useEffect(() => {
    if (status !== 'authed') setSubmitOpen(false);
  }, [status]);

  function update(next: Partial<{ q: string; sort: SortMode; page: number }>) {
    const p = new URLSearchParams(search);
    if (next.q !== undefined) {
      if (next.q) p.set('q', next.q);
      else p.delete('q');
    }
    if (next.sort) p.set('sort', next.sort);
    else p.delete('sort');
    if (next.page !== undefined) {
      if (next.page > 1) p.set('page', String(next.page));
      else p.delete('page');
    }
    setSearch(p, { replace: true });
  }

  const total = data?.total ?? 0;
  const items = data?.items ?? [];
  const isFirstLoad = isLoading && !data;

  return (
    <main>
      <Hero onOpenSubmit={() => setSubmitOpen(true)} />

      <div className="mx-auto max-w-5xl space-y-6 px-4 py-8">
        <div className="space-y-3">
          <SearchBar
            value={q}
            onChange={(v) => update({ q: v, page: 1 })}
          />
          <SortTabs
            value={sort}
            onChange={(m) => update({ sort: m, page: 1 })}
          />
        </div>

        {submitOpen ? (
          <SubmitForm
            open={submitOpen}
            onClose={() => setSubmitOpen(false)}
            onCreated={() => {
              update({ q: '', sort: 'newest', page: 1 });
              setSubmitOpen(false);
            }}
          />
        ) : null}

        {isFirstLoad ? (
          <SkeletonList />
        ) : isError ? (
          <ErrorState message={String((error as Error)?.message ?? 'Failed to load')} onRetry={() => refetch()} />
        ) : items.length === 0 ? (
          total === 0 ? (
            <EmptyState
              title="Be the first to suggest a feature."
              hint="Tap Submit Feature Request to add the first idea."
              onCTA={() => setSubmitOpen(true)}
              ctaLabel="Submit Feature Request"
            />
          ) : (
            <EmptyState
              title="No requests match your search."
              hint="Try a different query or clear the search."
              onCTA={() => update({ q: '' })}
              ctaLabel="Clear search"
            />
          )
        ) : (
          <>
            <ul role="list" className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              {items.map((it) => (
                <li key={it.id}>
                  <FeatureCard item={it} />
                </li>
              ))}
            </ul>
            {data && data.total > data.limit ? (
              <Pagination
                page={page}
                limit={data.limit}
                total={data.total}
                onChange={(p) => update({ page: p })}
              />
            ) : null}
          </>
        )}
      </div>
    </main>
  );
}

function SkeletonList() {
  return (
    <ul role="list" className="grid grid-cols-1 gap-4 sm:grid-cols-2" aria-busy="true">
      {Array.from({ length: 3 }).map((_, i) => (
        <li
          key={i}
          className="relative h-40 overflow-hidden rounded-2xl border border-white/[0.06] bg-white/[0.02]"
        >
          <div className="absolute inset-0 -translate-x-full animate-[shimmer-sweep_1.6s_infinite] bg-shimmer" />
        </li>
      ))}
    </ul>
  );
}

function ErrorState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div className="relative overflow-hidden rounded-2xl border border-red-500/20 bg-red-500/[0.04] p-6 text-center backdrop-blur-md">
      <p className="text-sm text-red-200">We couldn't load the feed. {message}</p>
      <button
        type="button"
        onClick={onRetry}
        className="focus-ring mt-4 inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-4 py-2 text-sm text-white/85 transition-all duration-200 hover:-translate-y-px hover:border-white/20 hover:bg-white/[0.08] hover:text-white active:translate-y-0"
      >
        Retry
      </button>
    </div>
  );
}

function EmptyState({ title, hint, onCTA, ctaLabel }: { title: string; hint: string; onCTA: () => void; ctaLabel: string }) {
  return (
    <div className="relative overflow-hidden rounded-2xl border border-white/[0.08] glass-strong p-10 text-center shadow-elev-1">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-gradient-to-br from-cyan-500/10 via-transparent to-violet-500/10"
      />
      <div className="relative">
        <h2 className="font-display text-lg font-semibold text-white">{title}</h2>
        <p className="mt-1 text-sm text-white/60">{hint}</p>
        <button
          type="button"
          onClick={onCTA}
          className="btn-shine focus-ring relative mt-5 inline-flex items-center gap-2 overflow-hidden rounded-full px-5 py-2.5 text-sm font-semibold text-bg"
        >
          <span className="relative z-10 flex items-center gap-2">
            {ctaLabel}
            <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M5 12h14M13 5l7 7-7 7" />
            </svg>
          </span>
        </button>
      </div>
    </div>
  );
}

function Pagination({ page, limit, total, onChange }: { page: number; limit: number; total: number; onChange: (p: number) => void }) {
  const lastPage = Math.max(1, Math.ceil(total / limit));
  return (
    <nav aria-label="Pagination" className="flex items-center justify-between rounded-2xl border border-white/[0.06] bg-white/[0.02] px-4 py-3 text-sm backdrop-blur-md">
      <span className="text-white/55">Page {page} of {lastPage}</span>
      <div className="flex gap-2">
        <button
          type="button"
          onClick={() => onChange(Math.max(1, page - 1))}
          disabled={page <= 1}
          className="focus-ring rounded-full border border-white/[0.10] bg-white/[0.03] px-4 py-1.5 text-white/80 transition-all duration-200 hover:-translate-y-px hover:border-white/20 hover:bg-white/[0.06] hover:text-white disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:translate-y-0"
        >
          Previous
        </button>
        <button
          type="button"
          onClick={() => onChange(Math.min(lastPage, page + 1))}
          disabled={page >= lastPage}
          className="focus-ring rounded-full border border-white/[0.10] bg-white/[0.03] px-4 py-1.5 text-white/80 transition-all duration-200 hover:-translate-y-px hover:border-white/20 hover:bg-white/[0.06] hover:text-white disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:translate-y-0"
        >
          Next
        </button>
      </div>
    </nav>
  );
}
