import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { ApiError, request } from '../../lib/api';
import { useAuth } from '../../lib/authContext';
import { useToast } from '../../lib/toast';
import { featureSchema } from '../../lib/validate';
import type { FeatureValues } from '../../lib/validate';
import type { FeatureItem } from '../../lib/types';

export function SubmitForm({ open, onClose, onCreated }: { open: boolean; onClose: () => void; onCreated: (item: FeatureItem) => void }) {
  const { token } = useAuth();
  const { push } = useToast();
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting, isValid },
  } = useForm<FeatureValues>({
    resolver: zodResolver(featureSchema),
    mode: 'onBlur',
    defaultValues: { title: '', description: '' },
  });

  if (!open) return null;

  const onSubmit = handleSubmit(async (values) => {
    setServerError(null);
    try {
      const item = await request<FeatureItem>('/features', { method: 'POST', body: values, token });
      reset({ title: '', description: '' });
      onCreated(item);
      onClose();
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409) {
          setServerError('A similar request was created in the last 30 days.');
        } else if (err.status === 400) {
          setServerError('Please check the form for errors.');
        } else if (err.status === 401) {
          setServerError('Your session expired. Please log in again.');
        } else {
          setServerError('Could not create the request. Try again.');
        }
      } else {
        push('Could not create the request. Try again.', 'error');
      }
    }
  });

  return (
    <form
      onSubmit={onSubmit}
      aria-label="New feature request"
      className="group/submit relative overflow-hidden rounded-2xl border border-white/[0.08] glass-strong p-6 shadow-elev-2 animate-fade-up"
    >
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -inset-px rounded-2xl bg-gradient-to-br from-cyan-500/20 via-violet-500/10 to-blue-500/20 opacity-60 blur-md"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 -top-px h-px bg-gradient-to-r from-transparent via-white/30 to-transparent"
      />
      <div className="relative">
        <div className="flex items-center justify-between">
          <h2 className="font-display text-lg font-semibold text-white">New feature request</h2>
          <span className="rounded-full border border-cyan-400/30 bg-cyan-500/10 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wider text-cyan-200">
            New
          </span>
        </div>
        <div className="mt-5 space-y-3">
          <div>
            <label htmlFor="title" className="mb-1.5 block text-sm font-medium text-white/75">Title</label>
            <div className="group/field relative overflow-hidden rounded-xl">
              <input
                id="title"
                type="text"
                {...register('title')}
                aria-invalid={Boolean(errors.title)}
                aria-describedby={errors.title ? 'title-err' : undefined}
                placeholder="2–100 characters"
                className="focus-ring w-full rounded-xl border border-white/[0.08] bg-white/[0.03] px-3.5 py-2.5 text-sm text-white outline-none transition-all duration-200 placeholder:text-white/30 hover:border-white/15 focus:border-cyan-400/50 focus:bg-white/[0.05] focus:shadow-glow aria-[invalid=true]:border-red-400/50"
              />
            </div>
            {errors.title ? (
              <p id="title-err" className="mt-1 text-xs text-red-300">{errors.title.message}</p>
            ) : null}
          </div>
          <div>
            <label htmlFor="description" className="mb-1.5 block text-sm font-medium text-white/75">Description</label>
            <div className="group/field relative overflow-hidden rounded-xl">
              <textarea
                id="description"
                rows={3}
                {...register('description')}
                aria-invalid={Boolean(errors.description)}
                aria-describedby={errors.description ? 'description-err' : undefined}
                placeholder="2–200 characters"
                className="focus-ring w-full resize-none rounded-xl border border-white/[0.08] bg-white/[0.03] px-3.5 py-2.5 text-sm text-white outline-none transition-all duration-200 placeholder:text-white/30 hover:border-white/15 focus:border-cyan-400/50 focus:bg-white/[0.05] focus:shadow-glow aria-[invalid=true]:border-red-400/50"
              />
            </div>
            {errors.description ? (
              <p id="description-err" className="mt-1 text-xs text-red-300">{errors.description.message}</p>
            ) : null}
          </div>
        </div>

        {serverError ? (
          <p role="alert" className="mt-3 text-sm text-red-300">{serverError}</p>
        ) : null}

        <div className="mt-5 flex items-center justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="focus-ring rounded-full border border-white/10 bg-white/[0.03] px-4 py-2 text-sm text-white/80 transition-all duration-200 hover:-translate-y-px hover:border-white/20 hover:bg-white/[0.06] hover:text-white active:translate-y-0"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={isSubmitting || !isValid}
            className="btn-shine focus-ring relative inline-flex items-center gap-2 overflow-hidden rounded-full px-5 py-2 text-sm font-semibold text-bg disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:translate-y-0"
          >
            <span className="relative z-10 flex items-center gap-2">
              {isSubmitting ? 'Creating…' : 'Create Request'}
              {!isSubmitting && (
                <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                  <path d="M5 12h14M13 5l7 7-7 7" />
                </svg>
              )}
            </span>
          </button>
        </div>
      </div>
    </form>
  );
}
