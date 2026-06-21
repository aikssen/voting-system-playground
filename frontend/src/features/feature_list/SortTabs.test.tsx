import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { SortTabs } from './SortTabs';

describe('SortTabs', () => {
  it('renders three sort modes', () => {
    render(
      <MemoryRouter>
        <SortTabs value="trending" onChange={() => {}} />
      </MemoryRouter>,
    );
    expect(screen.getByRole('tab', { name: /trending/i })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: /most voted/i })).toBeInTheDocument();
    expect(screen.getByRole('tab', { name: /newest/i })).toBeInTheDocument();
  });

  it('marks the active tab as selected', () => {
    render(
      <MemoryRouter>
        <SortTabs value="newest" onChange={() => {}} />
      </MemoryRouter>,
    );
    expect(screen.getByRole('tab', { name: /newest/i })).toHaveAttribute('aria-selected', 'true');
  });

  it('calls onChange when a tab is clicked', async () => {
    let called: string | null = null;
    const user = userEvent.setup();
    render(
      <MemoryRouter>
        <SortTabs value="trending" onChange={(v) => { called = v; }} />
      </MemoryRouter>,
    );
    await user.click(screen.getByRole('tab', { name: /most voted/i }));
    expect(called).toBe('most_voted');
  });
});
