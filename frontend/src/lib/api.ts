import { queryOptions } from "@tanstack/react-query";

export type PageId = "projects" | "home" | "blog";

export type ProfileIcon = {
  id: string;
  name: string;
};

type ProfileSection = {
  title: string;
  html: string;
  icons: ProfileIcon[];
};

type ProjectPicture = {
  url: string;
  alt: string;
};

export type Project = {
  id: string;
  title: string;
  about: string | null;
  repoUrl: string;
  previewUrl: string | null;
  image: ProjectPicture | null;
};

export type BlogSummary = {
  slug: string;
  title: string;
  date: string;
  summary: string;
};

type BlogPage = {
  posts: BlogSummary[];
  total: number;
};

type BlogPost = BlogSummary & {
  html: string;
};

export class ApiError extends Error {
  readonly status: number;

  constructor(path: string, status: number) {
    super(`GET ${path} failed with status ${status}`);
    this.status = status;
  }
}

const get = async <T>(path: string): Promise<T> => {
  const response = await fetch(path);
  if (!response.ok) throw new ApiError(path, response.status);
  return (await response.json()) as T;
};

const getPages = () => get<PageId[]>("/api/pages");

const getProfile = () => get<ProfileSection[]>("/api/profile");

const getProjects = () => get<Project[]>("/api/projects");

export const getBlogPosts = (page: number, size: number) =>
  get<BlogPage>(`/api/blog?page=${page}&size=${size}`);

const getBlogPost = (slug: string) =>
  get<BlogPost>(`/api/blog/${encodeURIComponent(slug)}`);

export const pagesQuery = queryOptions({
  queryKey: ["pages"],
  queryFn: getPages,
});

export const profileQuery = queryOptions({
  queryKey: ["profile"],
  queryFn: getProfile,
});

export const projectsQuery = queryOptions({
  queryKey: ["projects"],
  queryFn: getProjects,
});

export const blogPostQuery = (slug: string) =>
  queryOptions({
    queryKey: ["blog", "posts", slug],
    queryFn: () => getBlogPost(slug),
  });
