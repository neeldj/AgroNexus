import { getAccessToken, decodeTokenClaims } from "./tokenManager";

export function getCurrentUser() {
  const token = getAccessToken();

  if (!token) {
    return null;
  }

  return decodeTokenClaims(token);
}