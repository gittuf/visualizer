import type { Commit } from "./types"

const DEFAULT_API_BASE_URL = "http://localhost:8080"

// Allow overriding the backend URL via environment variable (build-time
// inlined by Next.js for NEXT_PUBLIC_* vars). Falls back to the backend's
// actual default port 8080.
const API_BASE_URL = (
  process.env.NEXT_PUBLIC_API_BASE_URL?.trim() || DEFAULT_API_BASE_URL
).replace(/\/+$/, "")

export async function mockFetchCommits(pathOrUrl: string): Promise<Commit[]> {
  const isRemote = pathOrUrl.startsWith("http")
  const endpoint = isRemote ? "/commits" : "/commits-local"

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(isRemote ? { url: pathOrUrl } : { path: pathOrUrl }),
  })

  if (!response.ok) {
    const error = await response.json()
    throw new Error(error.error || "Failed to fetch commits")
  }

  return response.json()
}

export async function mockFetchMetadata(
  pathOrUrl: string,
  commit: string,
  file: string
): Promise<unknown> {
  const isRemote = pathOrUrl.startsWith("http")
  const endpoint = isRemote ? "/metadata" : "/metadata-local"

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(isRemote
      ? { url: pathOrUrl, commit, file }
      : { path: pathOrUrl, commit, file }),
  })

  if (!response.ok) {
    const error = await response.json()
    throw new Error(error.error || "Failed to fetch metadata")
  }

  return response.json()
}
