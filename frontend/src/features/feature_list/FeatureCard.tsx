import { useEffect, useRef, useState } from 'react';
import type { FeatureItem } from '../../lib/types';
import { relativeTime } from '../../lib/time';
import { useTweenNumber } from '../../lib/useTweenNumber';
import { useVote } from './useVote';

export function FeatureCard({ item }: { item: FeatureItem }) {
  const vote = useVote();
  const disabled = item.has_voted || vote.isPending;
  const tweened = useTweenNumber(item.vote_count, 600);
  const [burst, setBurst] = useState(false);
  const lastVotedRef = useRef(item.has_voted);

  useEffect(() => {
    if (item.has_voted && !lastVotedRef.current) {
      setBurst(true);
      const t = setTimeout(() => setBurst(false), 700);
      return () => clearTimeout(t);
    }
    lastVotedRef.current = item.has_voted;
    return;
  }, [item.has_voted]);

  return (
    <article
      role="listitem"
      className={
        'group relative animate-card-rise rounded-2xl ' +
        (burst ? 'animate-glow-pulse' : '')
      }
    >
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -inset-px rounded-2xl bg-gradient-to-br from-cyan-400/0 via-violet-500/0 to-blue-500/0 opacity-0 blur-md transition-opacity duration-500 group-hover:from-cyan-400/30 group-hover:via-violet-500/20 group-hover:to-blue-500/30 group-hover:opacity-100"
      />
      <div
        className={
          'relative overflow-hidden rounded-2xl border border-white/[0.08] glass p-5 shadow-elev-1 ' +
          'transition-all duration-500 ease-out-expo ' +
          'group-hover:-translate-y-1 group-hover:border-white/[0.14] group-hover:shadow-elev-3'
        }
      >
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 -top-px h-px bg-gradient-to-r from-transparent via-white/30 to-transparent opacity-0 transition-opacity duration-500 group-hover:opacity-100"
        />

        <h3 className="font-display text-lg font-semibold leading-snug text-white">
          {item.title}
        </h3>
        <p className="mt-1.5 line-clamp-2 text-sm text-white/65">
          {item.description}
        </p>

        <div className="mt-5 flex items-center justify-between gap-3 text-sm text-white/55">
          <span className="flex items-center gap-2 min-w-0">
            <span className="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-gradient-brand text-[10px] font-semibold uppercase text-bg shadow-glow-soft">
              {item.author.name.slice(0, 1)}
            </span>
            <span className="truncate">
              <span className="text-white/70">{item.author.name}</span>
              <span className="mx-1 text-white/30">·</span>
              <span>{relativeTime(item.created_at)}</span>
            </span>
          </span>
          <VoteButton
            voted={item.has_voted}
            count={tweened}
            disabled={disabled}
            pending={vote.isPending}
            onClick={() => vote.mutate(item.id)}
            title={item.title}
          />
        </div>
      </div>
    </article>
  );
}

function VoteButton({
  voted,
  count,
  disabled,
  pending,
  onClick,
  title,
}: {
  voted: boolean;
  count: number;
  disabled: boolean;
  pending: boolean;
  onClick: () => void;
  title: string;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      aria-pressed={voted}
      aria-label={`${voted ? 'Voted' : 'Vote'} for ${title}, currently ${count} votes`}
      className={
        'focus-ring group/vote relative inline-flex items-center gap-1.5 overflow-hidden rounded-full px-3.5 py-1.5 text-sm font-semibold transition-all duration-300 ease-out-expo ' +
        (voted
          ? 'text-white'
          : 'border border-white/[0.10] bg-white/[0.04] text-white/85 hover:-translate-y-px hover:border-emerald-400/40 hover:bg-emerald-500/10 hover:text-emerald-200 hover:shadow-glow-success active:translate-y-0') +
        ' disabled:cursor-not-allowed disabled:opacity-70 disabled:hover:translate-y-0'
      }
    >
      {voted ? (
        <span
          aria-hidden="true"
          className="absolute inset-0 -z-0 bg-gradient-success animate-vote-burst"
        />
      ) : null}
      <span
        aria-hidden="true"
        className={
          'relative z-10 inline-flex items-center transition-transform duration-300 group-hover/vote:scale-110 ' +
          (voted ? 'text-white drop-shadow-[0_0_8px_rgba(255,255,255,0.6)]' : '')
        }
      >
        <svg viewBox="0 0 24 24" className="h-3.5 w-3.5" fill="currentColor" aria-hidden="true">
          <path d="M12 4 L20 14 H15 V20 H9 V14 H4 Z" />
        </svg>
      </span>
      <span
        className={
          'relative z-10 tabular-nums transition-transform duration-300 ' +
          (pending ? 'animate-vote-count-pop' : '')
        }
      >
        {count}
      </span>
    </button>
  );
}
