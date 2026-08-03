import { keepPreviousData } from "@tanstack/react-query";
import type { ApiMeta } from "../types/api";

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api";
export const REFRESH_INTERVAL_MS = 15000;
export const REFRESH_INTERVAL_SECONDS = REFRESH_INTERVAL_MS / 1000;

export type ApiSuccess<T, TMeta = ApiMeta> = {
  data: T;
  meta?: TMeta;
};

export type ApiError = {
  error: {
    code: string;
    message: string;
  };
};

export async function getJSON<T, TMeta = ApiMeta>(path: string): Promise<ApiSuccess<T, TMeta>> {
  const response = await fetch(`${API_BASE_URL}${path}`);
  if (!response.ok) {
    try {
      const payload = (await response.json()) as ApiError;
      throw new Error(payload.error.message);
    } catch {
      throw new Error("Unable to load data. Check that the backend is running.");
    }
  }

  return (await response.json()) as ApiSuccess<T, TMeta>;
}

export async function getData<T>(path: string): Promise<T> {
  return (await getJSON<T>(path)).data;
}

export function buildPath(path: string, params: Record<string, string | number | undefined>) {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === "") {
      continue;
    }
    search.set(key, String(value));
  }

  const query = search.toString();
  return query ? `${path}?${query}` : path;
}

export const liveQueryOptions = {
  refetchInterval: REFRESH_INTERVAL_MS,
  refetchOnWindowFocus: true,
  placeholderData: keepPreviousData
} as const;
