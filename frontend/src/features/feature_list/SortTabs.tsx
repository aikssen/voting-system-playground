import type { SortMode } from '../../lib/types';

const TABS: Array<{ key: SortMode; label: string }> = [
  { key: 'trending', label: 'Trending' },
  { key: 'most_voted', label: 'Most Voted' },
  { key: 'newest', label: 'Newest' },
];

export function SortTabs({ value, onChange }: { value: SortMode; onChange: (m: SortMode) => void }) {
  return (
    <div role="tablist" aria-label="Sort" className="relative inline-flex items-center gap-1 rounded-full border border-white/[0.08] bg-white/[0.03] p-1 backdrop-blur-xl shadow-elev-1">
      {TABS.map((t) => {
        const active = t.key === value;
        return (
          <button
            key={t.key}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(t.key)}
            className={
              'focus-ring relative inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-sm font-medium transition-all duration-300 ease-out-expo ' +
              (active
                ? 'text-bg'
                : 'text-white/65 hover:text-white hover:bg-white/[0.04]')
            }
          >
            {active ? (
              <span
                aria-hidden="true"
                className="absolute inset-0 -z-0 rounded-full bg-gradient-brand shadow-glow"
              />
            ) : null}
            <span className="relative z-10">{t.label}</span>
          </button>
        );
      })}
    </div>
  );
}
