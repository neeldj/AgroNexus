import { createContext, useCallback, useContext, useMemo, useState } from 'react';
import type { PropsWithChildren } from 'react';
import { clearTokens, getAuthState, saveTokens } from '../utils/tokenManager';
import type { AuthState, TokenPair } from '../types/auth.types';

interface AuthContextValue extends AuthState {
  completeLogin: (tokens: TokenPair) => void;
  logoutLocal: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: PropsWithChildren) {
  const [authState, setAuthState] = useState<AuthState>(() => getAuthState());

  const completeLogin = useCallback((tokens: TokenPair) => {
    saveTokens(tokens);
    setAuthState(getAuthState());
  }, []);

  const logoutLocal = useCallback(() => {
    clearTokens();
    setAuthState(getAuthState());
  }, []);

  const value = useMemo(
    () => ({
      ...authState,
      completeLogin,
      logoutLocal,
    }),
    [authState, completeLogin, logoutLocal],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
}
