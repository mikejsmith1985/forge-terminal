// Tests for the tab isolation strip: worktree indicator, the explicit isolate control and the
// opt-in collision offer.
import { render, screen, fireEvent } from '@testing-library/react'

import TabIsolationBar from './TabIsolationBar'

const ISOLATED_BINDING = {
  isolated: true,
  branch: 'feature/011-worktree-concurrency',
  worktreePath: 'C:/repo/.forge/worktrees/wt1',
}
const COLLISION_PROMPT = { repoRoot: 'C:/repo', message: 'This repository already has an active pipeline.' }

/** Renders the bar with harmless defaults so each test names only what it cares about. */
function renderBar(props = {}) {
  return render(
    <TabIsolationBar
      isBound={props.isBound ?? true}
      binding={props.binding ?? null}
      collisionPrompt={props.collisionPrompt ?? null}
      onRequestWorktree={props.onRequestWorktree ?? vi.fn()}
      onDismissCollision={props.onDismissCollision ?? vi.fn()}
    />,
  )
}

describe('TabIsolationBar', () => {
  it('renders nothing when the tab is not attached to a repository', () => {
    const { container } = renderBar({ isBound: false })
    expect(container).toBeEmptyDOMElement()
  })

  it('shows the worktree branch when the tab runs in an isolated worktree', () => {
    renderBar({ binding: ISOLATED_BINDING })
    const indicator = screen.getByTestId('tab-isolation-indicator')
    expect(indicator).toHaveTextContent('feature/011-worktree-concurrency')
    expect(indicator).toHaveAttribute('title', expect.stringContaining('C:/repo/.forge/worktrees/wt1'))
  })

  it('offers the isolate control when the tab is on the main checkout', () => {
    renderBar({ binding: null })
    expect(screen.queryByTestId('tab-isolation-indicator')).not.toBeInTheDocument()
    expect(screen.getByTestId('tab-isolation-isolate')).toBeInTheDocument()
  })

  it('hides the isolate control once the tab is already isolated', () => {
    renderBar({ binding: ISOLATED_BINDING })
    expect(screen.queryByTestId('tab-isolation-isolate')).not.toBeInTheDocument()
  })

  it('clicking the isolate control calls onRequestWorktree', () => {
    const onRequestWorktree = vi.fn()
    renderBar({ onRequestWorktree })
    fireEvent.click(screen.getByTestId('tab-isolation-isolate'))
    expect(onRequestWorktree).toHaveBeenCalledTimes(1)
  })

  it('shows the collision offer when one is pending, and none otherwise', () => {
    const { rerender } = renderBar({ collisionPrompt: COLLISION_PROMPT })
    expect(screen.getByTestId('tab-isolation-collision')).toHaveTextContent('already has an active pipeline')

    rerender(<TabIsolationBar isBound binding={null} collisionPrompt={null} onRequestWorktree={vi.fn()} onDismissCollision={vi.fn()} />)
    expect(screen.queryByTestId('tab-isolation-collision')).not.toBeInTheDocument()
  })

  it('confirming the offer isolates; "Stay shared" dismisses it', () => {
    const onRequestWorktree = vi.fn()
    const onDismissCollision = vi.fn()
    renderBar({ collisionPrompt: COLLISION_PROMPT, onRequestWorktree, onDismissCollision })

    fireEvent.click(screen.getByTestId('tab-isolation-collision-confirm'))
    expect(onRequestWorktree).toHaveBeenCalledTimes(1)
    fireEvent.click(screen.getByTestId('tab-isolation-collision-dismiss'))
    expect(onDismissCollision).toHaveBeenCalledTimes(1)
  })
})
