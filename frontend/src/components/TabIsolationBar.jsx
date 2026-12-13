// A slim strip under the terminal that shows whether this tab runs in its own git worktree
// and lets the developer isolate it. Isolation is always opt-in, never automatic (specs/013).
import './TabIsolationBar.css'

const DEFAULT_COLLISION_TEXT = 'Another tab is already working in this repository.'

/** Shows which isolated worktree branch this tab runs in; nothing on the main checkout. */
function WorktreeIndicator({ binding }) {
  if (!binding?.isolated || !binding.branch) return null
  return (
    <span
      className="tab-isolation__worktree"
      data-testid="tab-isolation-indicator"
      title={binding.worktreePath ? `Isolated worktree: ${binding.worktreePath}` : 'Isolated worktree'}
    >
      ⑂ worktree: {binding.branch}
    </span>
  )
}

/** Offers isolation when another tab already works in this repo; dismissing creates nothing. */
function CollisionPrompt({ prompt, onConfirm, onDismiss }) {
  if (!prompt) return null
  return (
    <div className="tab-isolation__collision" role="status" data-testid="tab-isolation-collision">
      <span aria-hidden="true">⑂</span>
      <span className="tab-isolation__collision-text">{prompt.message || DEFAULT_COLLISION_TEXT}</span>
      <button
        type="button"
        className="tab-isolation__collision-btn tab-isolation__collision-btn--confirm"
        data-testid="tab-isolation-collision-confirm"
        onClick={onConfirm}
      >
        Isolate this tab
      </button>
      <button
        type="button"
        className="tab-isolation__collision-btn tab-isolation__collision-btn--dismiss"
        data-testid="tab-isolation-collision-dismiss"
        onClick={onDismiss}
      >
        Stay shared
      </button>
    </div>
  )
}

/**
 * TabIsolationBar renders the active tab's isolation state. It renders nothing until the tab is
 * attached to a repository, because only then can a worktree be created for it.
 *
 * @param {{
 *   isBound: boolean,
 *   binding: { isolated: boolean, branch?: string, worktreePath?: string } | null,
 *   collisionPrompt: { repoRoot: string, message?: string } | null,
 *   onRequestWorktree: () => void,
 *   onDismissCollision: () => void,
 * }} props
 */
export default function TabIsolationBar({ isBound, binding, collisionPrompt, onRequestWorktree, onDismissCollision }) {
  if (!isBound) return null
  const isIsolated = Boolean(binding?.isolated)
  return (
    <div className="tab-isolation" data-testid="tab-isolation-bar">
      <div className="tab-isolation__row">
        <WorktreeIndicator binding={binding} />
        {!isIsolated && (
          <button
            type="button"
            className="tab-isolation__isolate-btn"
            data-testid="tab-isolation-isolate"
            onClick={onRequestWorktree}
            title="Run this tab in its own isolated git worktree"
          >
            ⑂ Isolate this tab
          </button>
        )}
      </div>
      <CollisionPrompt prompt={collisionPrompt} onConfirm={onRequestWorktree} onDismiss={onDismissCollision} />
    </div>
  )
}
