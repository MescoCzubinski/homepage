import { queryOptions } from "@tanstack/react-query";

export type PageId = "projects" | "home";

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

const getProfile = () => get<ProfileSection[]>("/api/profile");

const getProjects = () => get<Project[]>("/api/projects");

export const profileQuery = queryOptions({
  queryKey: ["profile"],
  queryFn: getProfile,
});

export const projectsQuery = queryOptions({
  queryKey: ["projects"],
  queryFn: getProjects,
});
