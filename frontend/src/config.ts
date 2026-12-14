/** The API base URL used when VITE_API_URL is not set at build time: the backend's default address (D-007). */
export const DEFAULT_API_URL = "http://127.0.0.1:8080";

/**
 * Returns the API base URL without a trailing slash. Throws on anything but an absolute http(s) URL, so a bad
 * VITE_API_URL fails the build (vite.config.ts calls this) instead of shipping a broken page.
 */
export function apiBaseUrl(value: string | undefined): string {
  const raw = value === undefined || value.trim() === "" ? DEFAULT_API_URL : value.trim();
  let url: URL;
  try {
    url = new URL(raw);
  } catch {
    throw new Error(`VITE_API_URL must be an absolute http(s) URL, got ${JSON.stringify(raw)}`);
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") {
    throw new Error(`VITE_API_URL must use http or https, got ${JSON.stringify(raw)}`);
  }
  if (url.search !== "" || url.hash !== "" || url.username !== "" || url.password !== "") {
    throw new Error(`VITE_API_URL must not carry a query, fragment or credentials, got ${JSON.stringify(raw)}`);
  }
  return url.href.replace(/\/+$/, "");
}
