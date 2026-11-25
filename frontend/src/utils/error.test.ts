import { describe, it, expect } from 'vitest';
import { AxiosError } from 'axios';
import { getErrorMessage } from './error';

describe('getErrorMessage', () => {
  it('returns friendly message on timeout', () => {
    const err = new AxiosError('timeout of 30000ms exceeded', 'ECONNABORTED');
    expect(getErrorMessage(err)).toBe('Request timed out. Please try again.');
  });

  it('extracts first validation detail when backend returns Validation error', () => {
    const err = new AxiosError('Bad Request', 'ERR_BAD_REQUEST', undefined, undefined, {
      status: 400,
      statusText: 'Bad Request',
      headers: {},
      config: {} as never,
      data: { message: 'Validation error', errors: ['email must be valid'] },
    });
    expect(getErrorMessage(err)).toBe('email must be valid');
  });

  it('extracts message from Error instances and falls back for unknowns', () => {
    expect(getErrorMessage(new Error('Custom error'))).toBe('Custom error');
    expect(getErrorMessage(null, 'Fallback msg')).toBe('Fallback msg');
  });
});
