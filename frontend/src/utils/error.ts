import axios from 'axios';

/**
 * Extracts a human-readable message from an unknown thrown value,
 * preferring the backend `{ message }` payload on Axios errors.
 */
export const getErrorMessage = (error: unknown, fallback = 'Something went wrong'): string => {
    if (axios.isAxiosError(error)) {
        if (error.code === 'ECONNABORTED') {
            return 'Request timed out. Please try again.';
        }
        if (!error.response && error.message === 'Network Error') {
            return 'Network error. Please check your connection.';
        }
        const data = error.response?.data as { message?: string; errors?: string[] } | undefined;
        if (Array.isArray(data?.errors) && data.errors.length > 0 && (!data.message || data.message === 'Validation error' || data.message === 'Validation failed')) {
            return data.errors[0];
        }
        return data?.message || error.message || fallback;
    }
    if (error instanceof Error) {
        return error.message || fallback;
    }
    return fallback;
};

/**
 * Returns the backend error payload on an Axios error, or the provided fallback.
 */
export const getErrorData = <T>(error: unknown, fallback: T): T => {
    if (axios.isAxiosError(error) && error.response?.data) {
        return error.response.data as T;
    }
    return fallback;
};
