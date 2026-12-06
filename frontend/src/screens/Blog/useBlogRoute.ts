import { useSyncExternalStore } from "react";
import { onPlainClick } from "@/utils/onPlainClick";

const POST_PATH = /^\/blog\/([^/]+)\/?$/;

const slugFromPath = (path: string): string | null => {
  const match = POST_PATH.exec(path);
  if (!match) return null;
  try {
    return decodeURIComponent(match[1]);
  } catch {
    return null;
  }
};

export const isBlogPath = (path: string) => /^\/blog(\/|$)/.test(path);

let blogPath = isBlogPath(window.location.pathname)
  ? window.location.pathname
  : "/blog";
const listeners = new Set<() => void>();

const setBlogPath = (path: string) => {
  blogPath = path;
  for (const listener of listeners) listener();
};

export const getBlogPath = () => blogPath;

const subscribe = (onChange: () => void) => {
  const onPopState = () => {
    if (isBlogPath(window.location.pathname))
      setBlogPath(window.location.pathname);
  };
  listeners.add(onChange);
  window.addEventListener("popstate", onPopState);
  return () => {
    listeners.delete(onChange);
    window.removeEventListener("popstate", onPopState);
  };
};

export const useBlogRoute = (onNavigate: () => void) => {
  const slug = slugFromPath(useSyncExternalStore(subscribe, getBlogPath));

  const linkTo = (target: string | null) => {
    const href = target ? `/blog/${encodeURIComponent(target)}` : "/blog";
    return {
      href,
      onClick: onPlainClick(() => {
        window.history.pushState(null, "", href);
        setBlogPath(href);
        onNavigate();
      }),
    };
  };

  return { slug, linkTo };
};

export type BlogLink = ReturnType<ReturnType<typeof useBlogRoute>["linkTo"]>;
