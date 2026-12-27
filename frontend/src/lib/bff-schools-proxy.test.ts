import { describe, it, expect } from "vitest";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, sep } from "node:path";

/**
 * The BFF proxy routes under frontend/src/app/api/ mirror the backend route
 * table one-to-one.
 *
 * This test asserts that every school route in the generated backend OpenAPI
 * spec has a matching BFF proxy route, and that no proxy route points at a
 * backend route that does not exist.
 */

const repoRoot = join(__dirname, "..", "..", "..");
const bffApiDir = join(repoRoot, "frontend", "src", "app", "api");
const swaggerPath = join(repoRoot, "backend", "docs", "swagger.json");

const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"] as const;

interface SwaggerDoc {
  paths: Record<string, Record<string, unknown>>;
}

/** loadSwaggerDoc reads the generated backend OpenAPI document. */
function loadSwaggerDoc(): SwaggerDoc {
  return JSON.parse(readFileSync(swaggerPath, "utf8")) as SwaggerDoc;
}

/**
 * backendSchoolRoutes returns the "METHOD path" keys of the backend school
 * and education routes (everything under /api/v1 except auth and backup).
 */
function backendSchoolRoutes(): Set<string> {
  const doc = loadSwaggerDoc();
  const routes = new Set<string>();

  for (const [path, operations] of Object.entries(doc.paths)) {
    // Skip auth, backup, and operational routes
    if (
      path.startsWith("/api/v1/auth") ||
      path.startsWith("/api/v1/backup") ||
      path.startsWith("/health") ||
      path.startsWith("/live") ||
      path.startsWith("/ready") ||
      path.startsWith("/metr")
    ) {
      continue;
    }
    if (!path.startsWith("/api/v1")) continue;
    for (const method of Object.keys(operations)) {
      if (!HTTP_METHODS.includes(method.toUpperCase() as (typeof HTTP_METHODS)[number])) {
        continue;
      }
      routes.add(`${method.toUpperCase()} ${path}`);
    }
  }

  return routes;
}

/** listRouteFiles walks the BFF API directory and returns every route.ts path. */
function listRouteFiles(dir: string): string[] {
  const files: string[] = [];

  for (const entry of readdirSync(dir)) {
    const full = join(dir, entry);
    if (statSync(full).isDirectory()) {
      files.push(...listRouteFiles(full));
    } else if (entry === "route.ts") {
      files.push(full);
    }
  }

  return files;
}

/**
 * normalizePath strips query params and trailing slashes from a path.
 */
function normalizePath(path: string): string {
  let p = path;
  const qIdx = p.indexOf("?");
  if (qIdx >= 0) p = p.slice(0, qIdx);
  if (p.length > 1 && p.endsWith("/")) p = p.slice(0, -1);
  return p;
}

/**
 * extractBackendPath extracts the backend path from the apiRequest() call
 * inside the exported function for the given HTTP method.
 * Handles single-line and multi-line calls, string and template literals.
 * Template literal interpolations like ${params.id} are replaced with {param}
 * placeholders so that path params from directory structure can be matched later.
 */
function extractBackendPath(source: string, method: string): string | null {
  const funcPattern = new RegExp(
    `export\\s+async\\s+function\\s+${method}\\s*\\(`,
  );
  const funcMatch = funcPattern.exec(source);
  if (!funcMatch) return null;

  // Look for the first apiRequest() call after this function declaration.
  const afterFunc = source.slice(funcMatch.index);
  const match = afterFunc.match(/apiRequest\(\s*[\s\S]*?([`'"])([^\n`']+?)\1/);
  if (!match) return null;

  let path = match[2];
  // Replace template literal interpolations like ${params.id} with {param}
  // placeholder so that path params from directory structure can be matched later.
  path = path.replace(/\$\{[^}]+\}/g, "{param}");
  return normalizePath(path);
}

/**
 * pathParamsFromDir extracts path parameters from directory segments like
 * [yearId] → {yearId}. Returns all path params found in the directory path
 * (excluding the route.ts file itself), in order.
 */
function pathParamsFromDir(file: string): string[] {
  const rel = relative(bffApiDir, file);
  const parts = rel.split(sep);
  const params: string[] = [];
  // Check all path segments except the last (route.ts) for [param] patterns
  for (let i = 0; i < parts.length - 1; i++) {
    const m = parts[i].match(/^\[(.+)\]$/);
    if (m) params.push(`{${m[1]}}`);
  }
  return params;
}

/**
 * bffSchoolRoutes maps each BFF proxy route to the backend paths it
 * serves, keyed by "METHOD backendPath". The backend path is constructed
 * by combining the extracted static path prefix with any path parameters
 * from the directory structure.
 */
function bffSchoolRoutes(): Map<string, string> {
  const routes = new Map<string, string>();

  // BFF proxy routes are now flat (no /api/education/ prefix), matching the
  // backend route structure (/api/v1/schools, /api/v1/countries, etc.).
  const schoolDirs = ["schools", "academic-years", "terms", "countries", "systems", "school-invites", "students", "grade-years", "streams", "classes", "teachers", "guardians", "student-guardians", "school-subjects", "timetable", "assessments", "assessment-results", "attendance", "subjects"];

  for (const dir of schoolDirs) {
    for (const file of listRouteFiles(join(bffApiDir, dir))) {
      const source = readFileSync(file, "utf8");

      for (const method of HTTP_METHODS) {
        const pattern = new RegExp(
          `export\\s+async\\s+function\\s+${method}\\s*\\(`,
        );
        if (!pattern.test(source)) continue;

        const staticPath = extractBackendPath(source, method);
        if (!staticPath) continue;

        let backendPath = staticPath;
        // Replace {param} placeholders with actual path params from directory structure
        const params = pathParamsFromDir(file);
        if (params.length > 0) {
          let paramIdx = 0;
          backendPath = backendPath.replace(/{param}/g, () => {
            return params[paramIdx++] || "{param}";
          });
        }

        routes.set(`${method.toUpperCase()} ${backendPath}`, file);
      }
    }
  }

  return routes;
}

describe("BFF school proxy routes", () => {
  it("proxies every backend school route", () => {
    const backend = backendSchoolRoutes();
    const proxies = bffSchoolRoutes();

    const missing = [...backend].filter((route) => !proxies.has(route));

    expect(missing).toEqual([]);
    expect(backend.size).toBeGreaterThan(0);
  });

  it("does not proxy routes that the backend does not expose", () => {
    const backend = backendSchoolRoutes();
    const proxies = bffSchoolRoutes();

    const orphaned = [...proxies.keys()].filter((route) => !backend.has(route));

    expect(orphaned).toEqual([]);
  });

  it("forwards each proxy route to its matching backend path", () => {
    for (const [route, file] of bffSchoolRoutes()) {
      const backendPath = route.slice(route.indexOf(" ") + 1);
      const source = readFileSync(file, "utf8");

      // Static paths appear verbatim; dynamic segments are interpolated.
      const pattern = backendPath
        .replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
        .replace(/\\\{[^}]+\\\}/g, "\\$\\{[^}]*\\}");

      expect(source, `${file} must forward to ${backendPath}`).toMatch(
        new RegExp(pattern),
      );
    }
  });
});
