import path from "node:path";
import { apiPathOf, isPagePath } from "./apiPathOf";

const PORT = 3000;
const DIST = path.resolve(import.meta.dir, "../dist");
const IMMUTABLE = "public, max-age=31536000, immutable";

const apiURL = process.env.API_URL;
if (!apiURL) throw new Error("API_URL must be set");

const proxy = async (apiPath: string) => {
  try {
    const response = await fetch(apiURL + apiPath);
    return new Response(response.body, response);
  } catch {
    return new Response("API unavailable", { status: 502 });
  }
};

const staticFile = async (pathname: string) => {
  const filePath = path.join(DIST, pathname);
  if (!filePath.startsWith(DIST + path.sep)) return null;
  const file = Bun.file(filePath);
  return (await file.exists()) ? file : null;
};

Bun.serve({
  port: PORT,
  development: false,
  async fetch(request) {
    const { pathname } = new URL(request.url);
    const wantsMarkdown =
      request.headers.get("Accept")?.includes("text/markdown") ?? false;
    const apiPath = apiPathOf(pathname, wantsMarkdown);
    const response = apiPath
      ? await proxy(apiPath)
      : new Response(
          (await staticFile(pathname)) ??
            Bun.file(path.join(DIST, "index.html")),
          {
            headers: {
              "Cache-Control": pathname.startsWith("/assets/")
                ? IMMUTABLE
                : "no-cache",
            },
          },
        );
    if (isPagePath(pathname)) response.headers.set("Vary", "Accept");
    return response;
  },
});
