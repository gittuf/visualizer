import type { RepositoryInfo } from "./repository-handler"

export const REMOTE_REPOSITORY_HOSTS = {
  "github.com": "GitHub",
  "gitlab.com": "GitLab",
  "bitbucket.org": "Bitbucket",
} as const

export type RemoteRepositoryPlatform =
  (typeof REMOTE_REPOSITORY_HOSTS)[keyof typeof REMOTE_REPOSITORY_HOSTS]

export type ParsedRemoteRepositoryResult =
  | {
      ok: true
      repository: RepositoryInfo
      platform: RemoteRepositoryPlatform
      normalizedUrl: string
    }
  | {
      ok: false
      error: string
    }

export type ParsedLocalRepositoryResult =
  | {
      ok: true
      repository: RepositoryInfo
    }
  | {
      ok: false
      error: string
    }

/**
 * Validates and normalizes a remote Git repository URL for supported hosts.
 */
export function parseRemoteRepositoryInput(rawUrl: string): ParsedRemoteRepositoryResult {
  const trimmed = rawUrl.trim()
  if (!trimmed) {
    return { ok: false, error: "Please enter a repository URL." }
  }

  const candidateUrl = /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`

  let parsedUrl: URL
  try {
    parsedUrl = new URL(candidateUrl)
  } catch {
    return { ok: false, error: "Please enter a valid URL." }
  }

  const normalizedHost = parsedUrl.hostname.toLowerCase()
  if (!(normalizedHost in REMOTE_REPOSITORY_HOSTS)) {
    return {
      ok: false,
      error: "Please enter a GitHub, GitLab, or Bitbucket repository URL.",
    }
  }

  const pathSegments = parsedUrl.pathname.split("/").filter(Boolean)
  if (pathSegments.length < 2) {
    return {
      ok: false,
      error: "Please enter a full repository URL (for example, github.com/owner/repository).",
    }
  }

  const rawRepoSegment = pathSegments[pathSegments.length - 1]
  const repoName = rawRepoSegment.replace(/\.git$/i, "")
  if (!repoName) {
    return {
      ok: false,
      error: "Please enter a valid repository name in the URL.",
    }
  }

  const normalizedUrl = `${parsedUrl.origin}/${pathSegments.join("/")}`
  const platform =
    REMOTE_REPOSITORY_HOSTS[normalizedHost as keyof typeof REMOTE_REPOSITORY_HOSTS]

  return {
    ok: true,
    platform,
    normalizedUrl,
    repository: {
      type: "remote",
      path: normalizedUrl,
      name: repoName,
    },
  }
}

/**
 * Validates a local repository path and derives its display name across POSIX and Windows paths.
 */
export function parseLocalRepositoryInput(rawPath: string): ParsedLocalRepositoryResult {
  const trimmed = rawPath.trim()
  if (!trimmed) {
    return { ok: false, error: "Please enter a local repository path." }
  }

  const withoutTrailingSeparators = trimmed.replace(/[\\/]+$/, "")
  const name = withoutTrailingSeparators.split(/[\\/]/).filter(Boolean).pop() || "Local Repo"

  return {
    ok: true,
    repository: {
      type: "local",
      path: trimmed,
      name,
    },
  }
}
