import type { AuthState, AuthUser, TokenPair } from '../types/auth.types';

const ACCESS_TOKEN_KEY = 'agrisompo.access_token';
const REFRESH_TOKEN_KEY = 'agrisompo.refresh_token';

export function saveTokens(tokens: TokenPair) {
  localStorage.setItem(ACCESS_TOKEN_KEY, tokens.access_token);
  localStorage.setItem(REFRESH_TOKEN_KEY, tokens.refresh_token);
}

export function getAccessToken() {
  return localStorage.getItem(ACCESS_TOKEN_KEY);
}

export function getRefreshToken() {
  return localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function clearTokens() {
  localStorage.removeItem(ACCESS_TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);
}

export function getUserRole(): string | null {
  const token = getAccessToken();
  if (!token) return null;
  try {
    const [, payload] = token.split('.');
    if (!payload) return null;
    const decoded = JSON.parse(window.atob(payload.replace(/-/g, '+').replace(/_/g, '/'))) as {
      role?: string;
    };
    return decoded.role ?? null;
  } catch {
    return null;
  }
}
export function decodeTokenClaims(token: string | null): AuthUser | null {
  if (!token) {
    return null;
  }

  try {
    const [, payload] = token.split('.');
    if (!payload) {
      return null;
    }

    const normalizedPayload = payload.replace(/-/g, '+').replace(/_/g, '/');
    const decoded = JSON.parse(window.atob(normalizedPayload)) as Record<string, unknown>;

    const userId = typeof decoded.user_id === 'string' ? decoded.user_id : typeof decoded.sub === 'string' ? decoded.sub : '';
    const email = typeof decoded.email === 'string' ? decoded.email : '';
    const role = typeof decoded.role === 'string' ? decoded.role : 'farmer';

    return {
      id: userId || email || 'unknown',
      email,
      role,
    };
  } catch {
    return null;
  }
}
export function getFarmerIdFromUser(user: AuthUser | null | undefined) {
  // if (!user) {
  //   return 'farmer-001';
  // }

  // if (user.role === 'farmer') {
  //   return 'farmer-001';
  // }

  //return 'farmer-001';
  if (!user) return null;
    return user.id;
}
export function getAuthState(): AuthState {
  const accessToken = getAccessToken();
  const refreshToken = getRefreshToken();
  const isAuthenticated = Boolean(accessToken && !isTokenExpired(accessToken));

  return {
    accessToken,
    refreshToken,
    isAuthenticated,
    role: getUserRole(),
    user: isAuthenticated ? decodeTokenClaims(accessToken) : null,
  };
}

export function isTokenExpired(token: string) {
  try {
    const [, payload] = token.split('.');
    if (!payload) {
      return true;
    }

    const decoded = JSON.parse(window.atob(payload.replace(/-/g, '+').replace(/_/g, '/'))) as {
      exp?: number;
    };

    if (!decoded.exp) {
      return true;
    }

    return decoded.exp * 1000 <= Date.now();
  } catch {
    return true;
  }
}

