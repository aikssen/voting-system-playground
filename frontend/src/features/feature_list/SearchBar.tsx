import { useEffect, useState } from 'react';

export function SearchBar({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const [local, setLocal] = useState(value);

  useEffect(() => {
    setLocal(value);
  }, [value]);

  useEffect(() => {
    const id = setTimeout(() => {
      if (local !== value) onChange(local);
    }, 250);
    return () => clearTimeout(id);
  }, [local, value, onChange]);

  return (
    <div className="group relative">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -inset-px rounded-2xl bg-gradient-to-r from-cyan-500/0 via-cyan-500/0 to-violet-500/0 opacity-0 blur-md transition-opacity duration-300 group-focus-within:from-cyan-500/40 group-focus-within:to-violet-500/40 group-focus-within:opacity-100"
      />
      <div className="relative overflow-hidden rounded-2xl border border-white/[0.08] bg-white/[0.04] shadow-elev-1 backdrop-blur-xl transition-all duration-300 focus-within:border-cyan-400/40 focus-within:bg-white/[0.06] focus-within:shadow-glow">
        <span className="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-4 text-white/40 transition-colors duration-200 group-focus-within:text-cyan-300">
          <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <path d="m20 20-3.5-3.5" />
          </svg>
        </span>
        <input
          type="search"
          value={local}
          onChange={(e) => setLocal(e.target.value)}
          placeholder="Search feature requests…"
          aria-label="Search feature requests"
          maxLength={100}
          className="w-full bg-transparent py-3 pl-11 pr-4 text-sm text-white outline-none placeholder:text-white/40"
        />
      </div>
    </div>
  );
}
