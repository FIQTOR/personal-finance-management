/**
 * Auth API service.
 *
 * Thin wrappers around the backend auth endpoints so pages/hooks don't build
 * URLs or handle HTTP details directly.
 *
 * NOTE: Self-registration is disabled (setup-only). There is no `signup`.
 */
import apiClient from './apiClient';

import type { ApiResponse, LoginCredentials } from '@/types';

export const authApi = {
    checkSetup: () =>
        apiClient.get<ApiResponse<{ setupRequired: boolean }>>('/check-setup'),

    setup: (payload: { name: string; email: string; password: string; currency?: string; language?: string }) =>
        apiClient.post<ApiResponse<{ accessToken: string }>>('/setup', payload),

    login: (credentials: LoginCredentials) =>
        apiClient.post<ApiResponse<{ accessToken: string }>>('/signin', credentials),

    logout: () => apiClient.delete('/signout'),

    checkAuth: () => apiClient.get<ApiResponse<{ auth: boolean }>>('/checkauth'),

    resendVerification: () => apiClient.get('/resend-verification-email'),

    verifyEmail: (token: string) =>
        apiClient.get('/verify-email', { params: { token } }),

    requestPasswordReset: (email: string) =>
        apiClient.post('/forgot-password', { email }),

    checkResetToken: (token: string) =>
        apiClient.get('/check-reset-password-token', { params: { token } }),

    resetPassword: (token: string, newPassword: string) =>
        apiClient.post('/reset-password', { token, newPassword }),

    updateProfile: (name: string) => apiClient.put('/profile', { name }),

    updateAvatar: (formData: FormData) =>
        apiClient.put('/profile/avatar', formData),

    getAuthPermissions: () =>
        apiClient.get<ApiResponse<{ user: unknown; permissions: unknown[] }>>('/get-auth-permissions'),

    googleAuthUrl: (origin: string) =>
        `/api/auth/google?origin=${encodeURIComponent(origin)}`,
};

export default authApi;
