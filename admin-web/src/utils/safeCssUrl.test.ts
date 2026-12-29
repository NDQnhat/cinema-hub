import { describe, expect, it } from 'vitest';
import { safeCssUrl } from './safeCssUrl';

describe('safeCssUrl', () => {
  it('returns none for empty or unsafe schemes', () => {
    expect(safeCssUrl('')).toBe('none');
    expect(safeCssUrl('javascript:alert(1)')).toBe('none');
    expect(safeCssUrl('//evil.test/phish.png')).toBe('none');
    expect(safeCssUrl('/\\evil.test/phish.png')).toBe('none');
    expect(safeCssUrl('data:text/html,<script>alert(1)</script>')).toBe('none');
  });

  it('allows https and relative paths and strips breaking characters', () => {
    expect(safeCssUrl('https://res.cloudinary.com/demo/poster.jpg')).toBe(
      'url("https://res.cloudinary.com/demo/poster.jpg")'
    );
    expect(safeCssUrl('/assets/banner.webp')).toBe('url("/assets/banner.webp")');
    expect(safeCssUrl('https://example.com/a"b)c.png')).toBe('url("https://example.com/abc.png")');
  });

  it('falls back safely when primary URL is unsafe', () => {
    expect(safeCssUrl('javascript:alert(1)', 'https://cdn.example.com/fallback.png')).toBe(
      'url("https://cdn.example.com/fallback.png")'
    );
  });
});
