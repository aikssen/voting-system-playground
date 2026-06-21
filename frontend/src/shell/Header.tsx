import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../lib/authContext';

export function Header() {
  const { user, status, signOut } = useAuth();
  const nav = useNavigate();

  return (
    <header className="sticky top-0 z-30 border-b border-white/[0.06] bg-bg/60 backdrop-blur-xl backdrop-saturate-150">
      <div className="pointer-events-none absolute inset-x-0 -bottom-px h-px bg-gradient-to-r from-transparent via-white/10 to-transparent" />
      <div className="relative mx-auto flex max-w-5xl items-center justify-between px-4 py-3">
        <Link to="/" className="group flex items-center gap-2.5 font-display text-lg font-semibold">
          <span className="relative inline-flex h-7 w-7 items-center justify-center rounded-lg bg-gradient-brand shadow-glow-soft transition-transform duration-300 group-hover:scale-105">
            <span className="absolute inset-0 rounded-lg bg-gradient-brand opacity-60 blur-md transition-opacity duration-300 group-hover:opacity-90" />
            <svg viewBox="0 0 24 24" className="relative h-4 w-4 text-bg" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M5 12 L10 17 L19 7" />
            </svg>
          </span>
          <span className="text-gradient-static">SoundFlow</span>
        </Link>
        {status === 'authed' && user ? (
          <div className="flex items-center gap-3 text-sm">
            <span className="hidden text-white/60 sm:inline">{user.name}</span>
            <button
              type="button"
              onClick={() => {
                signOut();
                nav('/login');
              }}
              className="focus-ring group relative inline-flex items-center gap-1.5 overflow-hidden rounded-full border border-white/10 bg-white/[0.03] px-3.5 py-1.5 text-sm text-white/80 transition-all duration-200 hover:-translate-y-px hover:border-white/20 hover:bg-white/[0.06] hover:text-white hover:shadow-elev-1 active:translate-y-0"
            >
              <span className="relative z-10">Log out</span>
            </button>
          </div>
        ) : null}
      </div>
    </header>
  );
}
