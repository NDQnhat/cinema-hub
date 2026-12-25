export const safeCssUrl = (url?: string | null, fallback = ""): string => {
  const candidate = (url || fallback || "").trim();
  if (!candidate) return "none";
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
