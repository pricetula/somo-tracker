import { describe, it, expect } from "vitest";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, sep } from "node:path";

/**
 * The BFF proxy routes under frontend/src/app/api/ mirror the backend route
 * table one-to-one: the directory path below /api maps to the backend path
 * below /api/v1, with [param] segments becoming {param}.
 *
 * This test asserts that every school route in the generated backend OpenAPI
 * spec has a matching BFF proxy route, and that no proxy route points at a
 * backend route that does not exist. It guards the gap where the frontend
 * called school endpoints that the BFF never proxied.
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

/** backendSchoolRoutes returns the "METHOD path" keys of the backend school routes. */
function backendSchoolRoutes(): Set<string> {
  const doc = loadSwaggerDoc();
  const routes = new Set<string>();

  for (const [path, operations] of Object.entries(doc.paths)) {
    if (!path.startsWith("/api/v1/education/schools")) continue;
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
 * bffSchoolRoutes maps each BFF school proxy route to the backend paths it
 * serves, keyed by "METHOD backendPath".
 */
function bffSchoolRoutes(): Map<string, string> {
  const routes = new Map<string, string>();

  for (const file of listRouteFiles(join(bffApiDir, "education", "schools"))) {
    const source = readFileSync(file, "utf8");

    // Derive the backend path from the BFF directory structure.
    const bffDir = relative(bffApiDir, file).split(sep).slice(0, -1).join("/");
    const backendPath = `/api/v1/${bffDir.replace(/\[([^\]]+)\]/g, "{$1}")}`;

    for (const method of HTTP_METHODS) {
      const pattern = new RegExp(
        `export\\s+async\\s+function\\s+${method}\\s*\\(`,
      );
      if (!pattern.test(source)) continue;

      routes.set(`${method} ${backendPath}`, file);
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
