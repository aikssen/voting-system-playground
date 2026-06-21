import { useState } from 'react';

export function Hero({ onOpenSubmit }: { onOpenSubmit: () => void }) {
  const [expanded, setExpanded] = useState(false);
  return (
    <section className="relative overflow-hidden border-b border-white/[0.06]">
      <div
        aria-hidden="true"
        className="blob h-[420px] w-[420px] -left-32 -top-24 bg-cyan-500/40 animate-float-blob"
      />
      <div
        aria-hidden="true"
        className="blob h-[360px] w-[360px] right-[-6rem] top-[-4rem] bg-violet-500/40 animate-float-blob"
        style={{ animationDelay: '-6s' }}
      />
      <div
        aria-hidden="true"
        className="blob h-[300px] w-[300px] left-1/3 top-32 bg-emerald-500/30 animate-float-blob"
        style={{ animationDelay: '-12s' }}
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[linear-gradient(180deg,rgba(9,9,11,0)_0%,rgba(9,9,11,0.6)_100%)]"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 opacity-[0.18] [background-image:radial-gradient(rgba(255,255,255,0.6)_1px,transparent_1px)] [background-size:18px_18px]"
      />

      <div className="relative mx-auto max-w-5xl px-4 py-16 sm:py-24">
        <span className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.04] px-3 py-1 text-xs text-white/70 backdrop-blur-md animate-fade-in">
          <span className="inline-block h-1.5 w-1.5 rounded-full bg-emerald-400 shadow-[0_0_12px_2px_rgba(34,197,94,0.6)]" />
          Live · community-driven roadmap
        </span>
        <h1 className="mt-5 font-display text-4xl font-semibold leading-[1.05] tracking-tight sm:text-5xl md:text-6xl animate-fade-up">
          <span className="block text-white">Shape the</span>
          <span className="block text-gradient bg-gradient-animated">Future of SoundFlow</span>
        </h1>
        <p className="mt-5 max-w-2xl text-base text-white/65 sm:text-lg animate-fade-up" style={{ animationDelay: '60ms' }}>
          Help us decide which features we build next. Submit your own ideas, vote on what matters, and watch the community shape the product in real time.
        </p>
        <div className="mt-8 flex flex-wrap items-center gap-3 animate-fade-up" style={{ animationDelay: '120ms' }}>
          <button
            type="button"
            onClick={() => {
              setExpanded((v) => !v);
              onOpenSubmit();
            }}
            className="btn-shine focus-ring relative inline-flex items-center gap-2 overflow-hidden rounded-full px-5 py-2.5 text-sm font-semibold text-bg"
          >
            <span className="relative z-10 flex items-center gap-2">
              {expanded ? 'Close' : 'Submit Feature Request'}
              <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M5 12h14M13 5l7 7-7 7" />
              </svg>
            </span>
          </button>
          <span className="text-xs text-white/40">No signup required to browse</span>
        </div>
      </div>
    </section>
  );
}
