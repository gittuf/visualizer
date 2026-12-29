"use client"

import { useCallback, useEffect, useState } from "react"
import { buildVisualizerDataFromBackend } from "@/lib/backend-visualizer-data"
import { demoVisualizerData } from "@/lib/demo-visualizer-fixture"
import type { DemoVisualizerData } from "@/lib/demo-visualizer.types"
import { RepositoryHandler, type RepositoryInfo } from "@/lib/repository-handler"

const repositorySessionKey = "visualizer:repository-session"

interface PersistedRepositorySession {
  repository: RepositoryInfo
  isDemo?: boolean
}

function parsePersistedSession(raw: string): PersistedRepositorySession | null {
  const parsed = JSON.parse(raw) as Partial<PersistedRepositorySession> & Partial<RepositoryInfo>
  if (parsed.repository && typeof parsed.repository.path === "string") {
    return { repository: parsed.repository, isDemo: Boolean(parsed.isDemo) }
  }
  if (typeof parsed.path === "string" && typeof parsed.name === "string" && parsed.type) {
    return { repository: parsed as RepositoryInfo, isDemo: false }
  }
  return null
}

export function useRepositorySession() {
  const [isBootstrapping, setIsBootstrapping] = useState(true)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState("")
  const [pendingRepository, setPendingRepository] = useState<RepositoryInfo | null>(null)
  const [currentRepository, setCurrentRepository] = useState<RepositoryInfo | null>(null)
  const [currentRepositoryData, setCurrentRepositoryData] = useState<DemoVisualizerData | null>(null)
  const [isDemoSession, setIsDemoSession] = useState(false)
  const [repositoryHandler] = useState(() => new RepositoryHandler())
  const showRepositorySelector = !isBootstrapping && !currentRepositoryData

  const persistRepositorySession = useCallback((repository: RepositoryInfo | null, isDemo = false) => {
    if (typeof window === "undefined") return

    if (!repository) {
      window.localStorage.removeItem(repositorySessionKey)
      return
    }

    const payload: PersistedRepositorySession = { repository, isDemo }
    window.localStorage.setItem(repositorySessionKey, JSON.stringify(payload))
  }, [])

  const handleTryDemo = useCallback(async (onSuccess?: () => void) => {
    const demoRepository: RepositoryInfo = demoVisualizerData.repository

    setPendingRepository(demoRepository)
    setCurrentRepository(demoRepository)
    setCurrentRepositoryData(demoVisualizerData)
    setIsDemoSession(true)
    setIsLoading(true)
    setError("")

    try {
      await repositoryHandler.setRepository(demoRepository)
      persistRepositorySession(demoRepository, true)
      if (onSuccess) onSuccess()
    } catch (err) {
      setError(`Failed to load demo data: ${err instanceof Error ? err.message : "Unknown error"}`)
    } finally {
      setPendingRepository(null)
      setIsLoading(false)
    }
  }, [persistRepositorySession, repositoryHandler])

  const handleRepositorySelect = useCallback(async (repoInfo: RepositoryInfo, onSuccess?: () => void) => {
    setPendingRepository(repoInfo)
    setCurrentRepository(null)
    setCurrentRepositoryData(null)
    setIsDemoSession(false)
    setIsLoading(true)
    setError("")

    try {
      await repositoryHandler.setRepository(repoInfo)
      const commits = await repositoryHandler.fetchCommits()
      const workspaceData = await buildVisualizerDataFromBackend(
        repoInfo,
        commits,
        (commitHash) => repositoryHandler.fetchPolicySnapshot(commitHash),
      )
      setCurrentRepository(repoInfo)
      setCurrentRepositoryData(workspaceData)
      persistRepositorySession(repoInfo, false)
      if (onSuccess) onSuccess()
    } catch (err) {
      setCurrentRepository(null)
      setCurrentRepositoryData(null)
      setError(`Failed to connect to repository: ${err instanceof Error ? err.message : "Unknown error"}`)
    } finally {
      setPendingRepository(null)
      setIsLoading(false)
    }
  }, [persistRepositorySession, repositoryHandler])

  const handleRepositoryRefresh = async () => {
    if (!currentRepository) return
    if (isDemoSession) {
      setCurrentRepositoryData(demoVisualizerData)
      setError("")
      return
    }

    setIsLoading(true)
    setError("")

    try {
      repositoryHandler.clearCommitsCache()
      const commits = await repositoryHandler.fetchCommits()
      const workspaceData = await buildVisualizerDataFromBackend(
        currentRepository,
        commits,
        (commitHash) => repositoryHandler.fetchPolicySnapshot(commitHash),
        currentRepositoryData?.metadataByCommit,
      )
      setCurrentRepositoryData(workspaceData)
    } catch (err) {
      setError(`Failed to refresh repository data: ${err instanceof Error ? err.message : "Unknown error"}`)
    } finally {
      setIsLoading(false)
    }
  }

  const handleDisconnect = () => {
    setIsLoading(false)
    setError("")
    setPendingRepository(null)
    setCurrentRepository(null)
    setCurrentRepositoryData(null)
    setIsDemoSession(false)
    persistRepositorySession(null)
  }

  useEffect(() => {
    const savedRepository = window.localStorage.getItem(repositorySessionKey)

    if (!savedRepository) {
      queueMicrotask(() => {
        setIsBootstrapping(false)
      })
      return
    }

    try {
      const session = parsePersistedSession(savedRepository)
      if (!session) {
        window.localStorage.removeItem(repositorySessionKey)
        queueMicrotask(() => {
          setIsBootstrapping(false)
        })
        return
      }

      queueMicrotask(() => {
        const restore = session.isDemo
          ? handleTryDemo()
          : handleRepositorySelect(session.repository)
        void restore.finally(() => {
          setIsBootstrapping(false)
        })
      })
    } catch {
      window.localStorage.removeItem(repositorySessionKey)
      queueMicrotask(() => {
        setIsBootstrapping(false)
      })
    }
  }, [handleRepositorySelect, handleTryDemo])

  return {
    currentRepositoryData,
    isBootstrapping,
    isLoading,
    error,
    pendingRepository,
    currentRepository,
    showRepositorySelector,
    handleDisconnect,
    handleTryDemo,
    handleRepositorySelect,
    handleRepositoryRefresh,
  }
}
