const TOKEN_KEY = 'sf_token';

export function getToken(): string | null {
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setToken(tok: string | null) {
  try {
    if (tok === null) localStorage.removeItem(TOKEN_KEY);
    else localStorage.setItem(TOKEN_KEY, tok);
  } catch {
    /* ignore */
  }
}

export function clearToken() {
  setToken(null);
}
