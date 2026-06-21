import { Link } from 'react-router-dom';
import { useAuth } from '../lib/authContext';

export function NotFound() {
  const { status } = useAuth();
  const homePath = status === 'authed' ? '/' : '/login';
  return (
    <div className="relative flex min-h-[60vh] flex-col items-center justify-center px-4 text-center">
      <div aria-hidden="true" className="blob h-[360px] w-[360px] -top-20 left-1/2 -translate-x-1/2 bg-violet-500/30 animate-float-blob" />
      <p className="font-display text-sm uppercase tracking-[0.4em] text-white/40">404</p>
      <h1 className="mt-3 font-display text-3xl font-semibold sm:text-4xl">
        <span className="text-gradient-static">We can't find that page</span>
      </h1>
      <p className="mt-3 max-w-md text-white/60">
        The link may be broken or the page may have moved.
      </p>
      <Link
        to={homePath}
        className="btn-shine focus-ring relative mt-7 inline-flex items-center gap-2 overflow-hidden rounded-full px-5 py-2.5 text-sm font-semibold text-bg"
      >
        <span className="relative z-10 flex items-center gap-2">
          {status === 'authed' ? 'Back to home' : 'Back to login'}
          <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M5 12h14M13 5l7 7-7 7" />
          </svg>
        </span>
      </Link>
    </div>
  );
}
