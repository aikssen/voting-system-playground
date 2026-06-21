import { useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { ApiError, request } from '../../lib/api';
import { signupSchema } from '../../lib/validate';
import type { SignupValues } from '../../lib/validate';
import { useAuth } from '../../lib/authContext';
import type { AuthResponse } from '../../lib/types';

function safeNext(raw: string | null): string {
  if (!raw) return '/';
  if (!raw.startsWith('/') || raw.startsWith('//') || raw.includes('\\')) return '/';
  return raw;
}

export function SignupPage() {
  const { setSession } = useAuth();
  const nav = useNavigate();
  const [search] = useSearchParams();
  const [serverError, setServerError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SignupValues>({ resolver: zodResolver(signupSchema) });

  const onSubmit = handleSubmit(async (values) => {
    setServerError(null);
    try {
      const res = await request<AuthResponse>('/auth/signup', { method: 'POST', body: values });
      setSession(res.token, res.user);
      nav(safeNext(search.get('next')), { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409) {
          setServerError('That email is already in use.');
        } else if (err.status === 429) {
          setServerError('Too many attempts. Wait a moment and try again.');
        } else if (err.status === 400) {
          setServerError('Please check the form for errors.');
        } else {
          setServerError('Something went wrong. Try again.');
        }
      } else {
        setServerError('Something went wrong. Try again.');
      }
    }
  });

  return (
    <div className="relative flex min-h-[80vh] items-center justify-center px-4 py-12">
      <div aria-hidden="true" className="blob h-[420px] w-[420px] -left-40 top-0 bg-violet-500/30 animate-float-blob" />
      <div aria-hidden="true" className="blob h-[380px] w-[380px] right-[-8rem] bottom-0 bg-cyan-500/30 animate-float-blob" style={{ animationDelay: '-7s' }} />

      <form
        onSubmit={onSubmit}
        className="group/login relative w-full max-w-sm overflow-hidden rounded-3xl border border-white/[0.10] glass-strong p-7 shadow-elev-3 animate-fade-up"
      >
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -inset-px rounded-3xl bg-gradient-to-br from-violet-500/20 via-cyan-500/10 to-blue-500/20 opacity-70 blur-md"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 -top-px h-px bg-gradient-to-r from-transparent via-white/40 to-transparent"
        />

        <div className="relative">
          <div className="mb-6 flex items-center gap-2.5">
            <span className="relative inline-flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-brand shadow-glow-soft">
              <span className="absolute inset-0 rounded-xl bg-gradient-brand opacity-50 blur-md" />
              <svg viewBox="0 0 24 24" className="relative h-4 w-4 text-bg" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M5 12 L10 17 L19 7" />
              </svg>
            </span>
            <span className="font-display text-lg font-semibold text-gradient-static">SoundFlow</span>
          </div>

          <h1 className="font-display text-2xl font-semibold text-white">Create your account</h1>
          <p className="mt-1 text-sm text-white/60">Start shaping the future of SoundFlow.</p>

          <div className="mt-6 space-y-4">
            <Field label="Name" error={errors.name?.message}>
              <input
                type="text"
                autoComplete="name"
                {...register('name')}
                aria-invalid={Boolean(errors.name)}
                className="focus-ring w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3.5 py-2.5 text-sm text-white outline-none transition-all duration-200 placeholder:text-white/30 hover:border-white/15 focus:border-cyan-400/50 focus:bg-white/[0.05] focus:shadow-glow"
              />
            </Field>
            <Field label="Email" error={errors.email?.message}>
              <input
                type="email"
                autoComplete="email"
                {...register('email')}
                aria-invalid={Boolean(errors.email)}
                className="focus-ring w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3.5 py-2.5 text-sm text-white outline-none transition-all duration-200 placeholder:text-white/30 hover:border-white/15 focus:border-cyan-400/50 focus:bg-white/[0.05] focus:shadow-glow"
              />
            </Field>
            <Field label="Password" error={errors.password?.message} hint="4–72 characters, at least 1 special character (!@#$%^&*…)">
              <input
                type="password"
                autoComplete="new-password"
                {...register('password')}
                aria-invalid={Boolean(errors.password)}
                className="focus-ring w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3.5 py-2.5 text-sm text-white outline-none transition-all duration-200 placeholder:text-white/30 hover:border-white/15 focus:border-cyan-400/50 focus:bg-white/[0.05] focus:shadow-glow"
              />
            </Field>
            <Field label="Confirm password" error={errors.password_confirm?.message}>
              <input
                type="password"
                autoComplete="new-password"
                {...register('password_confirm')}
                aria-invalid={Boolean(errors.password_confirm)}
                className="focus-ring w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3.5 py-2.5 text-sm text-white outline-none transition-all duration-200 placeholder:text-white/30 hover:border-white/15 focus:border-cyan-400/50 focus:bg-white/[0.05] focus:shadow-glow"
              />
            </Field>
          </div>

          {serverError ? (
            <p role="alert" className="mt-4 text-sm text-red-300">{serverError}</p>
          ) : null}

          <button
            type="submit"
            disabled={isSubmitting}
            className="btn-shine focus-ring relative mt-6 inline-flex w-full items-center justify-center gap-2 overflow-hidden rounded-full px-5 py-2.5 text-sm font-semibold text-bg disabled:cursor-not-allowed disabled:opacity-50"
          >
            <span className="relative z-10 flex items-center gap-2">
              {isSubmitting ? 'Creating…' : 'Create account'}
              {!isSubmitting && (
                <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                  <path d="M5 12h14M13 5l7 7-7 7" />
                </svg>
              )}
            </span>
          </button>

          <p className="mt-5 text-center text-sm text-white/60">
            Already have an account?{' '}
            <Link to="/login" className="text-gradient-static font-medium transition-opacity hover:opacity-80">
              Log in
            </Link>
          </p>
        </div>
      </form>
    </div>
  );
}

function Field({ label, error, hint, children }: { label: string; error?: string; hint?: string; children: React.ReactNode }) {
  const id = label.toLowerCase().replace(/\s+/g, '-');
  return (
    <div>
      <label htmlFor={id} className="mb-1.5 block text-sm font-medium text-white/75">{label}</label>
      {children}
      {hint && !error ? (
        <p className="mt-1 text-xs text-white/40">{hint}</p>
      ) : null}
      {error ? (
        <p id={`${id}-err`} className="mt-1 text-xs text-red-300">{error}</p>
      ) : null}
    </div>
  );
}
