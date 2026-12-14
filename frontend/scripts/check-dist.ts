/**
 * Checks the built app in dist/: no inline scripts or event handlers, a Content-Security-Policy meta tag without
 * unsafe sources, and the gzip size of the JavaScript and CSS within the budget. Prints a table (and writes it to the
 * GitHub job summary when there is one). Exit code 1 on any problem.
 *
 * Usage: npm run check:dist   (after npm run build)
 */
import { appendFileSync, readdirSync, readFileSync, statSync } from "node:fs";
import { extname, join, relative } from "node:path";
import { gzipSync } from "node:zlib";

/** Gzip bytes allowed per asset kind. Raise one only in the spec that needs it, with the reason in its plan. */
export const BUDGET: Readonly<Record<"js" | "css", number>> = { js: 80_000, css: 5_000 };

// The end tag allows anything up to ">", as browsers do ("</script\t\n bar>" still ends the script).
const SCRIPT = /<script\b([^>]*)>([\s\S]*?)<\/script\b[^>]*>/gi;
const HANDLER = /<[^>]+\son[a-z]+\s*=/i;
const JS_URL = /\b(?:href|src|action)\s*=\s*["']?\s*javascript:/i;
const META = /<meta\b[^>]*>/gi;
// scheme://host[:port], nothing after it: no path, no wildcard.
const ORIGIN = /^https?:\/\/[a-z0-9.-]+(?::\d{1,5})?$|^https?:\/\/\[[0-9a-f:]+\](?::\d{1,5})?$/i;
const ATTR = /([a-z-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')/gi;

/** The content of the first Content-Security-Policy meta tag, whatever the attribute order and quotes. */
export function metaPolicy(html: string): string | undefined {
  for (const tag of html.match(META) ?? []) {
    const attrs = new Map([...tag.matchAll(ATTR)].map((a) => [(a[1] ?? "").toLowerCase(), a[2] ?? a[3] ?? ""]));
    if (attrs.get("http-equiv")?.toLowerCase() === "content-security-policy") return attrs.get("content");
  }
  return undefined;
}

/** Problems with inline code in one HTML file. */
export function inlineProblems(html: string): string[] {
  const found: string[] = [];
  for (const m of html.matchAll(SCRIPT)) {
    const attrs = m[1] ?? "";
    const body = m[2] ?? "";
    if (!/\ssrc\s*=/i.test(attrs) || body.trim() !== "") {
      found.push(`inline <script${attrs}>: move the code into a module file`);
    }
  }
  if (HANDLER.test(html)) found.push("an inline event handler (on...=) attribute");
  if (JS_URL.test(html)) found.push("a javascript: URL");
  return found;
}

/** Problems with the Content-Security-Policy meta tag in one HTML file. */
export function cspProblems(html: string): string[] {
  const policy = metaPolicy(html);
  if (policy === undefined) return ["no Content-Security-Policy meta tag"];
  const found: string[] = [];
  const directives = new Map(
    policy
      .split(";")
      .map((d) => d.trim().split(/\s+/))
      .filter((d) => d[0] !== undefined && d[0] !== "")
      .map((d) => [d[0] ?? "", d.slice(1)]),
  );
  for (const name of ["default-src", "script-src", "object-src", "base-uri"]) {
    if (!directives.has(name)) found.push(`the policy has no ${name}`);
  }
  // The page talks to one API and nothing else: connect-src is that one origin (spec 003 AC-09).
  const connect = directives.get("connect-src");
  if (connect === undefined) {
    found.push("the policy has no connect-src");
  } else if (connect.length !== 1 || !ORIGIN.test(connect[0] ?? "")) {
    found.push(`connect-src must be exactly one http(s) origin, got ${JSON.stringify(connect.join(" "))}`);
  }
  for (const [name, sources] of directives) {
    // Unsafe keywords are refused in every directive; wide sources only where scripts can come from.
    const refused = ["'unsafe-inline'", "'unsafe-eval'", "'unsafe-hashes'"];
    if (name === "default-src" || name.startsWith("script-src")) refused.push("*", "data:", "blob:", "http:", "https:");
    for (const bad of refused.filter((r) => sources.includes(r))) found.push(`${name} allows ${bad}`);
  }
  return found;
}

export interface Sizes {
  js: number;
  css: number;
}

/** Problems with the total gzip sizes against the budget. */
export function budgetProblems(sizes: Sizes, budget: Readonly<Record<keyof Sizes, number>> = BUDGET): string[] {
  return (Object.keys(budget) as (keyof Sizes)[])
    .filter((kind) => sizes[kind] > budget[kind])
    .map((kind) => `${kind} is ${String(sizes[kind])} gzip bytes, over the budget of ${String(budget[kind])}`);
}

function walk(folder: string): string[] {
  return readdirSync(folder).flatMap((name) => {
    const path = join(folder, name);
    return statSync(path).isDirectory() ? walk(path) : [path];
  });
}

/** Checks a dist folder; returns the problems and the report lines. */
export function checkDist(dist: string): { problems: string[]; report: string[] } {
  const files = walk(dist);
  const problems: string[] = [];
  const sizes: Sizes = { js: 0, css: 0 };
  const report = ["| File | Bytes | Gzip bytes |", "| --- | --- | --- |"];
  for (const file of files.sort()) {
    const ext = extname(file);
    const rel = relative(dist, file);
    if (ext === ".html") {
      const html = readFileSync(file, "utf8");
      problems.push(...[...inlineProblems(html), ...cspProblems(html)].map((p) => `${rel}: ${p}`));
    }
    if (ext === ".js" || ext === ".mjs" || ext === ".css") {
      const bytes = readFileSync(file);
      const gz = gzipSync(bytes, { level: 9 }).length;
      sizes[ext === ".css" ? "css" : "js"] += gz;
      report.push(`| \`${rel}\` | ${String(bytes.length)} | ${String(gz)} |`);
    }
  }
  if (!files.some((f) => extname(f) === ".html")) problems.push("no HTML file; run npm run build first");
  problems.push(...budgetProblems(sizes));
  report.push(
    `| **JavaScript total** | | **${String(sizes.js)}** of ${String(BUDGET.js)} |`,
    `| **CSS total** | | **${String(sizes.css)}** of ${String(BUDGET.css)} |`,
  );
  return { problems, report };
}

if (import.meta.main) {
  const { problems, report } = checkDist(process.argv[2] ?? "dist");
  const text = ["## Frontend bundle", "", ...report, ""].join("\n");
  console.log(text);
  const summary = process.env["GITHUB_STEP_SUMMARY"];
  if (summary !== undefined && summary !== "") appendFileSync(summary, text + "\n");
  for (const p of problems) console.error(`check-dist: ${p}`);
  if (problems.length > 0) process.exit(1);
  console.log("check-dist: no inline scripts, the CSP is strict, the bundle is within budget");
}
