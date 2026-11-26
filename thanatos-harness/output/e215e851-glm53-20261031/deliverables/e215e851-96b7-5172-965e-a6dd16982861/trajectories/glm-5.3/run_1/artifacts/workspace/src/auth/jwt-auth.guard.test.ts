import { extractBearerToken } from './jwt-auth.guard';

describe('extractBearerToken', () => {
  it('reads the token from a bearer header', () => {
    expect(extractBearerToken('Bearer abc.def.ghi')).toBe('abc.def.ghi');
  });

  it('matches the scheme case insensitively', () => {
    expect(extractBearerToken('bearer abc')).toBe('abc');
    expect(extractBearerToken('BEARER abc')).toBe('abc');
  });

  it('tolerates extra spaces', () => {
    expect(extractBearerToken('Bearer   abc')).toBe('abc');
  });

  it('keeps the first token of a joined header', () => {
    expect(extractBearerToken('Bearer abc, Bearer junk')).toBe('abc,');
  });

  it('returns null without a scheme', () => {
    expect(extractBearerToken('abc')).toBeNull();
  });

  it('returns null for another scheme', () => {
    expect(extractBearerToken('Basic abc')).toBeNull();
  });

  it('returns null for a missing header', () => {
    expect(extractBearerToken(undefined)).toBeNull();
  });

  it('returns null for an empty header', () => {
    expect(extractBearerToken('')).toBeNull();
    expect(extractBearerToken('Bearer')).toBeNull();
    expect(extractBearerToken('Bearer ')).toBeNull();
  });
});
