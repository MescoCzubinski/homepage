import { useEffect, useLayoutEffect, useRef } from "react";
import { useQuery } from "@tanstack/react-query";
import { Background } from "@/components/Background";
import { Footer } from "@/components/Footer";
import { Header } from "@/components/Header";
import { PageArrowLink } from "@/components/PageArrowLink";
import { pagesQuery, projectsQuery, type PageId } from "@/lib/api";
import { Blog } from "@/screens/Blog/Blog";
import { getBlogPath, isBlogPath } from "@/screens/Blog/useBlogRoute";
import { Home } from "@/screens/Home/Home";
import { Projects } from "@/screens/Projects/Projects";

const PAGES: Record<PageId, { title: string; path: string }> = {
  projects: { title: "Projects", path: "/projects" },
  home: { title: "Home", path: "/" },
  blog: { title: "Blog", path: "/blog" },
};
const HOME_ONLY: PageId[] = ["home"];
const VISIBLE_SHARE = 0.6;

const pageOfPath = (path: string): PageId => {
  if (path === PAGES.projects.path) return "projects";
  if (isBlogPath(path)) return "blog";
  return "home";
};

const pathOfPage = (id: PageId) =>
  id === "blog" ? getBlogPath() : PAGES[id].path;

export const App = () => {
  const mainRef = useRef<HTMLElement>(null);
  const pageRefs = useRef(new Map<PageId, HTMLElement>());
  const { data: pageIds, isPending } = useQuery(pagesQuery);
  const { data: projects, isLoading: projectsLoading } = useQuery({
    ...projectsQuery,
    enabled: pageIds?.includes("projects") ?? false,
  });
  const hasProjects = (projects?.length ?? 0) > 0;
  const pages = (pageIds ?? HOME_ONLY).filter(
    (id) => id !== "projects" || hasProjects,
  );
  const pageKey = pages.join();
  const phonePages: PageId[] = ["home", ...pages.filter((id) => id !== "home")];

  const scrollToPage = (id: PageId, behavior: ScrollBehavior) =>
    (pageRefs.current.get(id) ?? pageRefs.current.get("home"))?.scrollIntoView({
      behavior,
      block: "start",
      inline: "start",
    });

  useLayoutEffect(() => {
    scrollToPage(pageOfPath(window.location.pathname), "instant");
  }, [pageKey]);

  useEffect(() => {
    const onPopState = () =>
      scrollToPage(pageOfPath(window.location.pathname), "instant");
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, []);

  const waiting = isPending || projectsLoading;
  useEffect(() => {
    const main = mainRef.current;
    if (waiting || !main) return;
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.intersectionRatio < VISIBLE_SHARE) continue;
          const id = [...pageRefs.current].find(
            ([, element]) => element === entry.target,
          )?.[0];
          const path = id && pathOfPage(id);
          if (path && path !== window.location.pathname)
            window.history.replaceState(null, "", path);
        }
      },
      { root: main, threshold: VISIBLE_SHARE },
    );
    for (const element of pageRefs.current.values()) observer.observe(element);
    return () => observer.disconnect();
  }, [pageKey, waiting]);

  const linkTo = (id: PageId | undefined) =>
    id && {
      label: id,
      href: PAGES[id].path,
      onOpen: () => scrollToPage(id, "smooth"),
    };

  const above = (id: PageId) => linkTo(phonePages[phonePages.indexOf(id) - 1]);
  const below = (id: PageId) => linkTo(phonePages[phonePages.indexOf(id) + 1]);

  return (
    <div className="h-dvh">
      <Background />
      <main
        ref={mainRef}
        className="relative flex h-full snap-y snap-mandatory [scrollbar-width:none] flex-col overflow-y-auto md:snap-x md:flex-row md:overflow-x-auto md:overflow-y-hidden"
      >
        {pages.map((id, index) => (
          <div
            key={id}
            ref={(element) => {
              if (element) pageRefs.current.set(id, element);
              return () => {
                pageRefs.current.delete(id);
              };
            }}
            className={`flex h-full w-full shrink-0 snap-center flex-col ${id === "home" ? "max-md:order-first" : ""}`}
          >
            <PageArrowLink link={above(id)} direction="up" />
            <Header
              title={PAGES[id].title}
              previous={linkTo(pages[index - 1])}
              next={linkTo(pages[index + 1])}
            />
            <div className="min-h-0 flex-1">
              {id === "projects" && <Projects />}
              {id === "home" && <Home />}
              {id === "blog" && <Blog />}
            </div>
            <PageArrowLink link={below(id)} direction="down" />
            {id === phonePages.at(-1) && <Footer className="md:hidden" />}
          </div>
        ))}
      </main>
      <Footer className="pointer-events-none fixed inset-x-0 bottom-0 max-md:hidden [&>*]:pointer-events-auto" />
    </div>
  );
};
