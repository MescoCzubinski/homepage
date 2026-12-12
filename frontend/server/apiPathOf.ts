const PAGE_PATH = /^\/(projects|blog(\/[^/]+)?)?$/;
const ROOT_FILES = ["/llms.txt", "/sitemap.xml"];

export const isPagePath = (path: string) => PAGE_PATH.test(path);

const markdownOf = (page: string) =>
  page === "/" ? "/api/profile.md" : `/api${page}.md`;

export const apiPathOf = (
  path: string,
  wantsMarkdown: boolean,
): string | null => {
  if (ROOT_FILES.includes(path)) return `/api${path}`;
  if (path.endsWith(".md")) {
    const page = path === "/index.md" ? "/" : path.slice(0, -".md".length);
    return isPagePath(page) ? markdownOf(page) : null;
  }
  return wantsMarkdown && isPagePath(path) ? markdownOf(path) : null;
};
