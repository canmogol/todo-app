/**
 * The Content-Security-Policy of the built page. The build puts it in a <meta> tag (vite.config.ts); serve it as a
 * header as well, with the header-only directives added (`headerPolicy`), wherever the page is hosted.
 */
export function pagePolicy(apiUrl: string): string {
  const api = new URL(apiUrl).origin;
  return [
    "default-src 'none'",
    "script-src 'self'",
    "style-src 'self'",
    "img-src 'self'",
    "font-src 'self'",
    `connect-src ${api}`,
    "base-uri 'none'",
    "form-action 'none'",
    "object-src 'none'",
  ].join("; ");
}

/** The policy as an HTTP header: the page policy plus the directives a <meta> tag can't carry. */
export function headerPolicy(apiUrl: string): string {
  return `${pagePolicy(apiUrl)}; frame-ancestors 'none'`;
}

/** Headers to send with the page, next to the policy. `vite preview` sends them; copy them to the real host. */
export function securityHeaders(apiUrl: string): Record<string, string> {
  return {
    "Content-Security-Policy": headerPolicy(apiUrl),
    "X-Content-Type-Options": "nosniff",
    "Referrer-Policy": "no-referrer",
  };
}
