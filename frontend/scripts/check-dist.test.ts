// @vitest-environment node
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { budgetProblems, checkDist, cspProblems, inlineProblems } from "./check-dist.ts";
import { headerPolicy, pagePolicy } from "./csp.ts";

const META = `<meta http-equiv="Content-Security-Policy" content="${pagePolicy("https://api.example.invalid")}">`;

describe("inlineProblems", () => {
  it("accepts module scripts with a src", () => {
    expect(inlineProblems('<script type="module" crossorigin src="/assets/index-abc.js"></script>')).toEqual([]);
  });

  it.each([
    "<script>alert(1)</script>",
    '<script type="module">import "/x.js"</script>',
    '<script src="/a.js">alert(1)</script>',
    '<button onclick="go()">Go</button>',
    '<a href="javascript:go()">Go</a>',
    // End tags browsers accept although they carry whitespace or junk before the ">" (CodeQL js/bad-tag-filter).
    "<script>alert(1)</script\t\n bar>",
    "<SCRIPT>alert(1)</SCRIPT foo>",
  ])("refuses %s", (html) => {
    expect(inlineProblems(html)).not.toEqual([]);
  });
});

describe("cspProblems", () => {
  it("accepts the page policy", () => {
    expect(cspProblems(META)).toEqual([]);
  });

  it("refuses a page without a policy", () => {
    expect(cspProblems("<html></html>")).toEqual(["no Content-Security-Policy meta tag"]);
  });

  it.each(["script-src 'self' 'unsafe-inline'", "script-src *", "script-src 'self' 'unsafe-eval'"])(
    "refuses %s",
    (extra) => {
      const html = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; object-src 'none'; base-uri 'none'; ${extra}">`;
      expect(cspProblems(html)).not.toEqual([]);
    },
  );

  it.each(["http://127.0.0.1:8080", "https://api.example.invalid", "http://[::1]:8080"])(
    "accepts connect-src %s alone",
    (origin) => {
      expect(cspProblems(META.replace("https://api.example.invalid", origin))).toEqual([]);
    },
  );

  it.each([
    "connect-src *",
    "connect-src 'self'",
    "connect-src https:",
    "connect-src https://*.example.invalid",
    "connect-src https://api.example.invalid/v1",
    "connect-src https://api.example.invalid https://elsewhere.example.invalid",
    "connect-src",
  ])("refuses %s", (connect) => {
    expect(cspProblems(META.replace("connect-src https://api.example.invalid", connect))).toEqual([
      expect.stringMatching(/^connect-src must be exactly one http\(s\) origin/),
    ]);
  });

  it("refuses a policy without connect-src", () => {
    expect(cspProblems(META.replace("connect-src https://api.example.invalid; ", ""))).toEqual([
      "the policy has no connect-src",
    ]);
  });

  it("adds frame-ancestors only to the header policy", () => {
    expect(pagePolicy("https://api.example.invalid/v1")).toContain("connect-src https://api.example.invalid;");
    expect(pagePolicy("https://api.example.invalid")).not.toContain("frame-ancestors");
    expect(headerPolicy("https://api.example.invalid")).toContain("frame-ancestors 'none'");
  });
});

describe("budgetProblems", () => {
  it("passes within the budget and fails over it", () => {
    expect(budgetProblems({ js: 10, css: 10 }, { js: 10, css: 10 })).toEqual([]);
    expect(budgetProblems({ js: 11, css: 10 }, { js: 10, css: 10 })).toEqual([
      "js is 11 gzip bytes, over the budget of 10",
    ]);
  });
});

describe("checkDist", () => {
  function dist(html: string): string {
    const root = mkdtempSync(join(tmpdir(), "dist-"));
    mkdirSync(join(root, "assets"));
    writeFileSync(join(root, "index.html"), html);
    writeFileSync(join(root, "assets", "index.js"), "console.log(1);\n");
    return root;
  }

  it("passes a clean build", () => {
    const { problems, report } = checkDist(
      dist(`<head>${META}</head><script type="module" src="/assets/index.js"></script>`),
    );
    expect(problems).toEqual([]);
    expect(report.join("\n")).toContain("assets/index.js");
  });

  it("names the file of an inline script", () => {
    const { problems } = checkDist(dist(`<head>${META}</head><script>alert(1)</script>`));
    expect(problems).toEqual([expect.stringMatching(/^index\.html: inline <script>/)]);
  });
});
