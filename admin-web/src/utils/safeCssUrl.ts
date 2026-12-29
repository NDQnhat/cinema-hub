export const safeCssUrl = (url?: string | null, fallback = ""): string => {
  const candidate = (url || fallback || "").trim();
  if (!candidate) return "none";
  // Block protocol-relative URLs (//evil.com) and backslash variants (AW-14)
  if (candidate.startsWith("//") || candidate.startsWith("/\\") || candidate.startsWith("\\")) {
    return fallback && fallback !== candidate ? safeCssUrl(fallback) : "none";
  }
  if (
    candidate.startsWith("/") ||
    /^https?:\/\//i.test(candidate) ||
    /^data:image\/(png|jpeg|jpg|webp|gif);/i.test(candidate)
  ) {
    const sanitized = candidate.replace(/["\\\r\n()]/g, "");
    return `url("${sanitized}")`;
  }
  if (fallback && fallback !== candidate) {
    return safeCssUrl(fallback);
  }
  return "none";
};
