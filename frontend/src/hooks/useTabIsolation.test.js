// Tests for the tab isolation hook: it binds the active tab to its repository, tracks
// whether the tab runs in its own git worktree, and offers (never forces) isolation.
import { act, renderHook, waitFor } from '@testing-library/react'

import { useTabIsolation } from './useTabIsolation'

const ACTIVE_SESSION_ID = 'tab-3-abc123'
const OTHER_SESSION_ID = 'tab-9-other'
const REPO_ROOT = 'C:/repo'
const ISOLATED_BINDING = {
  isolated: true,
  worktreePath: 'C:/repo/.forge/worktrees/wt1',
  branch: 'forge/wt-1',
}

/** Builds a fetch stub that answers each endpoint with the given JSON body. */
function stubFetchByEndpoint(bodiesByEndpoint) {
  return vi.spyOn(global, 'fetch').mockImplementation(async (url) => {
    const endpoint = Object.keys(bodiesByEndpoint).find((prefix) => String(url).startsWith(prefix))
    if (!endpoint) return { ok: false, status: 404, json: async () => null }
    return { ok: true, json: async () => bodiesByEndpoint[endpoint] }
  })
}

const buildCollisionMessage = (overrides = {}) =>
  JSON.stringify({
    type: 'SDD_WORKTREE_COLLISION',
    sessionId: ACTIVE_SESSION_ID,
    repoRoot: REPO_ROOT,
    message: 'This repository already has an active pipeline.',
    ...overrides,
  })

const buildStatusMessage = (overrides = {}) =>
  JSON.stringify({
    type: 'SDD_PHASE_STATUS',
    sessionId: ACTIVE_SESSION_ID,
    phases: [],
    binding: ISOLATED_BINDING,
    ...overrides,
  })

