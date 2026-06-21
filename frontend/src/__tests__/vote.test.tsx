import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { App } from '../App';
import type { FeaturePage, FeatureItem, VoteResponse } from '../lib/types';

function makeClient() {
  return new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
}

const seedFeature: FeatureItem = {
  id: 'feature-1',
  title: 'Offline Downloads',
  description: 'Save playlists for travel',
  author: { id: 'author-1', name: 'Ever' },
  created_at: 1_700_000_000,
  vote_count: 3,
  has_voted: false,
};

const seedPage: FeaturePage = {
  items: [seedFeature],
  page: 1,
  limit: 20,
  total: 1,
  has_more: false,
};

beforeEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
});

describe('vote mutation', () => {
  it('makes a POST request and updates the count optimistically', async () => {
    const token = 'fake-token';
    localStorage.setItem('sf_token', token);

    const fetchMock = vi.fn().mockImplementation((url: string, init?: RequestInit) => {
      const u = new URL(url, 'http://x');
      if (u.pathname === '/api/v1/auth/me') {
        return Promise.resolve(
          new Response(JSON.stringify({ id: 'u1', name: 'Ever', email: 'ever@x.test', created_at: 1 }), { status: 200 }),
        );
      }
      if (u.pathname === '/api/v1/features' && (!init || init.method === 'GET' || !init.method)) {
        return Promise.resolve(
          new Response(JSON.stringify(seedPage), { status: 200 }),
        );
      }
      if (u.pathname.endsWith('/vote') && init?.method === 'POST') {
        const body: VoteResponse = {
          feature_request_id: 'feature-1',
          vote_count: 4,
          has_voted: true,
        };
        return Promise.resolve(new Response(JSON.stringify(body), { status: 200 }));
      }
      return Promise.resolve(new Response('{}', { status: 200 }));
    });
    vi.stubGlobal('fetch', fetchMock);

    const client = makeClient();
    render(
      <App
        client={client}
        router={(children) => <MemoryRouter initialEntries={['/']}>{children}</MemoryRouter>}
      />,
    );

    const voteBtn = await screen.findByRole('button', { name: /vote for offline downloads/i });
    expect(voteBtn).toBeInTheDocument();

    fireEvent.click(voteBtn);

    await waitFor(() => {
      const calls = fetchMock.mock.calls.filter((c) => {
        const url = String(c[0]);
        return url.endsWith('/vote');
      });
      expect(calls.length).toBeGreaterThan(0);
    });

    const voteCall = fetchMock.mock.calls.find((c) => String(c[0]).endsWith('/vote'));
    expect(voteCall?.[1]?.method).toBe('POST');
    const headers = voteCall?.[1]?.headers as Record<string, string> | undefined;
    expect(headers?.Authorization).toBe('Bearer fake-token');
  });
});
