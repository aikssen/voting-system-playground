// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient } from '@tanstack/react-query';
import { App } from '../App';

function renderAt(
  initial: string,
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } }),
) {
  return render(
    <App
      client={client}
      router={(children) => <MemoryRouter initialEntries={[initial]}>{children}</MemoryRouter>}
    />,
  );
}

beforeEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
});

describe('auth flow', () => {
  it('redirects to /login when visiting / without a token', async () => {
    renderAt('/');
    await waitFor(() => {
      expect(screen.getByRole('heading', { name: /welcome back/i })).toBeInTheDocument();
    });
  });

  it('keeps token across reloads by reading localStorage', async () => {
    localStorage.setItem('sf_token', 'fake-jwt-token');
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      text: () => Promise.resolve(JSON.stringify({ id: 'u1', name: 'Ever', email: 'ever@soundflow.test', created_at: 1 })),
    });
    vi.stubGlobal('fetch', fetchMock);

    renderAt('/');
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        expect.stringContaining('/auth/me'),
        expect.objectContaining({ headers: expect.objectContaining({ Authorization: 'Bearer fake-jwt-token' }) }),
      );
    });
  });
});

describe('aria-live region', () => {
  it('mounts a single live region', async () => {
    renderAt('/login');
    await waitFor(() => {
      const regions = document.querySelectorAll('[aria-live="polite"]');
      expect(regions.length).toBe(1);
    });
  });
});