describe('useTabIsolation', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('binds the tab to its repository and reports it as bound', async () => {
    const fetchSpy = stubFetchByEndpoint({ '/api/sdd/bind': { status: 'bound' }, '/api/sdd/status': {} })

    const { result } = renderHook(() =>
      useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: REPO_ROOT }),
    )

    await waitFor(() => expect(result.current.isBound).toBe(true))
    const bindCall = fetchSpy.mock.calls.find(([url]) => url === '/api/sdd/bind')
    expect(JSON.parse(bindCall[1].body)).toEqual({ sessionId: ACTIVE_SESSION_ID, repoRoot: REPO_ROOT })
    expect(result.current.binding).toBeNull()
  })

  it('takes the worktree binding from the bind reply when the tab is already isolated', async () => {
    stubFetchByEndpoint({ '/api/sdd/bind': { status: 'bound', ...ISOLATED_BINDING }, '/api/sdd/status': {} })

    const { result } = renderHook(() =>
      useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: REPO_ROOT }),
    )

    await waitFor(() => expect(result.current.binding).toMatchObject({ branch: 'forge/wt-1' }))
  })

  it('passes a recovery notice from the bind reply to onNotice', async () => {
    stubFetchByEndpoint({ '/api/sdd/bind': { status: 'bound', notice: 'Worktree was gone' }, '/api/sdd/status': {} })
    const onNotice = vi.fn()

    renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: REPO_ROOT, onNotice }))

    await waitFor(() => expect(onNotice).toHaveBeenCalledWith('Worktree was gone'))
  })

  it('stays unbound when the tab has no working directory yet', () => {
    const fetchSpy = stubFetchByEndpoint({ '/api/sdd/status': {} })

    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    expect(result.current.isBound).toBe(false)
    expect(fetchSpy.mock.calls.some(([url]) => url === '/api/sdd/bind')).toBe(false)
  })

  it('tracks the worktree binding from a status message for the active tab', () => {
    stubFetchByEndpoint({})
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    act(() => result.current.handleWsMessage(buildStatusMessage()))

    expect(result.current.binding).toMatchObject({ branch: 'forge/wt-1' })
    expect(result.current.isBound).toBe(true)
  })

  it('clears the binding when a status message reports the tab is not isolated', () => {
    stubFetchByEndpoint({})
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    act(() => result.current.handleWsMessage(buildStatusMessage()))
    act(() => result.current.handleWsMessage(buildStatusMessage({ binding: { isolated: false } })))

    expect(result.current.binding).toBeNull()
  })

  it('ignores status and collision messages for another tab', () => {
    stubFetchByEndpoint({})
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    act(() => result.current.handleWsMessage(buildStatusMessage({ sessionId: OTHER_SESSION_ID })))
    act(() => result.current.handleWsMessage(buildCollisionMessage({ sessionId: OTHER_SESSION_ID })))

    expect(result.current.binding).toBeNull()
    expect(result.current.collisionPrompt).toBeNull()
  })

  it('ignores malformed JSON and unrelated message types without throwing', () => {
    stubFetchByEndpoint({})
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    act(() => result.current.handleWsMessage('{not valid json'))
    act(() => result.current.handleWsMessage(JSON.stringify({ type: 'SDD_PHASE_GATE', sessionId: ACTIVE_SESSION_ID })))

    expect(result.current.binding).toBeNull()
    expect(result.current.collisionPrompt).toBeNull()
  })

  it('shows a collision offer for the active tab and dismisses it with no side effect', () => {
    const fetchSpy = stubFetchByEndpoint({})
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    act(() => result.current.handleWsMessage(buildCollisionMessage()))
    expect(result.current.collisionPrompt).toMatchObject({ repoRoot: REPO_ROOT })

    const callCountBeforeDismiss = fetchSpy.mock.calls.length
    act(() => result.current.dismissCollision())
    expect(result.current.collisionPrompt).toBeNull()
    expect(fetchSpy.mock.calls.length).toBe(callCountBeforeDismiss)
  })

  it('requestWorktree POSTs to the worktree endpoint, records the binding and clears the offer', async () => {
    const fetchSpy = stubFetchByEndpoint({ '/api/sdd/worktree': ISOLATED_BINDING, '/api/sdd/status': {} })
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))
    act(() => result.current.handleWsMessage(buildCollisionMessage()))

    let response
    await act(async () => {
      response = await result.current.requestWorktree()
    })

    const worktreeCall = fetchSpy.mock.calls.find(([url]) => url === '/api/sdd/worktree')
    expect(worktreeCall[1].method).toBe('POST')
    expect(JSON.parse(worktreeCall[1].body)).toEqual({ sessionId: ACTIVE_SESSION_ID })
    expect(response).toMatchObject({ isolated: true })
    expect(result.current.collisionPrompt).toBeNull()
    expect(result.current.binding).toMatchObject({ branch: 'forge/wt-1' })
  })

  it('requestWorktree reports not isolated when the backend refuses', async () => {
    vi.spyOn(global, 'fetch').mockResolvedValue({ ok: false, status: 409, json: async () => null })
    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    let response
    await act(async () => {
      response = await result.current.requestWorktree()
    })

    expect(response).toEqual({ isolated: false })
    expect(result.current.binding).toBeNull()
  })

  it('restores the binding from the status endpoint after a reload', async () => {
    stubFetchByEndpoint({ '/api/sdd/status': { binding: ISOLATED_BINDING } })

    const { result } = renderHook(() => useTabIsolation({ activeSessionId: ACTIVE_SESSION_ID, repoRoot: null }))

    await waitFor(() => expect(result.current.binding).toMatchObject({ branch: 'forge/wt-1' }))
  })

  it('resets the binding and offer when the active tab changes', async () => {
    stubFetchByEndpoint({})
    const { result, rerender } = renderHook(
      ({ sessionId }) => useTabIsolation({ activeSessionId: sessionId, repoRoot: null }),
      { initialProps: { sessionId: ACTIVE_SESSION_ID } },
    )
    act(() => result.current.handleWsMessage(buildStatusMessage()))
    act(() => result.current.handleWsMessage(buildCollisionMessage()))

    rerender({ sessionId: OTHER_SESSION_ID })

    expect(result.current.binding).toBeNull()
    expect(result.current.collisionPrompt).toBeNull()
    expect(result.current.isBound).toBe(false)
  })
})
