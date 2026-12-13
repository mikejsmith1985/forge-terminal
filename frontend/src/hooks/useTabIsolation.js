// Hook that owns per-tab isolation on the client: it binds the active tab to its repository,
// tracks whether the tab runs in its own git worktree, and offers (never forces) isolation.
import { useState, useRef, useCallback, useEffect } from 'react'

// Binds a tab to its repository. Recovery-first: it re-attaches to a recorded worktree or stays
// on the main checkout, and never creates a worktree (specs/013).
const BIND_ENDPOINT = '/api/sdd/bind'
// The explicit "isolate this tab" endpoint — the ONLY path that creates a worktree (specs/013 US3).
const WORKTREE_ENDPOINT = '/api/sdd/worktree'
// One-time page-reload recovery of the tab's worktree binding; never polled.
const STATUS_ENDPOINT = '/api/sdd/status'
// Live status broadcast; this hook reads only its worktree binding.
const STATUS_MESSAGE_TYPE = 'SDD_PHASE_STATUS'
// Pushed when another active session already works in this repo, offering isolation.
const COLLISION_MESSAGE_TYPE = 'SDD_WORKTREE_COLLISION'
const NOT_ISOLATED = Object.freeze({ isolated: false })

/** Returns the binding when it describes an isolated worktree, otherwise null. */
function toIsolatedBinding(candidate) {
  return candidate?.isolated ? candidate : null
}

/** Parses a raw socket frame, returning null for anything that is not JSON. */
function parseSocketFrame(rawData) {
  try {
    return JSON.parse(rawData)
  } catch {
    return null // not our message; the shared socket also carries other traffic
  }
}

/** POSTs JSON to a same-origin endpoint and returns the parsed reply, or null on failure. */
async function postJson(endpoint, body) {
  const response = await fetch(endpoint, {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  return response.ok ? response.json() : null
}

/**
 * Resets the tab's isolation state when the active tab changes, then restores its worktree
 * binding once from the status endpoint (page-reload recovery; never polled).
 */
function useBindingRecovery({ activeSessionId, currentSessionRef, setIsBound, setBinding, setCollisionPrompt }) {
  useEffect(() => {
    currentSessionRef.current = activeSessionId
    setIsBound(false)
    setBinding(null)
    setCollisionPrompt(null)
    if (!activeSessionId) return
    fetch(`${STATUS_ENDPOINT}?sessionId=${encodeURIComponent(activeSessionId)}`, { credentials: 'same-origin' })
      .then((response) => (response.ok ? response.json() : null))
      .then((data) => {
        if (currentSessionRef.current !== activeSessionId) return
        const recoveredBinding = toIsolatedBinding(data?.binding)
        if (recoveredBinding) setBinding(recoveredBinding)
      })
      .catch(() => {}) // best-effort; live socket messages keep the binding current
  }, [activeSessionId, currentSessionRef, setIsBound, setBinding, setCollisionPrompt])
}

/**
 * Binds the active tab to its repository once its working directory is known. The bind never
 * creates a worktree; it re-attaches to a recorded one or stays on the main checkout.
 */
function useRepositoryBind({ activeSessionId, repoRoot, currentSessionRef, onNoticeRef, setIsBound, setBinding }) {
  const lastBindKeyRef = useRef(null)
  useEffect(() => {
    const bindKey = `${activeSessionId}:${repoRoot}`
    if (!activeSessionId || !repoRoot || lastBindKeyRef.current === bindKey) return
    lastBindKeyRef.current = bindKey
    postJson(BIND_ENDPOINT, { sessionId: activeSessionId, repoRoot })
      .then((data) => {
        if (!data || currentSessionRef.current !== activeSessionId) return
        setIsBound(true)
        const boundBinding = toIsolatedBinding(data)
        if (boundBinding) setBinding(boundBinding)
        // Recovery fallback (specs/013 FR-005): the recorded worktree was gone, so the tab
        // re-attached to the main checkout. Tell the developer once, never silently.
        if (data.notice) onNoticeRef.current?.(data.notice)
      })
      .catch(() => {}) // best-effort: a failed bind never blocks the terminal
  }, [activeSessionId, repoRoot, currentSessionRef, onNoticeRef, setIsBound, setBinding])
}

/**
 * useTabIsolation tracks per-tab worktree isolation for `activeSessionId`.
 *
 * Returns `isBound` (the tab is attached to a repository, so it can be isolated), `binding`
 * (the isolated worktree, or null on the main checkout), `collisionPrompt` (a pending offer to
 * isolate, or null), `handleWsMessage` to feed raw socket frames in, `requestWorktree` (the
 * explicit isolate action) and `dismissCollision` (declines the offer locally).
 *
 * @param {{ activeSessionId: string, repoRoot: string|null, onNotice?: (text: string) => void }} params
 */
export function useTabIsolation({ activeSessionId, repoRoot, onNotice }) {
  const [isBound, setIsBound] = useState(false)
  const [binding, setBinding] = useState(null)
  const [collisionPrompt, setCollisionPrompt] = useState(null)
  // Guards against a late reply for a tab the developer has already switched away from.
  const currentSessionRef = useRef(activeSessionId)
  const onNoticeRef = useRef(onNotice)
  onNoticeRef.current = onNotice

  useBindingRecovery({ activeSessionId, currentSessionRef, setIsBound, setBinding, setCollisionPrompt })
  useRepositoryBind({ activeSessionId, repoRoot, currentSessionRef, onNoticeRef, setIsBound, setBinding })

  const handleWsMessage = useCallback((rawData) => {
    const message = parseSocketFrame(rawData)
    if (!message || message.sessionId !== activeSessionId) return
    if (message.type === STATUS_MESSAGE_TYPE) {
      setIsBound(true)
      if (message.binding !== undefined) setBinding(toIsolatedBinding(message.binding))
      return
    }
    if (message.type === COLLISION_MESSAGE_TYPE) {
      // The backend only offers isolation to a tab it has bound, so an offer implies a binding.
      setIsBound(true)
      setCollisionPrompt({ repoRoot: message.repoRoot, message: message.message })
    }
  }, [activeSessionId])

  const requestWorktree = useWorktreeRequest({ activeSessionId, setBinding, setCollisionPrompt })
  // Declining keeps the tab on the shared main checkout and creates nothing (specs/013 C11).
  const dismissCollision = useCallback(() => setCollisionPrompt(null), [])

  return { isBound, binding, collisionPrompt, handleWsMessage, requestWorktree, dismissCollision }
}

/** Returns the explicit "isolate this tab" action — the only client path that creates a worktree. */
function useWorktreeRequest({ activeSessionId, setBinding, setCollisionPrompt }) {
  return useCallback(async () => {
    if (!activeSessionId) return NOT_ISOLATED
    try {
      const data = await postJson(WORKTREE_ENDPOINT, { sessionId: activeSessionId })
      if (!data?.isolated) return data ?? NOT_ISOLATED
      setCollisionPrompt(null)
      setBinding(data)
      return data
    } catch {
      return NOT_ISOLATED // best-effort: the tab simply stays on the main checkout
    }
  }, [activeSessionId, setBinding, setCollisionPrompt])
}
