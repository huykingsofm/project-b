import { describe, expect, it } from 'vitest';
import {
  GUEST_TOKEN_COOKIE,
  GUEST_TOKEN_MAX_AGE_SECONDS,
  guestTokenCookie,
  guestTokenOf,
  isLoggedOut,
  LOGGED_OUT_COOKIE,
  loggedOutCookie,
  makeGuestToken,
} from '../src/net/guestToken.js';

describe('the token of a guest', () => {
  it('is the 32 bytes in base64url, 43 characters with no padding', () => {
    const token = makeGuestToken((bytes) => bytes.fill(0xfb));
    expect(token).toBe('-_v7'.repeat(10) + '-_s');
    expect(token).toHaveLength(43);
    expect(makeGuestToken()).toMatch(/^[A-Za-z0-9_-]{43}$/);
    expect(makeGuestToken()).not.toBe(makeGuestToken());
  });

  it('is read from the cookies, and one of another shape is none', () => {
    const token = 'a'.repeat(43);
    expect(guestTokenOf(`other=1; ${GUEST_TOKEN_COOKIE}=${token}; last=2`)).toBe(token);
    for (const cookies of ['', 'other=1', `${GUEST_TOKEN_COOKIE}=short`, `${GUEST_TOKEN_COOKIE}=${'a'.repeat(42)}+`]) {
      expect(guestTokenOf(cookies), cookies).toBeUndefined();
    }
  });

  it('is kept for the whole site, from no other site, and only over https on https', () => {
    const token = 'a'.repeat(43);
    expect(guestTokenCookie(token, false)).toBe(
      `${GUEST_TOKEN_COOKIE}=${token}; Path=/; Max-Age=34560000; SameSite=Strict`,
    );
    expect(guestTokenCookie(token, true)).toBe(
      `${GUEST_TOKEN_COOKIE}=${token}; Path=/; Max-Age=34560000; SameSite=Strict; Secure`,
    );
  });
});

describe('the cookie of a log out', () => {
  it('is read among the other cookies, and only when it says 1', () => {
    expect(isLoggedOut(`a=b; ${LOGGED_OUT_COOKIE}=1; guest_token=x`)).toBe(true);
    expect(isLoggedOut(`${LOGGED_OUT_COOKIE}=`)).toBe(false);
    expect(isLoggedOut('a=b')).toBe(false);
  });

  it('is kept as long as the token when the player logs out, and deleted when they come back', () => {
    expect(loggedOutCookie(true, false)).toBe(
      `${LOGGED_OUT_COOKIE}=1; Path=/; Max-Age=${GUEST_TOKEN_MAX_AGE_SECONDS}; SameSite=Strict`,
    );
    expect(loggedOutCookie(false, true)).toBe(`${LOGGED_OUT_COOKIE}=; Path=/; Max-Age=0; SameSite=Strict; Secure`);
  });
});
