// The token of a guest is who the browser is to the server: 32 random bytes in base64url (43
// characters), made by the client once and kept in a cookie that JavaScript writes. The server keeps
// only its hash.

// GUEST_TOKEN_COOKIE is the name of the cookie that holds the token.
export const GUEST_TOKEN_COOKIE = 'guest_token';

// GUEST_TOKEN_MAX_AGE_SECONDS is how long the browser keeps the cookie: 400 days, the most that a
// browser keeps one.
export const GUEST_TOKEN_MAX_AGE_SECONDS = 34_560_000;

// GUEST_TOKEN_BYTES is how many random bytes a token has.
const GUEST_TOKEN_BYTES = 32;

// The shape of a token: what the server takes.
const GUEST_TOKEN_SHAPE = /^[A-Za-z0-9_-]{43}$/;

// makeGuestToken makes a new token from the random bytes that fill gives.
export function makeGuestToken(
  fill: (bytes: Uint8Array<ArrayBuffer>) => void = (bytes) => crypto.getRandomValues(bytes),
): string {
  const bytes = new Uint8Array(GUEST_TOKEN_BYTES);
  fill(bytes);
  let binary = '';
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

// guestTokenOf is the token that the cookies of the page hold (document.cookie), or undefined when
// they hold none of the shape that the server takes.
export function guestTokenOf(cookies: string): string | undefined {
  for (const cookie of cookies.split(';')) {
    const [name, value] = cookie.trim().split('=', 2);
    if (name === GUEST_TOKEN_COOKIE && value !== undefined && GUEST_TOKEN_SHAPE.test(value)) return value;
  }
  return undefined;
}

// guestTokenCookie is what is written to document.cookie to keep the token: for the whole site,
// never sent by another site, and only over https when the page is on https.
export function guestTokenCookie(token: string, secure: boolean): string {
  const cookie = `${GUEST_TOKEN_COOKIE}=${token}; Path=/; Max-Age=${GUEST_TOKEN_MAX_AGE_SECONDS}; SameSite=Strict`;
  return secure ? `${cookie}; Secure` : cookie;
}

// LOGGED_OUT_COOKIE is the name of the cookie that says the player logged out: the token is kept,
// and the page asks whether to go on with its guest or make a new one, instead of entering at once.
export const LOGGED_OUT_COOKIE = 'logged_out';

// isLoggedOut says whether the cookies of the page (document.cookie) say that the player logged out.
export function isLoggedOut(cookies: string): boolean {
  return cookies.split(';').some((cookie) => cookie.trim() === `${LOGGED_OUT_COOKIE}=1`);
}

// loggedOutCookie is what is written to document.cookie to say that the player logged out, kept as
// long as the token, or that they did not, which deletes the cookie.
export function loggedOutCookie(loggedOut: boolean, secure: boolean): string {
  const cookie = loggedOut
    ? `${LOGGED_OUT_COOKIE}=1; Path=/; Max-Age=${GUEST_TOKEN_MAX_AGE_SECONDS}; SameSite=Strict`
    : `${LOGGED_OUT_COOKIE}=; Path=/; Max-Age=0; SameSite=Strict`;
  return secure ? `${cookie}; Secure` : cookie;
}
