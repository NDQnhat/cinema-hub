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

  it('blocks noscript mXSS, math tags, srcset, protocol-relative, and backslash URLs', () => {
    const dirty = [
      '<noscript><img src=x onerror="alert(1)"></noscript>',
      '<math><mtext><img src="x" onerror="alert(2)"></mtext></math>',
      '<img src="https://ok.test/a.png" srcset="javascript:alert(3)" />',
      '<a href="//evil.test/phish">Proto</a>',
      '<a href="/\\evil.test/phish">Backslash</a>',
    ].join('');
    const clean = sanitizeHtml(dirty);
    expect(clean).not.toContain('<noscript');
    expect(clean).not.toContain('<math');
    expect(clean).not.toContain('onerror');
    expect(clean).not.toContain('srcset');
    expect(clean).not.toContain('javascript:');
    expect(clean).not.toContain('//evil.test');
    expect(clean).not.toContain('/\\evil.test');
    expect(clean).toContain('src="https://ok.test/a.png"');
  });

  it('blocks tab/control-char protocol-relative bypass, enforces rel on _BLANK, and keeps Cloudinary srcset commas', () => {
    const dirty = [
      '<a href="/&#x09;/evil.test/phish">Tab</a>',
      '<a href="https://cinemahub.vn" target="_BLANK">Upper</a>',
      '<img src="https://res.cloudinary.com/demo/image/upload/a.jpg" srcset="https://res.cloudinary.com/demo/image/upload/w_300,h_200/a.jpg 300w, https://res.cloudinary.com/demo/image/upload/w_600,h_400/a.jpg 600w" />',
    ].join('');
    const clean = sanitizeHtml(dirty);
    expect(clean).not.toContain('evil.test');
    expect(clean).toContain('rel="noopener noreferrer"');
    expect(clean).toContain('w_300,h_200/a.jpg 300w');
    expect(clean).toContain('w_600,h_400/a.jpg 600w');
  });
});
