import { queryOptions } from "@tanstack/react-query";

export type ProfileIcon = {
  id: string;
  name: string;
};

type ProfileSection = {
  title: string;
  html: string;
  icons: ProfileIcon[];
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

export const profileQuery = queryOptions({
  queryKey: ["profile"],
  queryFn: getProfile,
});
