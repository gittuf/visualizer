import type { Commit, PolicyQueryResult } from "./types"

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "") || "http://localhost:8080"

interface ApiErrorResponse {
  error?: string
  details?: string
}

async function readApiError(response: Response, fallback: string): Promise<Error> {
  const rawBody = await response.text()
  if (!rawBody) {
    return new Error(fallback)
  }

  try {
    const error = JSON.parse(rawBody) as ApiErrorResponse
    const message = [error.error, error.details].filter(Boolean).join(": ")
    return new Error(message || fallback)
  } catch {
    return new Error(rawBody.trim() || fallback)
  }
}

export async function fetchCommits(pathOrUrl: string): Promise<Commit[]> {
  const normalizedTarget = pathOrUrl.trim()
  const isRemote = normalizedTarget.startsWith("http")
  const endpoint = isRemote ? "/commits" : "/commits-local"

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(isRemote ? { url: normalizedTarget } : { path: normalizedTarget }),
  })

  if (!response.ok) {
    throw await readApiError(response, "Failed to fetch commits")
  }

  return response.json()
}

export async function fetchMetadata(
  pathOrUrl: string,
  commit: string,
  file: string
): Promise<unknown> {
  const normalizedTarget = pathOrUrl.trim()
  const isRemote = normalizedTarget.startsWith("http")
  const endpoint = isRemote ? "/metadata" : "/metadata-local"

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(isRemote
      ? { url: normalizedTarget, commit, file }
      : { path: normalizedTarget, commit, file }),
  })

  if (!response.ok) {
    throw await readApiError(response, "Failed to fetch metadata")
  }

  return response.json()
}

export async function queryPolicy(
  pathOrUrl: string,
  commit: string,
  branch: string,
  changedPath: string,
): Promise<PolicyQueryResult> {
  const normalizedTarget = pathOrUrl.trim()
  const isRemote = normalizedTarget.startsWith("http")
  const endpoint = isRemote ? "/policy-query" : "/policy-query-local"

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(isRemote
      ? { url: normalizedTarget, commit, branch, changedPath }
      : { path: normalizedTarget, commit, branch, changedPath }),
  })

  if (!response.ok) {
    throw await readApiError(response, "Failed to query policy")
  }

  return response.json()
}
