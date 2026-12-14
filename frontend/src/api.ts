/** What GET /health returns. */
export interface Health {
  status: string;
}

/** A failure the page can show: the message is plain text, never HTML. */
export class ApiError extends Error {
  override name = "ApiError";
}

/** Checks the shape of a /health body; anything else is an ApiError. */
export function parseHealth(body: unknown): Health {
  if (typeof body !== "object" || body === null || Array.isArray(body)) {
    throw new ApiError("The API sent something that is not a JSON object.");
  }
  const status: unknown = (body as Record<string, unknown>)["status"];
  if (typeof status !== "string" || status === "" || status.length > 200) {
    throw new ApiError("The API's reply has no usable status.");
  }
  return { status };
}

/** Calls GET {baseUrl}/health. Every failure (network, HTTP status, body) becomes an ApiError. */
export async function fetchHealth(
  baseUrl: string,
  fetchFn: typeof fetch = fetch,
  signal?: AbortSignal,
): Promise<Health> {
  let response: Response;
  try {
    response = await fetchFn(`${baseUrl}/health`, {
      headers: { Accept: "application/json" },
      ...(signal ? { signal } : {}),
    });
  } catch {
    throw new ApiError(`Could not reach the API at ${baseUrl}.`);
  }
  if (!response.ok) {
    throw new ApiError(`The API answered ${String(response.status)}.`);
  }
  let body: unknown;
  try {
    body = await response.json();
  } catch {
    throw new ApiError("The API sent a reply that is not JSON.");
  }
  return parseHealth(body);
}
