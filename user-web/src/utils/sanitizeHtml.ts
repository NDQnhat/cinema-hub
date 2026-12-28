const ALLOWED_TAGS = new Set([
  'p',
  'br',
  'b',
  'strong',
  'i',
  'em',
  'u',
  's',
  'del',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'ul',
  'ol',
  'li',
  'blockquote',
  'pre',
  'code',
  'a',
  'img',
  'table',
  'thead',
  'tbody',
  'tfoot',
  'tr',
  'th',
  'td',
  'hr',
  'div',
  'span',
  'figure',
  'figcaption',
  'sup',
  'sub',
]);

const GLOBAL_ALLOWED_ATTRS = new Set(['class', 'title', 'alt']);
const TAG_ALLOWED_ATTRS: Record<string, Set<string>> = {
  a: new Set(['href', 'target', 'rel']),
  img: new Set(['src', 'srcset', 'alt', 'width', 'height', 'loading']),
  th: new Set(['colspan', 'rowspan', 'scope']),
  td: new Set(['colspan', 'rowspan']),
};
const URL_ATTRS = new Set(['href', 'src', 'poster', 'background', 'data']);

const isSafeUrl = (value: string): boolean => {
  const trimmed = value.trim().toLowerCase();
  if (!trimmed) return true;
  // Block protocol-relative URLs (//evil.com) and control chars
  if (trimmed.startsWith('//') || trimmed.startsWith('/\\')) return false;
  if (trimmed.startsWith('/') || trimmed.startsWith('#')) return true;
  return trimmed.startsWith('http://') || trimmed.startsWith('https://') || trimmed.startsWith('mailto:');
};

const sanitizeSrcset = (value: string): string =>
  value
    .split(',')
    .map((entry) => entry.trim())
    .filter((entry) => {
      const urlPart = entry.split(/\s+/)[0] || '';
      return Boolean(urlPart) && isSafeUrl(urlPart);
    })
    .join(', ');

export const sanitizeHtml = (dirtyHtml: string): string => {
  if (!dirtyHtml) return '';
  if (typeof window === 'undefined' || typeof DOMParser === 'undefined') {
    return dirtyHtml.replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }

  const doc = new DOMParser().parseFromString(dirtyHtml, 'text/html');
  const walk = (node: Element) => {
    const children = Array.from(node.children);
    for (const child of children) {
      const tag = child.tagName.toLowerCase();
      if (!ALLOWED_TAGS.has(tag)) {
        child.remove();
        continue;
      }

      const tagAttrs = TAG_ALLOWED_ATTRS[tag];
      for (const attr of Array.from(child.attributes)) {
        const name = attr.name.toLowerCase();
        const allowed = GLOBAL_ALLOWED_ATTRS.has(name) || Boolean(tagAttrs?.has(name));
        if (!allowed) {
          child.removeAttribute(attr.name);
          continue;
        }
        if (name === 'srcset') {
          const safe = sanitizeSrcset(attr.value);
          if (safe) {
            child.setAttribute(attr.name, safe);
          } else {
            child.removeAttribute(attr.name);
          }
          continue;
        }
        if (URL_ATTRS.has(name) && !isSafeUrl(attr.value)) {
          child.removeAttribute(attr.name);
        }
      }

      if (tag === 'a' && child.getAttribute('target') === '_blank') {
        child.setAttribute('rel', 'noopener noreferrer');
      }

      walk(child);
    }
  };

  walk(doc.body);
  return doc.body.innerHTML;
};
