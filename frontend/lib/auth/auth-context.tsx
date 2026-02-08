'use client';

import React, { createContext, useContext, useState, useEffect, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import { AuthContextType } from '@/types/auth';
import { loginUser, registerUser, logoutUser } from '@/lib/api/auth';
import {
  saveToken,
  saveUser,
  getToken,
  getUser,
  clearAuth,
  StoredUser,
} from '@/lib/auth/token-storage';
import { handleApiError } from '@/lib/api/error-handler';

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<StoredUser | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();

  // Load auth state from localStorage on mount
  useEffect(() => {
    const storedToken = getToken();
    const storedUser = getUser();

    if (storedToken && storedUser) {
      setToken(storedToken);
      setUser(storedUser);
    }

    setIsLoading(false);
  }, []);

  const login = useCallback(
    async (email: string, password: string) => {
      try {
        const response = await loginUser({ email, password });

        // Save token and user
        saveToken(response.token);
        saveUser(response.user);

        setToken(response.token);
        setUser(response.user);

        // Redirect to home page
        router.push('/');
      } catch (error) {
        throw new Error(handleApiError(error));
      }
    },
    [router]
  );

  const register = useCallback(
    async (email: string, password: string, name?: string) => {
      try {
        const response = await registerUser({ email, password, name });

        // Save token and user
        saveToken(response.token);
        saveUser(response.user);

        setToken(response.token);
        setUser(response.user);

        // Redirect to home page
        router.push('/');
      } catch (error) {
        throw new Error(handleApiError(error));
      }
    },
    [router]
  );

  const logout = useCallback(() => {
    // Call logout API (optional, mainly for server-side cleanup)
    logoutUser().catch(() => {
      // Ignore errors, proceed with client-side logout
    });

    // Clear auth state
    clearAuth();
    setToken(null);
    setUser(null);

    // Redirect to login page
    router.push('/login');
  }, [router]);

  const value: AuthContextType = {
    user,
    token,
    login,
    register,
    logout,
    isAuthenticated: !!token && !!user,
    isLoading,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
