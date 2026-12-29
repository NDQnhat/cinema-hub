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

const stripControlChars = (value: string): string => {
  let out = '';
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i);
    if (code >= 0x20 && code !== 0x7f) out += value[i];
  }
  return out;
};

const isSafeUrl = (value: string): boolean => {
  // Strip ASCII control chars (e.g. decoded \t/\n/\r entities) before checking schemes/prefixes (UW-7)
  const cleaned = stripControlChars(value).trim();
  if (!cleaned) return true;
  const lower = cleaned.toLowerCase();
  if (lower.startsWith('//') || lower.startsWith('/\\') || lower.startsWith('\\')) return false;
  if (lower.startsWith('#')) return true;
  if (lower.startsWith('/')) {
    try {
      const resolved = new URL(cleaned, 'https://cinemahub.invalid');
      return resolved.origin === 'https://cinemahub.invalid';
    } catch {
      return false;
    }
  }
  try {
    const parsed = new URL(cleaned);
    return parsed.protocol === 'http:' || parsed.protocol === 'https:' || parsed.protocol === 'mailto:';
  } catch {
    return false;
  }
};

// Parse srcset entries without splitting commas inside URL paths (e.g. Cloudinary w_300,h_200 transforms) (UW-7)
const sanitizeSrcset = (value: string): string => {
  const candidates: string[] = [];
  let i = 0;
  const len = value.length;

  while (i < len) {
    while (i < len && /[\s,]/.test(value[i])) i++;
    if (i >= len) break;

    const urlStart = i;
    while (i < len && !/\s/.test(value[i])) i++;
    let url = value.slice(urlStart, i);

    while (i < len && /\s/.test(value[i])) i++;
    const descStart = i;
    while (i < len && value[i] !== ',') i++;
    const desc = value.slice(descStart, i).trim();

    if (!desc && url.endsWith(',')) {
      url = url.slice(0, -1);
    }
    if (i < len && value[i] === ',') i++;

    if (url && isSafeUrl(url)) {
      candidates.push(desc ? `${url} ${desc}` : url);
    }
  }
  return candidates.join(', ');
};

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

      if (tag === 'a' && child.getAttribute('target')?.trim().toLowerCase() === '_blank') {
        child.setAttribute('rel', 'noopener noreferrer');
      }

      walk(child);
    }
  };

  walk(doc.body);
  return doc.body.innerHTML;
};
