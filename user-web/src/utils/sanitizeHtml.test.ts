import { describe, expect, it } from 'vitest';
import { sanitizeHtml } from './sanitizeHtml';

describe('sanitizeHtml', () => {
  it('returns empty string for empty input', () => {
    expect(sanitizeHtml('')).toBe('');
  });

  it('strips script, iframe, svg, and style tags', () => {
    const dirty = '<p>Hello</p><script>alert(1)</script><iframe src="https://evil.test"></iframe><svg onload="alert(2)"></svg><style>body{display:none}</style>';
    const clean = sanitizeHtml(dirty);
    expect(clean).toContain('<p>Hello</p>');
    expect(clean).not.toContain('<script');
    expect(clean).not.toContain('<iframe');
    expect(clean).not.toContain('<svg');
    expect(clean).not.toContain('<style');
  });

  it('removes inline event handlers and javascript: URLs', () => {
    const dirty = '<a href="javascript:alert(1)" onclick="steal()" target="_blank">Click</a>';
    const clean = sanitizeHtml(dirty);
    expect(clean).not.toContain('javascript:');
    expect(clean).not.toContain('onclick');
    expect(clean).toContain('rel="noopener noreferrer"');
  });

  it('preserves safe https links and enforces noopener noreferrer on _blank', () => {
    const clean = sanitizeHtml('<a href="https://cinemahub.vn" target="_blank">Home</a>');
    expect(clean).toContain('href="https://cinemahub.vn"');
    expect(clean).toContain('rel="noopener noreferrer"');
  });
});
