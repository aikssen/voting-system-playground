import { createContext, useContext, useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { request, setOnUnauthorized } from './api';
import { clearToken, getToken, setToken } from './auth';
import type { AuthUser } from './types';

type AuthState = {
  user: AuthUser | null;
  token: string | null;
  status: 'loading' | 'authed' | 'guest';
  setSession: (token: string, user: AuthUser) => void;
  refresh: () => Promise<void>;
  signOut: () => void;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setTokenState] = useState<string | null>(() => getToken());
  const [user, setUser] = useState<AuthUser | null>(null);
  const [status, setStatus] = useState<AuthState['status']>('loading');

  const refresh = async () => {
    const t = getToken();
    if (!t) {
      setUser(null);
      setStatus('guest');
      return;
    }
    try {
      const me = await request<AuthUser>('/auth/me', { token: t });
      setUser(me);
      setStatus('authed');
    } catch {
      clearToken();
      setTokenState(null);
      setUser(null);
      setStatus('guest');
    }
  };

  useEffect(() => {
    setOnUnauthorized(() => {
      clearToken();
      setTokenState(null);
      setUser(null);
      setStatus('guest');
    });
    refresh();
    return () => setOnUnauthorized(null);
  }, []);

  const setSession = (tok: string, u: AuthUser) => {
    setToken(tok);
    setTokenState(tok);
    setUser(u);
    setStatus('authed');
  };

  const signOut = () => {
    clearToken();
    setTokenState(null);
    setUser(null);
    setStatus('guest');
  };

  return (
    <AuthContext.Provider value={{ user, token, status, setSession, refresh, signOut }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
  return ctx;
}
