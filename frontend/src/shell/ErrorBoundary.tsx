import { Component } from 'react';
import type { ErrorInfo, ReactNode } from 'react';

type Props = { children: ReactNode };
type State = { error: Error | null };

export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null };

  static getDerivedStateFromError(error: Error): State {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('ErrorBoundary caught', error, info);
  }

  render() {
    if (this.state.error) {
      return (
        <div className="relative flex min-h-screen flex-col items-center justify-center px-4 text-center">
          <div aria-hidden="true" className="blob h-[420px] w-[420px] top-0 left-1/2 -translate-x-1/2 bg-red-500/20 animate-float-blob" />
          <p className="font-display text-sm uppercase tracking-[0.4em] text-white/40">Error</p>
          <h1 className="mt-3 font-display text-3xl font-semibold sm:text-4xl">
            <span className="text-gradient-static">Something went wrong</span>
          </h1>
          <p className="mt-3 max-w-md text-white/60">
            The app hit an unexpected error. Reloading usually clears it.
          </p>
          <button
            type="button"
            onClick={() => window.location.reload()}
            className="btn-shine focus-ring relative mt-7 inline-flex items-center gap-2 overflow-hidden rounded-full px-5 py-2.5 text-sm font-semibold text-bg"
          >
            <span className="relative z-10">Reload</span>
          </button>
        </div>
      );
    }
    return this.props.children;
  }
}
