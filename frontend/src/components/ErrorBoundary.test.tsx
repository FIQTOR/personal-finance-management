import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, it, expect, vi } from 'vitest';
import ErrorBoundary from './ErrorBoundary';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

function BrokenComponent(): never {
  throw new Error('Boom during render');
}

describe('ErrorBoundary', () => {
  it('renders children when there is no error', () => {
    const container = document.createElement('div');
    const root = createRoot(container);
    act(() => {
      root.render(
        <ErrorBoundary>
          <div>All good</div>
        </ErrorBoundary>
      );
    });
    expect(container.textContent).toContain('All good');
    act(() => root.unmount());
  });

  it('catches render errors and displays fallback UI', () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {});
    const container = document.createElement('div');
    const root = createRoot(container);
    act(() => {
      root.render(
        <ErrorBoundary>
          <BrokenComponent />
        </ErrorBoundary>
      );
    });
    expect(container.querySelector('[role="alert"]')).not.toBeNull();
    expect(container.textContent).toContain('Something went wrong');
    expect(container.textContent).toContain('Boom during render');
    act(() => root.unmount());
    spy.mockRestore();
  });
});
