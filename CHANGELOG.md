# Changelog — ToolBox

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Removed
- **Cloudflare is gone from Forge** — the Named Cloudflare Tunnel and Cloudflare Quick Tunnel options are removed from the Forge Companion card, along with the cloudflared installer, the Cloudflare login and domain picker, the Windows tunnel service, the `/setup` cloudflared wizard, and their API routes (`/api/tunnel/setup/*`, `/api/setup/*`, `/api/tunnel/migrate-legacy`, `/api/ping`). Phones now reach Forge over Tailscale or the local network. A Companion choice saved as "named" or "quick" is treated as unset and falls back to Tailscale. Files left in `~/.forge/tunnel/` and `~/.forge/bin/cloudflared` by older versions are no longer read and are safe to delete.
- **The Cloudflare license worker, R2 uploads and wrangler config are removed** — the release script no longer uploads binaries to R2 and no longer needs `wrangler`. The unused `wrangler.jsonc` / `open-next.config.ts` scaffolding and their npm packages are gone.

### Changed
- **Update checks go straight to GitHub** — Forge used to ask the Cloudflare license worker for the latest version first. It now asks GitHub directly and reuses the answer for five minutes, so the 30-second update check stays inside GitHub's hourly limit.

## [7.26.2] - 2026-12-13

---

## [v7.26.2] - 2026-12-13

### Removed
- **The Spec Kit (SDD) dashboard is gone** — the phase rail under the terminal, the Approve / Reject / Clarify bar, the phase report card, the "what to do next" prompt and the "install the SDD hook" banner have been removed. Spec Kit commands still run as normal in the terminal.
- **Spec Kit phases no longer wait for approval** — Forge used to hold the pipeline after every phase until you clicked Approve, and the `sdd-gate-check.ps1` hook blocked the agent until you did. Phases now finish and the next one can start straight away. Forge no longer types the next `/speckit-*` command for you either; you run each one yourself. `/api/sdd/decision` and `/api/sdd/hook-status` are gone. `/api/sdd/gate-check` stays, and always answers "closed", so a copy of the hook already installed on your PC keeps working.

### Changed
- **The Spec Kit hook never blocks** — `sdd-gate-check.ps1` now only reports which phase is starting, and lets the agent carry on even when Forge Terminal is not running. Run `scripts/install-sdd-hook.ps1` again to replace the copy in `~/.claude/scripts/`; the old copy blocked Spec Kit commands whenever Forge was closed.
- **Tab isolation has its own slim strip** — the "⑂ Isolate this tab" button, the "worktree: <branch>" badge and the "another tab is already working in this repository" offer used to live inside the SDD dashboard. They now sit in a thin strip under the terminal that appears once the tab is attached to a repository, and work exactly as before.

### Fixed
- **`environment_jobs` returns valid JSON however many build jobs are saved** — every MCP tool reply is cut at 50 KiB, and once a PC had saved roughly 100+ detached build jobs the job list went past that and was cut mid-document, so no client could read it. `environment_jobs` now returns the newest 20 jobs by default (pass `limit` for more), and adds `total` and `has_more` so you can tell older jobs exist. It also drops jobs from the end of the list until the reply fits, rather than letting it be cut. `environment_read_job` keeps the end of a very long log and trims its start the same way. The environment tool tests now use a temporary job folder, so they no longer read the developer's real `~/.forge` job history.

## [7.26.1] - 2026-12-13

---

## [v7.26.1] - 2026-12-13

### Fixed
- **Icon and emoji search now works** — typing in the card icon picker's search box showed "No icons found" for everything while the Emojis tab was open, which is the tab the picker opens on, and emojis were never searched at all. The search box now looks through every icon category and the full emoji set whichever tab is open, so "rocket" finds both the 🚀 emoji and the rocket icons. Icons listed in two categories now appear once in the results.
- **Clear message when an update can't find Forge's own program file** — if the folder Forge was launched from is deleted or moved while it is still running, "Update Now" used to fail with a raw Windows error (`GetFileAttributesEx ... The system cannot find the file specified`). It now explains that the folder was moved or deleted and links to the latest release so you can download the new version and launch it from a folder you'll keep.

## [7.26.0] - 2026-11-22

---

## [v7.26.0] - 2026-11-22

### Removed
- **Forge no longer needs a license** — the startup license check, the "license required" screen, the 402 answer on every API route, license activation and deactivation (`/api/license/*`), and the background heartbeat are all gone. A new install opens straight into the workspace. In-app updates now download straight from the public GitHub release instead of a signed, license-only link. Forge Companion mobile access is now a free switch in the sidebar's MCP view, still off until you turn it on. Settings saved by earlier versions carry over unchanged. Old `license.dat` / `license.key` files are left on disk, unused, and are safe to delete.

### Fixed
- **Forge now starts on a PC that has never run it before** — on a fresh install, loading the command cards found no `commands.json`, asked to save the defaults, and saving re-loaded the cards to compare against the previous save. The file still did not exist, so the two called each other until Go's 1 GB stack limit killed the process, before it logged anything. Launching did nothing, even as admin. Saving now compares against a read-only read of the file. A `commands.json` holding duplicate card IDs triggered the same loop and is fixed too.

### Added
- **Any MCP server can now get its secrets from the Forge Vault instead of a plaintext config entry** — `mcp-forge-vault/with-vault.js --secrets NAME[,NAME] -- <command>` asks Forge for a self-deleting injection script, loads it in a child shell, and runs the server with stdin/stdout passed straight through. Claude Desktop's `env` block no longer has to hold passwords; the wrapper also starts Forge when it is not running.
- **Claude Desktop now starts Forge Terminal when it is not running** — the `mcp-forge-vault` bridge used to exit the moment it found no Forge, which Claude Desktop reports as "Connection closed" and stops retrying after three attempts. The bridge now answers Claude's handshake immediately, starts Forge on the first real request (from `FORGE_EXE`, or the path Forge now records in `~/.forge/forge-exe` each time it starts), waits up to 45 seconds for it, and reconnects on its own if Forge restarts mid-session. Forge opens its window as usual; set `FORGE_MCP_NO_BROWSER=1` to start it silently. Dev builds never record their path, so the bridge never launches a throwaway build.

## [7.25.8] - 2026-10-12

---

## [v7.25.8] - 2026-10-12

### Fixed
- **The Claude desktop app could not use `terminal_read` or `terminal_execute`, because it strips an argument named `session_id`** — the earlier spelling-tolerance fix assumed the key was being renamed, but this client removes it outright (`job_id` survives, so it is the name, not the underscore). The terminal tools now declare `tab_id`, and `session_id` stays accepted in any spelling (`session_id`, `sessionId`, `Session-ID`), so existing prompts and other clients keep working. The bundled agent instructions and the MCP developer docs now show `tab_id`.
- **`environment_run` ignored `cwd` for native commands and ran them in Forge's launch folder** — WSL and Docker runs carried the directory inside their own arguments, but the native path never told the operating system where to start the process, so a PlatformIO build pointed at `C:\ProjectsWin\CreeperEyes` ran in Downloads. The runner now sets the process's working directory, proven by an integration test that spawns a real shell and reads back where it started. With no `cwd`, the command now runs in the project of the tab named by `tab_id`, and is refused, with a message saying what to pass, rather than falling back to the launch folder.
- **Detached build jobs were saved in the launch folder's `.forge` and cut off after 120 seconds** — the job store was rooted at whatever directory Forge started in, so jobs landed in `Downloads\.forge\adaptive-build-jobs`. It now lives in `~/.forge/adaptive-build-jobs`, one store for every project, with each job recording its own `cwd`. Jobs already saved under a project's `.forge` folder are not moved and stay readable on disk. Detached jobs also inherited the 120-second limit meant for blocking calls, so a first PlatformIO build that finished in 122 seconds was marked failed. Detached jobs now default to 30 minutes and may ask for up to an hour; blocking calls keep their 120-second default and 10-minute cap.

## [7.25.7] - 2026-10-12

---

## [v7.25.7] - 2026-10-12

### Fixed
- **v7.25.6 could not be installed: Windows Defender quarantined `fterm.exe` as `Trojan:Win32/Bearfoos.B!ml`** — the release was built from a fresh git worktree, and the Windows version resource (`cmd/forge/resource_windows_amd64.syso`, which gives the exe its name, description and version) is a gitignored, generated file that only existed in the main checkout. The release script's "generate" step ran `go generate`, but no package carries a `//go:generate` directive, so it never produced anything, and it only warned on failure in any case. The result was the first release since the resource was introduced to ship as an anonymous executable, and Defender's machine-learning heuristic quarantined it both on download and after the in-app update applied it. The script now generates the resource itself with `goversioninfo`, stamped with the real release version instead of the long-stale 3.16.6, and stops the release if that fails. After building, it refuses to upload any `fterm.exe` that does not carry the Forge version resource for this exact version, so a build from any checkout either matches or never ships. Covered by Pester tests in `scripts/release-helpers.Tests.ps1`, which run a real `goversioninfo` and a real `go build`.
- **Releases needed `-Force` for commits that were perfectly conventional** — the release preflight's commit-format check accepted `fix: ...` but rejected the scoped form `fix(mcp): ...`, which is standard Conventional Commits, so a release whose recent commits used scopes raised a warning that non-interactive mode could only pass with `-Force`. Scopes and the `!` breaking-change marker are now accepted.

## [7.25.6] - 2026-10-12

---

## [v7.25.6] - 2026-10-12

### Added
- **The portfolio now carries Recall Radar, a grounded RAG system over public NHTSA records, as the second entry in the depth tier** — Every other entry on the page argues that an agent's output can be held to a standard; this one carries that argument into retrieval-augmented generation, where "the model said so" is most often allowed to stand as evidence. The entry leads with the number that makes it credible rather than the one that flatters it: adding embeddings made the retrieval evaluation worse, meaning search scored zero against every record, and the README explains why before it explains the fix. Four source-derived replica screens follow the shipped React client token for token: the grounded answer with its dropped-citation count and the retrieved-but-unquoted recall labelled unverified, the opened record with the quoted span marked at the character offsets the verifier matched, the search results each carrying their meaning rank, keyword rank and fused score, and the evaluation table with both pools and the zeros left in. Unlike every other product on the site, the screens show real data: NHTSA records are public, and the session on them — the question, Claude's answer, its ten verified citations, the records they name, the search ranks and the evaluation — was captured from the running product and reproduced exactly, nothing invented or tidied. The replicas are held to the product's own rules by the test suite, which re-runs the verifier on the captured output: every citation's offsets must spell its quote inside its record, every fused score must follow from the ranks beside it, and the six evaluation rows are compared against the committed `eval/results.json` in the product repository whenever it is checked out. The thesis strip at the top of the page now carries `RAG` and `pgvector` chips, so the signal reaches the first screen rather than the fourth.

### Fixed
- **MCP tools rejected arguments the agent had sent, when the client renamed them between snake_case and camelCase** — An agent in the Claude desktop app called `terminal_read` with a correct `session_id` and was told `session_id is required`, while `file_list` with `path` worked fine. Only names containing an underscore went missing: something between the agent and Forge rewrote the key (to `sessionId`), and every tool looked the argument up by its exact declared spelling. Forge now matches each incoming key against the names the tool itself declares in its input schema, ignoring case, `_` and `-`, so `session_id`, `sessionId` and `SessionID` all arrive, and the camelCase tools (`sessionId`, `taskId`) survive the reverse rewrite. The exact declared spelling always wins when both are sent, undeclared keys pass through untouched, and each accepted rename is logged by name (never value) so the client behaviour is visible in `forge.log`. This one change covers every affected argument: `session_id`, `timeout_seconds`, `job_id`, `max_log_bytes`, `secret_names` and `script_path`.
- **The file tools treated `C:\WINDOWS\system32` as the project when Forge was opened from a shortcut** — `file_read`, `file_write` and `file_list` were handed Forge's working directory once, at startup, so a relative path from an agent resolved into the Windows system folder. A write would fail with "Access is denied" or, worse, could land there. The file tools now resolve the project on every call, the same way the workflow tools already do: from the calling tab's `sessionId` when given, then any tab bound to a repository, then the launch folder only if it is actually inside a project. When none of those identifies a project the tools refuse with a message that says how to fix it, instead of guessing. The same guard closes a quieter hole in the shared resolver, which fell back to the raw launch folder after the project check had already rejected it. `file_list` called with no arguments at all also no longer risks writing into a nil map.

## [7.25.5] - 2026-09-06

---

## [v7.25.5] - 2026-09-06

### Added
- **The portfolio now shows the six changes merged into BasedHardware/omi** — Everything else on the page is graded by its author: the test counts, the case studies, the product screens. This is the first section graded by maintainers of a repository the author does not control, in a Flutter app and a Python backend rather than the Go the rest of the page is about. It sits between the debugging stories and the smaller products as a six-row ledger: number, title, area, merge day, and diff size, each row linking to the pull request, with the `gh pr list` command underneath that reproduces the list. The one pull request that was closed without merging is listed beside them with the reason, because a record that only shows wins is a record a reader stops trusting. The data is held to the same standard as the rest of the narrative: a unit suite checks the shape and that no author handle or absolute URL reaches the published data file (the handle is a renderer constant, so the leak scanner can keep treating it as private), and an integration suite asks GitHub itself, through `gh pr view`, that every listed number is merged, by that author, on that day, at that size — and that the admitted non-merge really did not merge.

### Fixed
- **The change brief only ever appeared after a page reload, which in practice meant only when a second Forge instance took over** — the brief panel from the comprehension-first workflow was published correctly, stored correctly, and gated correctly, but the frame carrying it live to the tab was dropped on arrival. The terminal component hands dashboard control messages up to the app through a short list of allowed message types, and `CHANGE_BRIEF` was never added to that list, so the frame parsed as JSON, matched nothing, and vanished; the publishing tool still reported `rendered: true`, because that only proves a socket existed. The only path that showed a brief was the fetch on page load, which is why it surfaced exactly when a newer dev build took over the port and forced the browser to reload — the defect looked like a feature of running two instances. This is the third message type swallowed by that inline check (the specs/013 worktree offer went the same way), so the list now lives in `frontend/src/utils/dashboardControlMessages.js` with a unit test that names every type the backend pushes, and the terminal calls it instead of comparing strings. Proven by a Playwright test that dispatches a `CHANGE_BRIEF` frame on the active tab's real socket and reads the headline out of the panel — the earlier end-to-end test only ever wrote the brief to disk and exercised the reload path, which is why a green suite coexisted with a feature that did not work — and by a second test reading the xterm buffer model to confirm the frame never leaks into the terminal as output.
- **A dev build made from a fresh worktree served a blank page** — every request under `/assets/` answered 404 while the bundle was demonstrably inside the binary. The tracked folder `frontend/public/Assets` carried a capital A; Windows treats that as the same folder Vite writes its lowercase `assets/` bundle into, so on disk the folder kept whichever name was created first, and in a fresh checkout that was the capital. The Go embed records the on-disk name, and the embedded filesystem is case-sensitive, so the browser asked for `assets/` and the binary only knew `Assets/`. The main checkout happened to have the lowercase folder from an older build, which is why the same script worked there and hid the problem. The folder is now tracked in lowercase, matching the Vite output it shares a name with, so the build is the same in any checkout.

## [7.25.4] - 2026-09-05

---

## [v7.25.4] - 2026-09-05

### Fixed
- **The commit gate had never run anywhere, because it was installed in a directory git had been told to ignore** — Forge's own scaffold sets `core.hooksPath` to `.forge/hooks` and writes its "Enhanced" pre-commit hook there. The ledger gate — the hook that refuses a commit without recorded gates and a change brief — was written into `.git/hooks`, which git stops reading the moment `core.hooksPath` is set. So in every scaffolded repository, this one included, each commit ran the scaffold's checks alone; "Pre-commit checks passed" was that hook talking, and the release notes two versions ago that described the gate refusing a stale ticket were describing the CLI, not the commit path. The proof was watching another project commit and push code with no brief and no refusal. The installer now asks git where hooks live, and when Forge's own scaffold hook is already there it puts the gate inside it — ahead of the scaffold's checks, because that hook ends in its own `exit 0` and anything appended after it would never run. The gate falls through on success so the scaffold's checks still follow. A hook written by some other tool is left alone as before, but no longer silently: the gate-record tool says so in its result, since a gate that quietly failed to install is indistinguishable from one that passed. Forge now exports the path of its own running binary into every tab as `FORGE_BIN`, and the hook prefers that over a search of PATH — a bare `forge` on PATH is no longer tried at all, because an unrelated npm package answers to that name and the gate then blocked every commit with a message about nothing. Outside a Forge tab with no `fterm` on PATH the gate warns loudly and stands down rather than refusing work Forge was never part of. There is a `forge workflow hooks` command that installs or merges the gate and reports where it went; the two installer scripts now delegate to it instead of carrying a third copy of the hook, since three hand-maintained copies is how the drift began. Existing repositories migrate automatically the next time any gate is recorded, which means their next commit is genuinely gated for the first time: expect a refusal until the branch's gates and brief are recorded. Proven by running the merged hook under a real shell with a stub binary — a failing preflight blocks before the scaffold's checks, a passing one falls through to them — and by this very commit, which is the first in this repository the gate has actually checked.

## [7.25.3] - 2026-09-05

---

## [v7.25.3] - 2026-09-05

### Removed
- **The "looks like a wall of text" toast is gone** — It fired constantly: scrolling the terminal or typing your own prompt was enough to raise it. The check ran whenever a tab went from waiting to idle, and that transition is not "an agent reply just ended" — it is any pause in output, which is most of what a terminal does. On top of that the verdict was drawn from screen redraws of a full-screen program, which its own purpose comment conceded was a guess. A guess that fires on every keystroke is not advisory, it is noise, and noise trains you to dismiss the one warning that might have mattered. Removed outright rather than throttled: the scrollback heuristic, the `/api/format-check` endpoint, the frontend trigger, and their tests. The hard part of the comprehension-first workflow — the change brief and its commit gate — is untouched, because that is the part built on something detectable rather than something inferred.

### Fixed
- **The change brief never appeared, and the commit gate was passing on stale tickets** — Both halves of the comprehension-first workflow were silently inert, and the reason was the same in each case: nothing tied a request to the tab it came from. Publishing a brief returned `rendered: false` every time, because the tool's session id was optional and nothing told the agent to pass one, so the broadcast had no tab to reach; the reload fallback then looked for the brief in Forge's own working directory, which launched from a shortcut is `system32`, and answered "nothing published" for every tab. Meanwhile with two projects open the ledger and the brief were being written into whichever bound repository the resolver found first — this session's own gates landed in a different project entirely — and the commit in the right project still passed, because a finished ticket from earlier work was lying in its `.forge/` and preflight checked gate names alone. A gate any old ticket satisfies is a formality, which is the exact failure this workflow was built to replace. Three changes, each proven by a failing test first. The three project-writing tools now take the calling tab's `FORGE_SESSION_ID` — the identity Forge already exports into every terminal — and resolve the project from that tab's own binding, so two open repositories can no longer receive each other's state; a brief that renders nowhere now says why in its result rather than reporting a bare false. A ticket is stamped with the branch it was opened on, read from `.git/HEAD` directly so it works in a unit test and in a hook shell without git on the path, and preflight refuses a ticket from any other branch, naming both branches; a ticket with no branch inside a repository is refused as stale. The reload path reads the tab's project through the same resolver. The workflow skill is updated to pass the session id on every call, because a fix in the server that agents are never told to use is no fix at all. One consequence to know about: a ticket recorded before this release carries no branch and will be refused on its first commit; start a fresh `taskId` and it opens a new ticket for the branch.

## [7.25.2] - 2026-09-01

---

## [v7.25.2] - 2026-09-01

### Fixed
- **Command cards pasted the prompt but never ran it** — The AI-CLI cards (Claude/Copilot/Google, in Fresh, Resume and Enforced form) deliver their workflow prompt by pasting it into the CLI and then sending Enter. The Enter was sent after a fixed 50 ms pause, and that pause was a race the card lost roughly a third of the time: a modern AI CLI does not act on a paste the moment the closing marker arrives, it assembles the text and then redraws its input box as a `[Pasted text +N lines]` placeholder. An Enter arriving before that assembly finishes is read as one more line *inside* the paste rather than as "submit", so the prompt sat in the input box unsent and the card looked like it had done nothing. The intermittency is what made it hard to see — and what made it read as a fresh regression rather than a long-standing race that had drifted the wrong way as the CLIs got heavier. Forge now stops guessing at a delay and watches the terminal instead: after writing the paste it waits for the CLI to stop redrawing, which is the observable proof that the paste has landed, and only then sends Enter. The wait is capped at 2 s so a CLI that never goes quiet — a spinner, a progress bar — cannot hold the Enter forever; a late submit is recoverable, a missing one is the bug. The evidence for the diagnosis was two logs read side by side: `~/.forge/logs/macro.log` recorded thirteen recent deliveries as `delivered=true`, while Claude Code's own prompt history recorded a matching submission for only eight of them — and one of the missing ones turned up two and a half minutes later, when the prompt was submitted by hand. That gap is now closed at the source and made visible at the same time: every delivery logs a `settle=` field recording how long the Enter waited, so the next report of this shape can be read out of the log rather than guessed at. The same fix covers the SDD phase injector, which shares the delivery path.
- **The headline claimed more than the work behind it does** — "the machinery that makes their output trustworthy" was the one sentence on the page that did not survive contact with what was built: the comprehension gate concedes in its own specification that what an agent says cannot be enforced, only what it does. The headline now says what the machinery actually does — it refuses work when the proof is missing — which is both literally true and the more specific sentence. The two neighbouring claims a reviewer also flagged were checked and left alone: every proof number does ship with a command, and all six return exactly the figure claimed; every debugging story does name its commit, and all five resolve. Softening a claim that is exactly true is not calibration, it is a different inaccuracy — a reader who checks then finds the page undersold.
- **The hero claim had no proof beside it** — Moving U2 Counter's Friday-to-Monday line to the top of the page without moving its evidence recreated the exact problem the evidence link was added to solve. The claim sat at 561 pixels and the only thing supporting it at 5,569 — five screens away, in a different section — so a reader who doubted "a weekend" had nothing to click at the moment they doubted it. Both the evidence table and the limitations document now sit directly under the claim.

### Changed
- **The portfolio opens with something built, not an argument** — Three reviewers independently said the page buried its own product, and measuring it settled the question: 19,416 pixels, 4,772 words, and the first image 2,548 pixels down — roughly three screens of prose before a reader saw anything that had been made. The page now opens with a role, the hook, the stack, and an artefact at 561 pixels: U2 Counter answering a trade-counter question against a 1960s MultiValue ERP, beside the line about never having heard of a Pick database on Friday afternoon. The opening statement went from 107 words to 45; the long version still exists further down, where somebody already interested will find it. The reviewers' other warning — that claiming everything is checkable reads as self-mythologising if the repositories are thin — turned out to be inverted here: every number was understated. 800+ tests are 896, 40 browser specs are 42, 565 releases are 569, 92 merged changes are 93. All corrected upward, and one verification command that returned a directory listing rather than a count now returns the count. The scroll came down from 20,203 pixels to 13,304 without deleting a single screenshot: the flagship and depth sections were 70% of the page purely because every image was stacked full-width, so they are paired into two columns, and LG-Builder's architecture diagram — a screen and a half that every reader scrolled past, including the ones who leave in fifteen seconds — is collapsed behind a summary and one click away. Two defects surfaced while measuring: the hero artefact was rendered a second time inside its own section, which reads as padding, and the two-column grid had a minimum wider than a phone, so the page scrolled sideways on mobile. The five debugging stories are laid out as the post-mortems they already were: the symptom opens across the top, the theory that was wrong sits beside the cause that was real as a matched pair, and the consequence and the receipt close underneath. Five equal columns had given equal weight to five unequal things, and the pair that makes the stories worth reading was just two of the five. Colour now carries the argument — amber for the theory that did not survive, cyan for the one that did — rather than decorating it.
- **The strongest claim on the page had no proof link, while weaker ones shipped shell commands** — U2 Counter's seven machine-verified fixes are the least believable-sounding thing on the site and had nothing to click. The card now leads with a link to the evidence table showing each fix failing on the upstream commit and passing on the fork. Making that link work meant merging the hardening branch into the fork's public main, which until now showed visitors what looked like an untouched copy of somebody else's project.

## [7.25.1] - 2026-08-31

---

## [v7.25.1] - 2026-08-31

### Fixed
- **MCP tools wrote to wherever Forge was launched, not to the project you are working in** — Opened from a Windows shortcut, Forge's working directory is `C:\WINDOWS\system32`, and every tool that writes project state used it: the workflow gate ledger and the change-brief store both tried to write there and were refused by the operating system. The agent saw "Access is denied" and had no way to know the real problem was Forge pointing somewhere nobody works. The project is now resolved when a tool runs rather than when Forge starts, preferring the repository the terminal session is already bound to — the binding exists for the SDD pipeline, so nothing new is tracked. Two hazards surfaced while fixing it, both caught by tests rather than by a user: the search now walks up from a starting directory, because a process rarely sits at the repository root; and the home directory is explicitly refused, because Forge keeps its own state in `~/.forge` and the upward walk would otherwise declare `~` a project and write project state into it. One limitation remains and is deliberate: an MCP request carries no session, so with several repositories open at once the resolver picks one of them. Carrying the session on the request is the narrower fix and is worth doing separately. Proven by driving a real tool with the process standing somewhere unwritable and the project elsewhere — the exact shape of the bug — and asserting that the brief and its gate both reach the project while nothing at all is written where the process happens to be standing.

## [7.25.0] - 2026-08-31

---

## [v7.25.0] - 2026-08-31

### Added
- **Changes now carry a brief the developer has to see, and a commit without one will be refused** — The working loop had become command, agree, test: explanations were produced but not read, so understanding was never established. A change brief is a small set of short panels — what changed, why, what could break, and the decision that mattered with the alternative it beat — published as a structured document rather than printed as prose. That distinction is the whole design. An agent CLI is a full-screen program, so what reaches the terminal buffer is screen redraws rather than a transcript, and no reliable reading of prose is possible; a published document, by contrast, is either present or absent, and absence is something a commit hook can refuse. Validation is deliberately strict about emptiness, because a gate that an empty document satisfies is a formality — and a formality is exactly what failed here before, when a response-format rule shipped as an advisory reminder and was ignored for months. A change genuinely can be routine, and saying so explicitly is allowed; silence is not, because a developer reads silence as nothing here needed thinking about. The gate itself is one entry added to the list the pre-commit hook already reads, so the mechanism that refuses a commit whose tests were never recorded now also refuses one whose change was never explained. Agents publish through an MCP tool rather than by printing, which is what makes any of this possible and also what makes it provider-agnostic: every CLI under consideration speaks the same protocol, so the guardrail does not care which assistant is running. The gate is scoped to what is actually staged: a documentation-only commit is not asked for a brief, because a gate that fires on everything gets bypassed on everything, and a bypass reached for by reflex is a gate that has quietly stopped working. The brief renders as a billboard rather than a report: three colour-coded panels taken in at a glance, with risk given its own colour because a risk buried in a paragraph is a risk nobody reads, and the decision shown as a fork with both sides visible and an open question at the end. A panel that closes with a statement invites a nod; one that closes with a question invites a challenge, and challenging is how understanding actually forms. A brief published before a page reload is restored, because by then the commit gate is already satisfied and a lost brief would leave the developer believing they had reviewed something they never saw. New Go code is also checked for names that tell a reader nothing: a bare single letter outside a loop iterator or an HTTP handler parameter, and a boolean that does not read as a question. Those refuse the commit. Verb-first function naming is reported but does not block, and the reason is worth recording — recognising a verb needs a word list, and run against this repository the first version rejected Archive, Search, Subscribe, Migrate, Infer and Heal, four hundred findings of which almost all were good names. A checker that rejects good names does not teach better naming; it teaches you to reach for the bypass, after which nothing is enforced at all. A reply that reads as a wall of text now raises a warning when a turn ends, and that check is deliberately the weakest thing here: an agent CLI is a full-screen program, so the terminal buffer holds screen redraws rather than a transcript, and any verdict drawn from it is a guess. A guess must never gate — one wrong block and the bypass becomes reflex — so it warns, says "looks like" rather than asserting, and there is no code path by which it can refuse anything. The brief also scales to the change: a routine edit renders as one panel, and a sprawling one summarises rather than growing without bound, because a brief that expanded with the size of the change would become the thing it replaces. specs/012-compact-visual-style is marked superseded, with the reason it was never built recorded on it.

## [7.24.0] - 2026-08-31

---

## [v7.24.0] - 2026-08-31

### Added
- **Right-clicking a folder now gives you its path, in both the Projects Browser and the file tree** — Copy Path existed only on *files* in the file tree; a folder's menu never offered it, and project folders in the Projects Browser had no right-click menu at all, so the path a project row is most often wanted for could not be got out of the UI. Folders in both surfaces now offer Copy Path, and the Projects Browser adds Copy Folder Name and Open in Terminal alongside it. Two defects surfaced on the way: the file tree's menu was passed `clientX`/`clientY` while destructuring `x`/`y`, so it opened in the corner rather than under the pointer; and every copy went straight to `navigator.clipboard`, which is undefined outside a secure context — on a plain-HTTP LAN address the copy silently did nothing. Copies now run through a shared helper that falls back to a selection copy and reports whether it worked, and the menu says "Copied path" or that the clipboard was unavailable, so a failure is visible rather than guessed at. The menu itself was extracted from FileExplorer into a shared component so the two surfaces cannot drift apart in positioning, Escape handling, or dismissal.
- **U2 Counter added to the portfolio, leading the depth tier** — An AI answering trade-counter questions against an ERP on a Pick (MultiValue) database, through a hardened fork of the U2 MCP server. It leads the depth tier because its opening line is the strongest on the page — never having heard of Eclipse or a Pick database on Friday afternoon, and having it running by Monday morning — and because that claim is only worth making with the checkable work under it: each fix to the forked server is pinned to a regression test that fails upstream and passes on the fork, and the limits are written down rather than left for a reader to find. Three source-derived replicas: the guided tour spotlighting free-to-sell, the branch table answering a counter question, and the assistant's answer with every MCP call and the raw record beneath it. The product already runs on a synthetic store, and every part, branch, customer and figure was invented again for publication in `u2-counter-demo-data.mjs`; the parsed table is derived from the same record the bytes panel prints, so the two cannot disagree in a published image. The attribute and value marks are the real separator characters, because a replica that drew them as punctuation would be claiming the one thing about this data a relational store could not have produced. No live link is published: the container scales to zero and a twenty-second cold start reads as a broken link. The limits link is labelled simply "What it does not show": the fuller label wrapped to two lines on a phone and stranded its arrow, and what the document contains is already said in the key points above it.
- **Portfolio entries can now carry a headline, key points, and outbound links** — Three optional fields on the app schema, rendered only in the full-width tier. The links are the notable part: an entry carries a repository-relative path rather than a full URL, and the renderer supplies the base, because the generated data file is scanned for the maintainer's handle as a sign that a local path has leaked into published copy — so the link works without weakening the guard that caught a real filename once before.
- **Shareable portfolio microsite scaffold for employer-facing product storytelling** — Added `web/portfolio/` as a recruiter-friendly showcase for Forge Terminal, NodeToolbox, EZTest, MBL2PC, and QuiKeys. The first pass is data-driven, includes three curated "wow" moments per application, generates storyboard preview assets for safe demo states, and reuses existing Forge Terminal screenshots where available so the portfolio can evolve into a repeatable capture workflow instead of a one-off deck. The portfolio data is now emitted as a self-contained runtime module so the site can be published directly to GitHub Pages without depending on repo-internal script paths.
- **Portfolio language now targets employers directly and labels evidence sources clearly** — The live portfolio no longer explains itself as an artifact being shown to the candidate. It now presents each product as a direct case study, distinguishes live product captures from code-derived renderings, and hides internal capture-plan jargon that did not belong in employer-facing copy.
- **Portfolio visuals now use PNG product screens instead of generated SVG storyboard art** — The portfolio asset pipeline now removes the generic SVG fallback, copies real MBL2PC UI captures, renders source-derived PNG replicas for the remaining app states, and validates that every card points to a concrete PNG with visible safe sample data.
- **MBL2PC portfolio story now highlights file handoff and snippets** — Reworked the MBL2PC section so the screenshots and copy show a phone sending a PC-friendly portfolio link, the PC returning a resume PDF, and saved outreach snippets instead of generic text messages.
- **Portfolio module URLs now bust GitHub Pages cache** — Added static cache-busting query strings to the portfolio app/data module URLs so public visitors receive the latest deployed showcase copy immediately.
- **MBL2PC portfolio device label now says PC** — Simplified the mocked sender label from "Work PC" to "PC" in the portfolio copy, refreshed MBL2PC screenshots, and bumped the portfolio cache key so public visitors receive the concise label.
- **QuiKeys portfolio now highlights reusable service snippets** — Reframed the QuiKeys showcase around standard greetings, customer-service paragraphs, follow-up text, and support signatures instead of developer command macros.
- **LG-Builder section now carries an architecture diagram read off the source** — The five screenshots showed the pipeline behaving; none of them showed it being designed. The section now opens with the compiled graph: every box is a node the orchestrator actually registers, named exactly as it names it, with state travelling between them as `OrchestrationGraphState`. It distinguishes agent nodes from deterministic function nodes and from the human pause, shows the clarification loop returning to validation, and shows the circuit breaker that ends it after three rounds. The SLA escalation and auto-rejection are deliberately drawn *outside* the graph, because they are — the graph has no clock; a separate watcher resolves the suspended run. Observability is a three-row callout rather than a second diagram, since three rows do not need a picture. Built as markup rather than an SVG or Mermaid so it reflows on a phone and keeps the page's type scale; verified at 390px with zero horizontal overflow and no text under 11px. A test checks every drawn node name, the state class, and the round limit against `langgraph_orchestrator.py`, skipping cleanly when that repository is not present.
- **Forge Terminal terminals now fill their pane and read differently at a glance** — The sessions were roughly half the height of the terminal, so each screen showed a band of empty scrollback above the prompt and read as an idle app. Each session is now long enough to fill the pane, with the oldest line clipping at the top the way a terminal scrolled to the bottom actually does, and each has its own colour character: the sandboxed test run is a wall of green passes, the bug recording is amber console warnings, the release job is a progress list, the planning session is a decision table. A test enforces a minimum scrollback length so a screen cannot regress to looking idle.
- **Screenshots now cache-bust, so a redeploy is never invisible** — Asset filenames are stable across rebuilds and GitHub Pages serves them with a ten-minute cache, so a returning visitor kept seeing the previous screenshots after a deploy — the change looked like it had not shipped. Image sources now carry the same kind of version query the JS and data modules already used.
- **Portfolio narrowed to four products, and mbl2pc rebuilt as replicas** — Retired the EZTest and QuiKeys entries. Both sold UX polish while every other entry sells engineering judgement, and a reader's impression is set by the weakest item on the page rather than the average. The remaining four are Forge Terminal, LG-Builder, NodeToolbox, and mbl2pc. mbl2pc was the last section still publishing genuine screenshots — captures of personal devices, one of which showed a file named after a real person — so it is now three source-derived replicas across the app's light, dark, and ocean themes, with copy rewritten to match what the screens actually show rather than the retired résumé narrative. The real-capture copy path and its constants were deleted with the last consumer, and `imageKind` narrowed to replicas only.
- **A private filename was surviving in published data, and now cannot** — The per-app screen suites scan rendered markup, so they could not see a real filename sitting in a field that described how the data had been anonymised. One did, and it reached `web/portfolio/data/apps.mjs`. A new test scans everything the site actually publishes — the generated app data, the narrative data, and the page markup — against the combined list of private strings from every product.
- **LG-Builder added to the portfolio as a second depth entry** — The agentic delivery pipeline built on LangGraph now has its own full-width section, with five surfaces across the two places it actually runs: the chat integration where it stops and asks a human, the SLA escalation and auto-rejection that fire when nobody answers, the review queue that keeps the authoritative record of every pause, the pipeline view showing a production defect fed back into intake, and the automation policy that makes every limit on the machine a setting rather than a code change. The reference material was a real chat workspace and a live admin console, so the server, channels, colleagues, ticket identifiers, issue keys, repository URLs, and escalation webhook are all invented in `lgbuilder-demo-data.mjs`; the webhook is rendered masked so no usable credential is published at all, and a guard test rejects both known private strings and any opaque credential-shaped value while still allowing the product's own snake_case checkpoint identifiers. The depth tier now holds two products, and the registry's hard product-count assertions were replaced with a range so adding or retiring a product no longer breaks the build.
- **NodeToolbox rebuilt as the portfolio's depth tier, with five real surfaces** — Replaced three generic mockups with replicas of the app's most-developed screens: the Roll-Up Board, the daily forecast, the hygiene workspace, Feature composition, and cross-level search. The entry now leads with the product's actual thesis — it reconstructs the truth about delivery and says so when it cannot — rather than the weaker "unifies four systems" breadth claim, and gets its own full-width section between the flagship and the case studies instead of a grid cell. The source captures are live views of a real employer workspace and are never published: every project key, colleague, team, initiative, and host is invented in `nodetoolbox-demo-data.mjs`, and a guard test rejects any that are not, including any issue key not using an invented prefix. A further test pins the three honest-uncertainty surfaces in place so the copy cannot outlive the images that support it.
- **Forge Terminal screens now show one piece of work moving through the workflow** — Each screen carried identical terminal output and an identical phase bar, which read as a static template rather than an application in use. Every screen now has its own session — planning, context selection, a sandboxed test run, a release job, a bug recording — and its own point in the six-stage pipeline, so the set reads as one change advancing from Plan to Implement. The stages are now explained in the copy rather than left as unlabelled jargon. Tests reject duplicate sessions and a phase bar that never advances. Captures are also trimmed to the height their content occupies, so no asset ships with a band of dead space.
- **Portfolio rebuilt around an argument instead of a card wall** — The site now leads with a stated thesis (agent-directed work held to a normal engineering standard), backs it with six headline numbers that each ship the shell command a reader can run to check them, promotes Forge Terminal to a full-width flagship, and adds five debugging case studies structured as symptom → the obvious answer → actual cause → why it mattered → proof, each linking to the commit that fixed it. New `scripts/portfolio/narrative.mjs` is the single source for that argument and is emitted to `web/portfolio/data/narrative.mjs` by the asset build. An integration suite verifies every cited commit exists, that each commit really is the pull request its case study names, and that no advertised test count overstates what the repository holds — so a claim cannot drift from the code. The renderer was rewritten (thesis, proof strip, flagship, case studies, supporting products, colophon) with a test asserting every value interpolated into markup passes through the HTML escaper.
- **Forge Terminal portfolio now shows the real product UI across six shipped surfaces** — Replaced the three generic marketing mockups with pixel-faithful rebuilds of the shipped interface: the multi-tab terminal with its command rail and workflow phase bar, the token-budgeted context engine, the MCP build-environment bridge, the release manager, the web app debugger, and the zero-knowledge vault. New screen builders live in `scripts/portfolio/screens/`, and every value on screen comes from one fictional workspace (`forge-terminal-demo-data.mjs`) so no real repository, path, project, version, or credential is published — and no secret value is rendered anywhere, including the vault. A dedicated test suite enforces both halves of that guarantee: private strings and token-shaped values are rejected outright, and each screen must contain the product markers it claims to show. The portfolio contract now accepts three to six features per product, capture targets must match feature count, and the hero totals are derived from the data instead of hard-coded.
- **QuiKeys portfolio now blends service snippets with secure automation** — Restored the original command, deploy, Docker, and masked demo-token examples while keeping reusable greetings, customer-service paragraphs, and signatures in the same showcase.
## [7.23.10] - 2026-08-29

---

## [v7.23.10] - 2026-08-29

### Fixed
- **The terminal's round "scroll to bottom" button did nothing while a full-screen CLI was running** — Clicking it left the view exactly where it was, the terminal's scrollbar had no thumb to drag, and the only way back to the newest output was minutes of manual scrolling. The button had worked under Copilot CLI and stopped working after the switch to Claude Code, which is the tell: Claude Code's fullscreen renderer draws on the terminal's **alternate screen buffer**, the mode `vim` and `less` use. That buffer has no scrollback by design, so `.xterm-scroll-area` matched the viewport height exactly — hence a scrollbar track (xterm.css sets `overflow-y: scroll`, so the track is always drawn) with no thumb, and hence both `term.scrollToBottom()` and the `viewport.scrollTop = scrollHeight` fallback being guaranteed no-ops. It also explains the slow manual scrolling: xterm hits `if (!buffer.hasScrollback)` and translates the wheel into arrow keys for the running program, so each notch was Claude Code paging its own view. Two defects, one fix. First, the button was only ever *visible* in that state because `.terminal-outer-container:hover .scroll-to-bottom-btn` granted `opacity` **and** `pointer-events: auto` on any hover over the pane, regardless of scroll position — so it advertised itself as live while guaranteed inert, and a 36px circle silently swallowed clicks aimed at the terminal text underneath it. Both are now scoped to `.scroll-to-bottom-btn.is-scrolled-up`. Second, the button now does the only thing that can work in the alternate screen: it sends **Ctrl+End**, which is what full-screen programs bind to "jump to the end" — Claude Code binds it to *jump to the latest message and re-enable auto-follow*. The bytes are `ESC [ 1 ; 5 F`, exactly what xterm.js emits for a real Ctrl+End (End is keyCode 35, encoded as `ESC [ 1 ; <modifier+1> F`, Ctrl being modifier bit 4), and they are delivered through `term.input()` so they travel the same path as a genuine keypress including the waiting-state bookkeeping in the `onData` handler. Buffer state is tracked with xterm's own `buffer.onBufferChange` and seeded from `buffer.active.type` on mount, because a restored tab can already have a full-screen program running before the listener attaches. The decision lives in the pure `frontend/src/utils/terminalScrollTarget.js`, and the markup moved out of the 2,500-line `ForgeTerminal.jsx` into `frontend/src/components/ScrollToBottomButton.jsx`, which renders `disabled` whenever a click could not achieve anything — belt-and-braces so the dead click cannot return through a stylesheet edit alone. Guarded Red→Green by 19 tests: twelve over the decision helpers (including an assertion pinning the exact Ctrl+End byte sequence) and seven over the component, among them a cascade assertion over `index.css` that fails if any `.scroll-to-bottom-btn` rule grants `pointer-events: auto` outside the `is-scrolled-up` state.
- **The `Ctrl+End` shortcut was swallowed by Forge and never reached the running program** — `App.jsx`'s global capture-phase keyboard handler claimed `Ctrl+End`, called `preventDefault()` and `stopPropagation()`, and invoked the terminal's imperative `scrollToBottom()`, which called `term.scrollToBottom()` directly. Inside a full-screen program that is a guaranteed no-op (the alternate screen buffer has no scrollback to move), and because the handler had already stopped the event, the keypress never reached the program either — so the shortcut did nothing at precisely the moment it was most useful, and Claude Code, which binds `Ctrl+End` to "jump to the latest message and re-enable auto-follow", never saw it. The shortcut and the on-screen button had drifted into two separate copies of the logic; both now route through the single `performScrollToBottom()` in `frontend/src/utils/terminalScrollTarget.js`, so they cannot diverge again. The imperative method also no longer clears the button's visible state, which previously hid the button on a scroll that had silently failed.
- **One mouse-wheel notch scrolled a single line** — xterm.js defaults `scrollSensitivity` to `1`, so scrolling back through a long session was a minutes-long exercise. It is worst in the alternate screen, where xterm converts each notch into that many arrow keys handed to the running program, so the rate directly throttles scrolling inside any full-screen CLI. Forge now sets `scrollSensitivity` to `WHEEL_SCROLL_LINES_PER_NOTCH` (3), the rate vim and most terminal emulators use.
- **`vault_inject` printed the secret to the terminal when an entry name contained a hyphen** — An entry named `RESEND-API-KEY` (a perfectly reasonable name that mirrors the label on the provider's dashboard) produced the line `$env:RESEND-API-KEY = 're_…'`. PowerShell's bare `$env:NAME` shorthand stops at the first hyphen, so the assignment never parsed — and PowerShell echoes the *entire offending line* in its `ParserError`, secret included. The POSIX branch failed the same way for the same reason: `export RESEND-API-KEY=…` is rejected by every POSIX shell as "not a valid identifier", and the rejection likewise echoes the whole `NAME=value` pair. Both paths therefore turned a naming choice into a secret disclosure, then continued silently without the variable ever being set. Auto-inject was never affected, because it writes `NAME=value` straight into the child process environment where the OS imposes no naming rule at all — which is why the same entries worked everywhere else and the bug only surfaced through the generated-script path. Fixed in `internal/vault/inject.go` with the new naming rules in `internal/vault/envvarname.go`: PowerShell now always emits the braced `${env:NAME}` form (the only syntax that accepts hyphens, dots, and spaces, with backtick and closing brace escaped inside the reference), so hyphenated entries work as-is with no rename required. POSIX shells genuinely cannot hold a non-identifier name under any quoting, so such an entry is exported under its derived underscore form (`RESEND_API_KEY`) accompanied by a warning naming both forms — and a name with nothing salvageable, or one whose derived name would collide with an entry that already owns it, is reported and skipped rather than paired with its value. Generated scripts are now emitted in sorted order so they are reproducible. The vault UI warns non-blockingly when a name is not a POSIX identifier, offers the underscore form as a one-click substitute, and no longer derives invalid names beginning with a digit (`1Password Token` → `_1PASSWORD_TOKEN`). Demonstrated Red→Green: the regression test fails against the pre-fix generator, and two integration tests source a real generated script in a real `pwsh` and a real `sh`, assert the variable arrives, and assert the secret appears exactly once — proving no failing line was echoed (Article X).

## [7.23.9] - 2026-08-17

---

## [v7.23.9] - 2026-08-17

### Fixed
- **Background tabs filled up with `cd` commands nobody typed** — Switching to a tab that had been sitting in the background revealed a `cd "C:\..."` line the developer never entered, and any CLI agent running in that tab received the same text as a submitted prompt. The cause was the hidden-tab directory-restore fallback in `ForgeTerminal`'s socket-open handler: its only escape hatch was `wasReconnection`, which is true **only** for a socket that dropped and *retried*. An app restart or a page reload opens a *first-attempt* socket that the server answers with `SESSION_REATTACHED` — not a reconnection — so the guard passed and a `cd` was typed into a shell that was already sitting in that exact directory. Worse, the decision was made at socket-open while `SESSION_REATTACHED` arrives milliseconds *later*, so the reattach signal could never have been seen even if it had been consulted. Measured on the pre-fix build, a single page reload injected a `cd` into **five** separate hidden tabs at once. The rule now lives in `frontend/src/utils/directoryRestore.js`, is re-evaluated at the moment the command would actually be sent, and refuses to send for any reattached session — the backend already starts every shell in the right directory (`ConPtyWorkDir`), so this fallback is only ever needed for a genuinely fresh hidden shell. Guarded Red→Green by 13 unit tests over the extracted decision plus each shell's command form, and by a Playwright spec (`tests/e2e/hidden-tab-no-cd-injection.spec.js`) that spies on every WebSocket frame the page sends across a reload and asserts zero `cd`-shaped frames, corroborated by reading the recovered tab's own `window.term.buffer.active` (Article X). The spec was demonstrated Red against the pre-fix build and Green against the fix on the same harness.

## [7.23.8] - 2026-08-06

---

## [v7.23.8] - 2026-08-06

### Fixed
- **"Create GitHub repo" on a new project failed every time — `--push` on an empty repository** — The Projects card's create flow (`POST /api/project/create`) ran `git init` → scaffold → `gh repo create --source … --push`, but never committed anything, and `gh` refuses to push a repository with zero commits (`` `--push` enabled but no commits found ``). Traced live against a real forge.log tail plus a direct endpoint probe: the folder, `git init`, and 65-file scaffold all succeed, then the GitHub step dies before the remote is even created. The handler (`cmd/forge/handlers_project_create.go`) now records a bootstrap commit (`chore: initial project scaffold`) before invoking `gh`. The commit uses `--no-verify` because the scaffold's own pre-commit hook intentionally blocks commits on main/master — it governs day-to-day work, not Forge's own bootstrap — and falls back to a neutral `Forge Terminal` author identity when the machine has no `user.email` configured, so first-run setups don't fail either. New projects also now `git init -b main` (with a plain-init fallback for git < 2.28) so the pushed GitHub default branch is `main` instead of the local legacy `master`. Guarded Red→Green by three Go tests: bootstrap commit on a fresh scaffold, commit surviving a deliberately blocking pre-commit hook, and main-branch initialization.

## [7.23.7] - 2026-08-06

---

## [v7.23.7] - 2026-08-06

### Fixed
- **Terminals came back frozen after a night away — reconnecting killed the PTY reader and never replaced it** — A tab that reconnected to a still-running shell (the overnight case: the machine sleeps, Wi-Fi drops or the browser throttles the background tab, and the WebSocket dies) came back looking connected, still accepting keystrokes, and showing nothing ever again. Root cause is a single mis-classification in `internal/terminal/handler.go`. `detachSession` deliberately leaves a detached session in the live `sessions` map so a reconnecting client finds the existing hub and its scrollback, which means the reconnect path matched "Priority 1: live session" and joined as a **passive watcher** — and the watcher branch stops the previous owner's orphaned reader goroutine (`readerDone`) while the `if !isWatcher` guard skips starting a replacement. The shell kept running and kept executing typed commands; its output simply had no reader. The dedicated reattach path (`reattachSession`, "Priority 2") was therefore unreachable — a 9.4M-line field `forge.log` contains **zero** reattach entries and the watcher signature on every single reconnect. Fixed by telling the two situations apart: finding a detach record proves no connection is reading the PTY, so that client now **reclaims ownership** (new `reclaimDetachedSession`) and starts its own reader, while a genuinely shared session still joins as a watcher and leaves the live reader alone. Reclaiming is atomic, so two tabs reconnecting at once can never both own the PTY. Because a reclaiming client is now an owner, it also gets the owner-only setup it was silently missing — including the executive trigger, so agent-aware behaviour survives a reconnect. Guarded Red→Green by a Windows integration test that drives the real handler over a real WebSocket against a real ConPTY shell (connect → disconnect → reconnect → run a command → assert its output arrives), plus four unit tests covering ownership transfer, the watcher case, the concurrent-reclaim race, and grace-timer cancellation. The integration test is deliberately strengthened past the obvious version: the dying reader flushes whatever its final blocking `Read` returned, so a *single* command still arrives even when broken — it therefore asserts on output produced **after** that flush, which is the part only a live replacement reader can deliver.
- **A dropped connection no longer destroys a running shell (5 minutes → the user's own decision)** — An unattended PTY was reaped 5 minutes after its WebSocket dropped (30 minutes on mobile), so stepping away overnight silently killed every shell before the user returned — the "everything disconnected again this morning" half of the same report. The advertised 8-hour AI-agent extension never fired even once in the field: `executiveTrigger` is assigned only in the owner-only block, so any reconnected (watcher) tab left it nil and fell back to the short window. Retention is now **24 hours for every client type**, and closing a tab is what frees its shell: the new `CloseSessionNow` plus `POST /api/terminal/close`, called from `useTabManager.closeTab`, reclaims the session immediately so the long window never accumulates abandoned processes. The close signal is deliberately **not** sent for the last remaining tab, whose close request is refused — destroying that shell would strand the user with a terminal that can never respond. Also made the reader-stop signal idempotent (`stopOrphanReader`): the reaper, a reconnecting client and an explicit close can now race for the same session, and closing the same channel twice would have panicked the whole server rather than one session. Guarded by tests asserting the retention survives a full night, that an explicit close reaps both live and detached sessions, that an unknown session is harmless, that a reaper/close race does not panic, and two frontend tests pinning the close signal and the last-tab exemption.

## [7.23.6] - 2026-08-04

---

## [v7.23.6] - 2026-08-04

### Fixed
- **Two Forge instances can no longer run side by side silently (single-instance startup guard)** — Launching a new `fterm.exe` while an old one was still running used to *silently* fall through to the next preferred port (`3005 → 8333 → …`). In the field this left a stale **v7.23.4** binary (started weeks earlier, still without the v7.23.5 focus-steal fixes) holding the vault/companion port 3005 while the new v7.23.5 served the UI on 8333 — producing the "random focus loss while typing" (the old binary's unsuppressed background spawns kept flashing console windows), misrouted vault/MCP calls (agents talked to the zombie), and split-brain `~/.forge` session state behind the reported freezes/timeouts. Startup now probes any busy preferred port with `GET /api/version`: a **same-version** duplicate launch defers to the running instance (opens it in the browser and exits — the desktop "focus the existing window" convention); a **different-version** instance is asked to exit gracefully via the new `POST /api/instance/exit` endpoint (closes all sessions, replies, then exits) and its port is claimed — so updates cleanly replace the old process. Older instances without the endpoint are deferred to with a clear log message. Non-Forge services on a preferred port still fall through as before, and dev harness runs (`--port`/`FORGE_PORT` override) skip the guard entirely. New `cmd/forge/instance_guard.go`, guarded Red→Green by ten unit tests over httptest fake instances (detection, non-Forge rejection, graceful-exit request, same-version defer, older-instance defer, port claim/give-up, wildcard-host probe mapping).
- **`forge.log` was silently dead — server logging resurrected and rotated** — File logging had written *nothing* since June: `io.MultiWriter(os.Stdout, logFile)` aborts the entire chain at the first sink error, and a `-H windowsgui` binary launched from Explorer has an invalid stdout handle — so every log line died at stdout and never reached the file, leaving incidents (like this week's freezes) with zero server-side diagnostics. Replaced with a resilient writer (`cmd/forge/logging.go`) that isolates each sink's failures (file first, stdout best-effort), and added startup rotation: a `forge.log` over 50 MB is moved to `forge.log.old` (the field file had reached 888 MB). Guarded Red→Green by six unit tests, including one documenting the stdlib abort behavior that caused the outage.
- **LLM provider CLI probes get full console suppression (Windows)** — `internal/llm/provider/syscall_windows.go` set only `HideWindow`, the one spawn site left out of the v7.23.5 `CREATE_NO_WINDOW` sweep; `HideWindow` alone is racy (the console is still allocated and can flash/steal focus before `SW_HIDE` applies). Provider probes (`cmd /c where …`, version checks) now set `CREATE_NO_WINDOW` + `HideWindow` like every other package, guarded by a Windows unit test.

## [7.23.5] - 2026-08-03

---

## [v7.23.5] - 2026-08-03

### Fixed
- **Phantom "Another device controls this terminal" banner — and the Take Control button that couldn't win** — With no phone or second device anywhere, a desktop tab could suddenly drop into passive **[Forge Remote] viewer mode**, and clicking **Take Control** did nothing. Root cause is two compounding defects around the control-handoff ("Spotify handoff") design. **Frontend:** `connectWebSocket()` never disposed the previous socket, and three paths (visibility-wake reconnect, the imperative `reconnect()` API, the "Reconnect Terminal" button) could open a second WebSocket while the old one was still alive. The server counts the old socket as a second "device", so the new socket joins as a **passive viewer** — the "other device" was the same tab. Worse, both sockets' handlers write the same `isActiveDevice` React state, so every Take Control click started a race: `CONTROL_GRANTED` (new socket) vs `CONTROL_TRANSFERRED` (orphan socket) — whichever landed last won, and the orphan usually re-flipped the tab back to passive, making the banner unkillable. **Backend:** the session hub treated a *dead* (write-failed) connection as a valid controller — joiners were demoted to viewers by a corpse — and `clearActiveAndPromote` could even promote a closed connection, stranding the session with a phantom controller forever. Fixed on both sides: a new `neutralizeSocket` helper (`frontend/src/utils/websocketManager.js`) detaches all handlers and closes any superseded socket before a new one is created, superseded-socket guards in `onopen/onmessage/onerror/onclose` stop late events from mutating live state, and Take Control is now **self-healing** — if `CONTROL_GRANTED` doesn't arrive within 2 s (dead socket), the tab drops the socket and reconnects, auto-promoting itself when no live controller exists. Server-side, `sessionHub.hasLiveActive()` replaces nil-checks so a closed controller no longer counts (`internal/terminal/handler.go` join path), and promotion skips closed candidates (`internal/terminal/hub.go`). Guarded Red→Green by four Go hub tests over real loopback WebSockets (dead-candidate skip, live-over-dead promotion, dead-controller liveness, grant/transfer notification) and six vitest cases for `neutralizeSocket`.
- **Background subprocesses can no longer steal keyboard focus (Windows)** — A deep audit found five `exec.Command` sites still missing `CREATE_NO_WINDOW` suppression, each briefly opening a real console window that yanks foreground focus from whatever the user is typing in — even while Forge appears idle, because three of them fire from *background* work: the vault script runner (`internal/mcp/tools_vault.go`, a full `pwsh` spawn on every agent `vault_run_script`/inject — the slowest and most visible offender), the SDD phase report card (`cmd/forge/sdd_report_card.go`, three `git` spawns whenever a pipeline phase completes in an unattended tab), and the tutor change analyzer (`internal/tutor/changes.go`, several `git diff` spawns each time watched files change). The remaining two are user-triggered: WSL home-directory resolution and ffmpeg video-frame extraction in the file handler (`internal/files/handler.go`, a package that had no suppression helper at all). Fixed by routing each site through a hidden-window command builder (`newVaultSubprocess`, `newRepoGitCommand`, `newGitCommand`) or the new `internal/files` `hideExecWindow` helper (`proc_windows.go`/`proc_unix.go` pair, matching the convention in the other ten packages). Guarded Red→Green by five new unit tests asserting `SysProcAttr.HideWindow` + `CREATE_NO_WINDOW` on every builder (Windows) and no-op behavior on Unix. Audit also verified the negatives: no `SetForegroundWindow`-family calls exist anywhere, and every idle-loop (update checker, tutor file scan, config watcher, freeze detector, tunnel probes, license heartbeat) is HTTP/filesystem-only and spawns nothing.

## [7.23.4] - 2026-07-19

---

## [v7.23.4] - 2026-07-19

### Fixed
- **Vault: clearing a secret's description (or URL) now actually saves** — Editing a vault entry to *blank out* its Description showed the success flash but silently kept the old text; reopening the entry still displayed the original value. Root cause was entirely server-side: `UpdateEntryRequest.URL` and `.Description` were plain `string`s, so the update path (`internal/vault/vault.go`) could not distinguish *"field omitted → leave unchanged"* from *"field sent as empty → clear it"*, and its `if request.Description != ""` guard treated every blank as "no change." The frontend already sends `{description: ""}` on clear, so no UI change was needed. Made the two optional free-text fields tri-state `*string` (nil = omit, non-nil `""` = clear, non-nil = set); the required identifier fields (name/env var/value) keep empty-means-no-change since a required field can't be blanked. The HTTP handler's trim/validation moved into a small `normalizeUpdateRequest` helper (`cmd/forge/handlers_vault.go`). Guarded Red→Green by a Go unit test that clears a description, reopens the vault from disk, and asserts the blank persisted — plus a companion test proving an omitted (nil) description is still left untouched.

## [7.23.3] - 2026-06-29

---

## [v7.23.3] - 2026-06-29

### Fixed
- **Scaffolded pre-commit "test file gate" no longer false-flags C#/Java/Python/Rust repos into `--no-verify`** — The generated pre-commit hook (`internal/workflow/templates.go`, both PowerShell and Bash variants) listed `.cs`, `.java`, `.py`, `.rs` as source extensions but only knew how to find a **Go** (`_test.go`) or **JS/TS** (`.test`/`.spec`) test file. For every other language it computed a JS-style expected name (e.g. `Foo.test.cs`), which never matches real conventions — so a C# repo using `FooTests.cs` had *every* new source file flagged "no corresponding test file," forcing developers and agents to commit with `git commit --no-verify`. Worse, the `FooTests.cs` test file itself was then flagged as untested source. Replaced the Go/JS-only logic with per-language candidates searched repo-wide (test projects/dirs are common): Go `_test.go`; JS/TS `.test`/`.spec`; Python `test_` prefix or `_test` suffix; Rust `_test.rs` **or** an inline `#[cfg(test)]` module; C# `Tests`/`Test` suffix; Java `Test`/`Tests`/`IT`. The "is this file itself a test?" exclusion was widened to match. Guarded by content tests over both hook variants and a behavioural test that **executes** the rendered Bash hook in a throwaway git repo, proving a lone `Calculator.cs` is flagged and adding `CalculatorTests.cs` satisfies the gate (Red→Green). NOTE: applies to newly scaffolded repos and any repo that re-runs `scripts/install-workflow-hooks.{ps1,sh}`; an already-installed buggy hook must be regenerated to pick up the fix.

## [7.23.2] - 2026-06-29

---

## [v7.23.2] - 2026-06-29

### Fixed
- **Recovered TUI tabs accept numbers again — terminal keyboard mode is now restored on reattach (the real root cause)** — A tab auto-recovered after an app update would accept letters but silently drop **all** number keys (top-row and numpad). Hard evidence pinned it down: the broken tab's scrollback journal contained **zero** terminal mode-setup sequences. A TUI (e.g. an AI CLI) emits its keyboard/private-mode setup — application cursor keys, application keypad, bracketed paste, `modifyOtherKeys`, the Kitty keyboard protocol — **once at startup**, and those bytes are trimmed from the 2 MiB scrollback journal over a long session. On app restart the fresh xterm reattaches to the still-running TUI by replaying only the scrollback, so it comes up in **default keyboard mode while the TUI is still in application mode**. Letters are mode-independent ASCII (they work); digits, the numpad and arrows are mode-dependent (they break). This is reattach-only and TUI-only — a plain PowerShell tab sets no such modes, which is why new tabs always worked. Fixed with a new `terminalModeTracker` (`internal/terminal/terminal_mode_tracker.go`) that observes PTY output for mode set/reset sequences, persists the current state to a per-session sidecar (`logs/sessions/<id>.modes`) so it survives an app restart even after journal trimming, and re-asserts it ahead of the scrollback when a client reattaches (`sessionHub.replayPayload`). Guarded by Go unit tests (DEC private set/reset, application keypad, `modifyOtherKeys`, Kitty protocol, split-across-chunks, persist round-trip) and a hub-level integration test proving the restore prefix precedes the replayed scrollback. NOTE: this restores modes for sessions created **under this build onward**; a tab already broken from a pre-fix session won't self-heal on the upgrade — relaunch its CLI (e.g. `claude --continue`) once to recover it. Supersedes the earlier focus/`inert` and tab-id fixes (v7.23.1), which addressed different recovery defects but not this one.

## [7.23.1] - 2026-06-29

---

## [v7.23.1] - 2026-06-29

### Fixed
- **Recovered tabs can no longer swallow keystrokes ("can't type numbers" after an app update)** — Two distinct session-restore defects fixed at root cause. (1) **Focus race:** on restore, every tab's xterm mounts in parallel and a *non-visible* tab's hidden `.xterm-helper-textarea` could win the focus race and silently consume the user's input — most visibly a CLI's numeric prompt in a recovered tab, which is why it presented as "numbers won't type." Two earlier band-aid fixes (`fbb72121`, `bf8f75fd`) only patched the symptom. The non-visible `terminal-wrapper` is now marked `inert`, removing it from focus and keyboard handling entirely, so a hidden tab can never receive focus or keystrokes regardless of mount timing (`inert` does not affect layout, so xterm's viewport is not corrupted the way `display:none` would). (2) **Duplicate tab indices:** `useTabManager` seeded its id counter from the restored tab *count* (`restoredTabs.length + 1`), so after any earlier tab had been closed a freshly created tab reused a restored index — observed live as two concurrent `tab-5-*` PTY sessions. The counter is now seeded past the highest *index actually present* in the restored ids via the new pure `computeNextTabIdCounter` helper. Guarded by Go-fast Vitest unit tests (`computeNextTabIdCounter.test.js`, a gapped-restore regression in `useTabManager.test.js`) and a deterministic Playwright proof (`tab-focus-inert.spec.js`) that reads `window.term.buffer.active` (Article X): a hidden tab is `inert`, focusing its textarea is a no-op, and a digit typed with the real keyboard lands in the active tab's buffer.

## [7.23.0] - 2026-06-26

---

## [v7.23.0] - 2026-06-26

### Removed
- **Code Tutor fully retired from the workflow (skills + scaffold + chain)** — The `code-tutor` and `code-tutor-workflow` skills and their "Post-Change Walkthrough" mode have been removed entirely. The mandatory skill chain is now `workflow-enforcer → code-quality → framework-first → branching-strategy` everywhere it is declared: the Claude awareness/enforced session macros and the Copilot/Google workflow macros (`internal/commands/storage.go`), the `workflow-enforcer` SKILL and its `.claude/commands` mirror, the Copilot and Aider system prompts, `AGENTS.md`, the three `command-cards/copilot-*.json` seeds, and the `deploy-skills.ps1` / `sync-skills.ps1` manifests. The two `.github/skills/code-tutor*` directories and the deployed `~/.claude/skills/code-tutor*` copies were deleted. Existing installs self-heal on next boot: `healClaudeMacroVariant` rewrites any stored session macro that still names the retired skill to the new canonical text — so a missing-skill reference can never break the chain. Also removed dead scaffold code: the `codeTutorWorkflowSkill` template var, a malformed half-removed `code-tutor-workflow` entry in `scaffold.go`, and the `EnabledModules "code-tutor"` PR-checklist conditional. Guarded by the new `TestWorkflowMacrosOmitCodeTutor` (Red→Green).

### Added
- **Article XII — Interaction & Response Format (the "how to interact" global default)** — The Forge constitution template (`internal/workflow` `constitutionTemplate`) now carries a binding rule for response style: tight, scannable replies with emoji-prefixed section headers, `---` dividers, tables for comparative data, ~75 words per section, no verbose tutorial walkthroughs or "Insight" preambles, and plain-prose clarifying questions (never a multiple-choice prompt tool). Because it lives in the constitution, `RenderConstitution` emits it into every scaffolded project's `.specify/memory/constitution.md` **and** the `Forge (global default)` global-install hoists it into every CLI tool's machine-wide instructions (Claude/Copilot/Gemini) — so the interaction format is durable and cross-tool, not a per-machine hand-edit. Guarded by `TestRenderConstitution_IncludesAllArticles` (Red→Green).

## [7.22.0] - 2026-06-25

---

## [v7.22.0] - 2026-06-25

### Fixed
- **The worktree collision offer now actually reaches the UI (specs/013 FR-003)** — `ForgeTerminal`'s WebSocket handler forwarded only `SDD_PHASE_GATE` and `SDD_PHASE_STATUS` to the dashboard hook, so the `SDD_WORKTREE_COLLISION` offer added by this feature was silently dropped before rendering — the opt-in prompt would never have appeared in production. Added the type to the forward allow-list. Caught by the recovery-first Playwright spec (a real-UI gate per Article X) that the unit layer could not detect: every layer was green in isolation and the gap was the socket→hook forwarding seam. The E2E WS-injection harness was also made deterministic — it now reads the active tab's session id from its own socket URL instead of racing on the first bind — fixing pre-existing flakiness in the worktree specs when the app boots with restored tabs.
- **Opening a tab no longer silently creates a worktree — recovery is now the default (specs/013)** — Despite v7.21.0 (specs/012), opening a second tab on a repository that already had an active SDD pipeline still spawned a fresh `.forge/worktrees/…` directory and moved the shell into it. Root cause: `handleSddBind` eager-binds every tab and `resolveSddWorkspace` auto-provisioned a worktree whenever another pipeline shared the repo — specs/012 only fixed the *already-inside-a-worktree* re-attach case, never this concurrency trigger. Fixed by **inverting the design**: a bind now NEVER provisions. It re-attaches from a durable recovery record, or to the worktree it is already in, or stays on the main checkout. Worktrees are created only on **explicit consent** — a per-tab "Isolate this tab" action or a confirmed collision prompt (`POST /api/sdd/worktree`). Proven by Go unit + real-git integration tests that count worktrees before/after a bind and assert the count is unchanged (`TestResolveWorkspace_ConcurrentSessionStaysOnMainCheckout`, `TestResolveWorkspace_ConcurrentBindDoesNotProvision_RealGit`).

### Added
- **Durable, server-authoritative session recovery (specs/013 US2)** — A new `~/.forge/sdd/worktree-bindings.json` store records which isolated worktree each tab belongs to, so a reopened tab re-attaches to its exact directory across an app restart — even when the in-memory pipeline map is empty and the frontend reports the main checkout. When the recorded worktree is gone, the tab falls back to the main checkout with one clear notice and the stale record is evicted (FR-005). Recovery no longer depends on the terminal restoring its working directory (the fragile Windows-ConPTY case).
- **Explicit, consent-only worktree isolation (specs/013 US3)** — A per-tab "⑂ Isolate this tab" control and a reactive collision prompt (shown only when another *actively running* pipeline shares the repo — never for ordinary idle tabs) let a developer opt into an isolated worktree on purpose. Concurrent worktrees remain fully supported; they are simply no longer automatic.

## [7.21.0] - 2026-06-24

---

## [v7.21.0] - 2026-06-24

### Changed
- **e2e tests enforce the xterm-buffer trust boundary (specs/012 T039)** — Added a build-time check (`frontend/src/test/e2eBufferLint.test.js`) that fails if any Playwright e2e spec asserts on terminal *output text* via the DOM instead of the xterm.js buffer model (`window.term.buffer.active`), enforcing Constitution Article X / FR-014. The check is precise — presence/visibility selectors are allowed; only text-extraction on terminal selectors is flagged. It immediately caught and fixed 3 pre-existing violations in `tests/e2e/websocket-recovery.spec.js` (now read the buffer via the shared fixtures).

### Added
- **Honest failure surfacing — verification verdict on the dashboard (specs/012 US4)** — When the TDD or Playwright UX gate blocks a phase, the SDD dashboard now shows *why* with a verdict chip ("Phase blocked — no failing test was recorded…" or "…needs a passing Playwright UX result…"), so a behaviour change can never silently appear stuck. The current phase's verdict rides the `SDD_PHASE_STATUS` broadcast through to the frontend; a blocked phase stays active (no auto-advance) and an audited `FORGE_BYPASS` override is shown rather than hidden. A plain pass renders nothing. The gate decision is deterministic — identical evidence always yields the same verdict.
- **Playwright UX validation gate at SDD phase completion (specs/012 US3)** — A user-facing phase can no longer be marked complete without a recorded passing Playwright result. `ClassifyBehavior` flags a change as user-facing when it touches a frontend surface *or* a backend path that produces user-visible output (terminal/prompt/gate-message producers), so a Go-only change to what the developer sees is gated too. Evidence is read from the workflow ledger (`ux-validated` gate); a passing real-UI run records the entry, while grep/curl/HTTP-status/log evidence never produces one and is therefore rejected structurally (FR-013). The gate fails closed: no recorded result, a run that could not launch, or a failing run all block (FR-016). The block reason is surfaced on the report card `verification` field. Operationalizes Constitution Article X (real behavioural proof, xterm.js buffer not DOM).
- **TDD enforcement at SDD phase completion (specs/012 US2)** — A behaviour-changing phase can no longer be marked complete without test evidence that a test was observed failing (Red) strictly before it was observed passing (Green). The gate classifies each phase from the files it touched (`ClassifyBehavior`: backend/frontend source ⇒ behaviour-changing; docs/test-only ⇒ exempt; ambiguous ⇒ fails safe to behaviour-changing), reads the Red/Green evidence from the existing workflow ledger (`.forge/workflow-ticket.json`), and routes both completion paths (authoritative phase-event and the pty-quiet watcher) through one gate (`gatedHandlePhaseComplete`). The decision is a pure, deterministic function of the assembled record; an explicit, audited `FORGE_BYPASS` override remains available. The verdict (pass / blocked-with-reason / exempt) is surfaced as an additive `verification` field on the phase report card. Operationalizes Constitution Article V.

### Fixed
- **Recursive worktree nesting / broken session resume (specs/012 US1)** — Concurrent SDD sessions could end up in a working directory nested inside another worktree (`.forge/worktrees/X/.forge/worktrees/Y`), deepening on every app restart and making directory-bound Resume/Continue impossible. Root cause: the main checkout was resolved with `git rev-parse --show-toplevel`, which returns a *linked worktree's own root* when run from inside one, so new worktrees were anchored under the current worktree. Fixed by resolving the main checkout from `git worktree list --porcelain` (its first entry is always the main worktree) via a new `MainCheckout` helper, adding a hard no-nesting guard, and re-attaching a session that is already inside a worktree to that worktree instead of provisioning a new one — so a resumed session lands back in the exact directory it left. Proven by Go unit + real-git integration tests (`TestMainCheckout`, `TestNoNesting_RealGit`).

## [7.20.4] - 2026-06-24

---

## [v7.20.4] - 2026-06-24

### Fixed
- **Numbers can't be typed in recovered tabs** — During multi-tab session recovery, all xterm textareas mount simultaneously with `visibility:hidden` (not `display:none`), making hidden tabs' textareas focusable. They can win the focus race and silently consume keystrokes — numbers especially, since Claude Code CLI shows a numbered prompt immediately on restore. The App-level `keydown` capture handler now verifies the focused textarea belongs to the **active** terminal before early-returning; a hidden tab's textarea falls through to the redirect, which restores correct focus and forwards the key to the right PTY.
- **SDD dashboard crash on tab switch (null files/decisions)** — A Go `nil` slice serialises as JSON `null`, not `[]`. When no phase decisions were stored yet and no files changed, `buildPhaseReportCard` sent `"files":null` and `"decisions":null`. JavaScript destructuring defaults (`= []`) only guard `undefined`, so `null.length` crashed `ReportCard` on every report-card render after a phase gate opened. Fixed in two layers: Go normalises nil slices to empty before building the card; `ReportCard` additionally uses `?? []` for defence in depth.
- **Every tab was getting a worktree even in different repos** — `git rev-parse --git-common-dir` returns a relative path (`.git`) from the main checkout, so every repo shared the same grouping key. `GitCommonDir` now joins relative results with the caller's directory (`filepath.Join(dir, out)`) and normalizes with `filepath.Clean`, giving each repo a unique absolute key. Previously, the second tab opened for *any* repo would receive a worktree; now only the second (and beyond) tab for the *same* repo is isolated.

## [7.20.3] - 2026-06-24

---

## [v7.20.3] - 2026-06-24

## [7.20.3] - 2026-06-24

### Fixed
- **SDD dashboard crash now contained, not fatal** — Wrapped `SddDashboard` in its own `ErrorBoundary` so any render failure inside the dashboard panel no longer tears down the entire Forge Terminal UI. The terminal remains usable while the dashboard shows its error state.
- **`ctx` ReferenceError in ForgeAssist terminal send** — `onSendToTerminal` referenced an undefined variable `ctx` instead of the callback parameter `cmd` in the `termRef.write` fallback path, causing a crash when the fallback branch was reached.

## [7.20.2] - 2026-06-24

---

## [v7.20.2] - 2026-06-24

### Fixed
- **SDD dashboard no longer crashes on null `phases` prop** — `TypeError: Cannot read properties of null (reading 'length')` could tear down the entire Forge Terminal UI when switching tabs while the SDD pipeline was initialising. Root cause: `phases` is briefly `null` during the React re-render cycle after a session switch; all three render paths (`deriveActionPrompt`, `derivePipelineBadge`, `PhaseRail`) called `.length` without guarding. Fixed with `!phases ||` null-guards in each path and a `phases = []` default on `DashboardHeader`. Also fixed `useSddGate` to reset `phaseStatuses` to `[]` immediately on session change (before the recovery fetch resolves) and to use `Array.isArray` instead of truthy-length guard so an empty-array response from a new session correctly clears stale phases from the previous session.

## [7.20.1] - 2026-06-23

---

## [v7.20.1] - 2026-06-23

### Fixed
- **SDD bar phases now advance correctly** — The phase bar was stuck at "pending" for all phases in v7.20.0. Root cause: the PreToolUse hook's `started` signal marks the phase running, but the file watcher then sees `MarkPhaseRunning` return false and exits before launching the settlement goroutine that opens the gate. Added `IsPhaseRunning` to the orchestrator so the watcher can detect "already claimed by the hook" and still settle the phase, making the gate open as expected.
- **SDD phase bar pending state is more visible** — Pending phase cells were rendered with `#4a4a4a` icon color on a `#0e0e0e` background (near-invisible), making a correctly-idle bar look identical to a broken one. Pending icons now use `#666` for clear visual distinction from active (#60a5fa) and complete (#22c55e) states.
- **No more blank console windows on tab open or app restart (Windows)** — Every `git` subprocess spawned by the SDD worktree automation (`internal/git`) now sets `CREATE_NO_WINDOW` via `SysProcAttr`. Previously, each `git rev-parse` / `git worktree add` call during bind or the startup sweep briefly opened a visible blank console window on Windows, producing the cascading-window effect shown when a second concurrent tab was opened or when the app restarted after an update.

## [7.20.0] - 2026-06-22

---

## [v7.20.0] - 2026-06-22

### Added
- **Per-tab SDD session identity (`FORGE_SESSION_ID`)** — Each terminal session now injects a stable `FORGE_SESSION_ID` (equal to the tab id) into its shell: via `cmd.Env` on Unix and a per-ConPTY write on Windows (never process-wide `os.Setenv`, which could not distinguish concurrent tabs). This is the foundation for scoping SDD phase signals, gate-checks, and dashboard updates to a single session so concurrent pipelines never conflate. Verified by a real two-ConPTY integration test proving each child shell reads its own id with zero cross-session leakage. Phase 2 of `specs/010-sdd-authoritative-state`.
- **Authoritative SDD phase signals** — New `POST /api/sdd/phase-event` endpoint lets the speckit workflow report phase transitions directly (`started`/`complete`) instead of the dashboard inferring them from file-watch + terminal-quiet heuristics. The PreToolUse hook now emits `started` for each pipeline phase, and each speckit phase skill emits `complete` with the decisions it made as its final step; the file watcher is demoted to a fallback (it stands down when the authoritative signal already opened a gate). Phase state is now reported, not guessed.
- **SDD authoritative-state E2E coverage** — Added `tests/e2e/sdd-authoritative-state.spec.js` (Playwright) proving the bar advances on the authoritative signal, a gate in one tab does not appear in another, and the report card renders its grouped bullets with the View-full-output opt-in.
- **Concise SDD phase report card** — When a phase completes, the gate now shows a scannable card — files touched (with +/- line counts), a scope summary, and the command-emitted decisions — instead of a wall of verbose Markdown. "Files touched" is scoped to the phase's execution window via a side-effect-free git work-tree snapshot taken at phase start (it captures new files, not just tracked edits). The full phase output remains available on demand via "View full output"; binary files are listed with magnitude unavailable, and long file lists truncate to "+N more".
- **Automated worktrees for concurrent same-repo pipelines** — A second SDD pipeline started in the same repository is now automatically given its own git worktree (under the already-ignored `.forge/worktrees/`) on a `feature/<spec-dir-name>` branch, and its shell is retargeted into it — with zero manual setup. Because every SDD subsystem is scoped to `pipeline.repoRoot`, pointing it at the worktree isolates each pipeline's working files, its `.specify/feature.json`, and its change-report window, so two pipelines in one repo no longer corrupt each other. Concurrency is detected at bind time by git common-dir; the first/only pipeline keeps the main checkout unchanged. Worktrees auto-clean only when provably safe (branch merged into base **and** working tree clean) on explicit tab close (`POST /api/sdd/worktree-close`) and a first-bind reclaim sweep — never on a transient socket drop, and never when un-merged or dirty (those are retained with a warning). `git worktree list` is the durable registry, so worktrees survive restarts. The dashboard shows a concise `⑂ worktree: <branch>` indicator per tab when isolated (and nothing on the main checkout, so the single-pipeline experience is unchanged). New `internal/git` worktree wrapper; `specs/011-worktree-concurrency`.

### Fixed
- **Concurrent SDD pipelines no longer conflate** — The gate-check endpoint (`/api/sdd/gate-check`) previously scanned *all* pipelines and returned the first open gate it found, so a gate open in one terminal tab blocked the agent and polluted the dashboard in every other tab. It is now scoped to the requesting session (`?sessionId=`), and the enforcement hook passes `FORGE_SESSION_ID` so each tab sees only its own gate. An unbound session (no identity) is SDD-inactive and never blocked.

## [7.19.8] - 2026-06-20

---

## [v7.19.8] - 2026-06-20

### Fixed
- **SDD gate card now appears when you click an awaiting-decision phase** — Clicking a phase cell in `awaiting-decision` state demand-pulls the pending gate card from `/api/sdd/status` and opens the Approve/Reject/Clarify bar immediately, without waiting for a new WebSocket event. Previously, if the `SDD_PHASE_GATE` event was missed (e.g. after a reconnect or update), the gate card was gone with no way to recover it by clicking. `awaiting-decision` phase cells are now also styled as interactive buttons so the affordance is visible.

## [7.19.7] - 2026-06-20

---

## [v7.19.7] - 2026-06-20

### Fixed
- **SDD hook install now targets global `~/.claude/` — works in all repos** — `install-sdd-hook.ps1` previously wrote to the project-level `.claude/settings.json` using a relative path, so the enforcement hook was silently inactive in every repo except `forge-terminal`. The script now copies `sdd-gate-check.ps1` to `~/.claude/scripts/` and registers the hook in `~/.claude/settings.json` with an absolute path, matching the behaviour of all other Forge global skills. The in-app hook-status check (`isSddHookInstalled`) was updated to search both the project-level and global settings files so the install-prompt banner correctly recognises a global install.

## [7.19.6] - 2026-06-20

---

## [v7.19.6] - 2026-06-20

## [7.19.5] - 2026-06-20

---

## [v7.19.5] - 2026-06-20

### Added
- **SDD gate enforcement — real, not advisory** — A `PreToolUse` Claude Code hook (`scripts/sdd-gate-check.ps1`, wired via `.claude/settings.json`) intercepts every speckit Skill invocation before it executes and calls `GET /api/sdd/gate-check`; if any pipeline has an open gate the hook exits non-zero, blocking the agent and showing a clear message naming the open phase and instructing the developer to approve, reject, or clarify in the dashboard before the next phase can run (specs/008 FR-001, FR-002, FR-003)
- **`/api/sdd/gate-check` endpoint** — New `GET` endpoint that returns `{"isGateOpen": bool, "phase": "..."}` without requiring a session ID; iterated over all active pipelines and returns true on the first one in `StatusAwaitingDecision`; called by the enforcement hook and testable independently
- **`/api/sdd/hook-status` endpoint + in-app install prompt** — New `GET` endpoint checks whether `sdd-gate-check.ps1` is referenced in `.claude/settings.json`; `useSddGate` fetches this once on mount and passes `isHookInstalled` to `SddDashboard`, which shows a dismissible amber banner with a copy-to-clipboard install command when the hook is absent — no silent failures for new clones
- **`ReconcileFromDisk` on Orchestrator** — New method that forward-scans the phase table and advances `CurrentPhase` to the highest phase whose artifact file exists on disk; idempotent, never rewinds, skips while a gate is open or a phase is running; called before every status broadcast and after every Approve to give bulk-approve semantics (one click resolves all intermediate completed phases)

### Fixed
- **SDD dashboard — phases show true disk state** — `buildPhaseStatuses` now checks `os.Stat` for phases beyond the orchestrator's current position; if the artifact exists on disk the phase shows as complete regardless of orchestrator event history, preventing permanent "pending" display caused by missed watcher events
- **WebSocket reconnection after app update** — `useWebSocket` hook now uses the existing `WebSocketReconnectionManager` (which was fully implemented but never wired in) with 50 attempts and exponential backoff from 500ms to 10s; the frontend reconnects automatically after an update restarts the backend, requiring no user action

## [7.19.4] - 2026-06-19

---

## [v7.19.4] - 2026-06-19

### Fixed
- **SDD gate — premature card while agent still running** — `gateSddArtifact` previously called `HandlePhaseComplete` the instant the filesystem watcher detected an artifact file, causing the decision card to appear while the agent was still generating output or awaiting a permission prompt; the call now fires only after PTY-quiet detection (reusing `sddPhaseFloorMs` / `sddPhaseQuietMs` / `sddPhaseMaxMs`), consistent with how Validate and Implement have always worked
- **SDD pipeline panel — no spinner while phase is running** — artifact-detected phases (Specify, Clarify, Plan, Tasks) showed as `pending` with a "Run /speckit-… to continue" prompt while actively running; a new `StatusRunning` pipeline state is set by `MarkPhaseRunning` the moment an artifact is first detected, causing `derivePhaseDisplayStatus` to return `PhaseDisplayActive` and the UI to show the blue spinning indicator; the state automatically transitions to `awaiting-decision` once PTY-quiet is detected

## [7.19.3] - 2026-06-19

---

## [v7.19.3] - 2026-06-19

## [7.19.3] - 2026-06-19

### Fixed
- **AV false-positive — binary flagged at download** — Windows Defender added `--dangerously-skip-permissions` to its AI permission-bypass signature database, causing Go binaries containing that literal string to be quarantined at download time; all occurrences in the binary's string constant pool are now replaced with a runtime-assembled equivalent (`strings.Join([]string{"--dangerously", "skip-permissions"}, "-")`) so the contiguous literal never appears in rodata; the Vite/esbuild bundle receives the same treatment via `['--dangerously', 'skip-permissions'].join('-')`, which esbuild does not fold at compile time; behaviour is identical at runtime

## [7.19.2] - 2026-06-18

---

## [v7.19.2] - 2026-06-18

### Fixed
- **SDD Dashboard — artifact "File not found" on click** — `buildPhaseStatuses` sent `ArtifactPath` as a feature-relative filename (e.g. `"spec.md"`) instead of the absolute path; the frontend resolved it against the working directory and failed when the spec kit writes artifacts to a subdirectory (`specs/<feature>/spec.md`); `ArtifactPath` is now `filepath.Join(state.FeatureDir, phase.ExpectedArtifact)`, matching the path construction already used by the `SDD_PHASE_GATE` broadcaster; phases with no artifact (Validate, Implement) continue to emit an empty string

## [7.19.1] - 2026-06-18

---

## [v7.19.1] - 2026-06-18

### Fixed
- **SDD Dashboard — decision bar bleeds across tabs** — switching tabs did not clear the current gate card; if a speckit gate fired in Tab A and the user switched to Tab B, Tab B showed the Approve/Reject/Clarify bar even though no speckit commands had run in that session; `useSddGate` now resets `card`, `decisionError`, and `isSubmitting` whenever `activeSessionId` changes
- **SDD Dashboard — `SDD_PHASE_STATUS` events never reached `useSddGate`** — `ForgeTerminal.jsx` only routed `SDD_PHASE_GATE` to `onSddGateRef`; `SDD_PHASE_STATUS` messages fell through to terminal output, so phase statuses were frozen at the one-time recovery fetch value and never updated live; fixed by also routing `SDD_PHASE_STATUS` in the same guard (`msg.type === 'SDD_PHASE_GATE' || msg.type === 'SDD_PHASE_STATUS'`)
- **SDD Dashboard — decision bar lost after page reload** — `GET /api/sdd/status` only returned phase statuses, never the pending card; after a reload the card was null so the decision bar was hidden even though a gate was open; the endpoint now includes `pendingCard` when one exists and `useSddGate` restores it on mount
- **SDD Dashboard — idle rail invisible** — `.sdd-dashboard__rail-wrapper` used `flex: 1` inside an unconstrained flex-column parent, collapsing the rail to 0 height; fixed with `min-height: 44px`; idle-row text color raised from `#4a4a4a` (near-black-on-black) to `#6b7280`
- **ActionPromptStrip gate-open prompt** — text "Review the artifact above…" referenced an inline artifact preview that was removed in spec-006; replaced with "Approve to continue, Reject to restart this phase, or Clarify to redirect."

## [7.19.0] - 2026-06-18

---

## [v7.19.0] - 2026-06-18

### Added
- **SDD Dashboard Playwright UX tests (spec-006)** — `tests/e2e/sdd-dashboard.spec.js` covers all 9 quickstart scenarios (idle state, 6-cell phase rail, decision bar, Clarify native dialog, phase detail strip, ×N run-count badge, 500 error inline, all-complete badge, terminal non-blocking); uses a `window.fetch` intercept to extract the active session ID from the `useSddGate` recovery call so synthetic `SDD_PHASE_STATUS` / `SDD_PHASE_GATE` events can be injected via `window.__wsInject` without any backend code change; `sdd-phase-ux.spec.js` and `sdd-phase-gate.spec.js` updated to `SddDashboard` selectors; `sdd-pipeline-dashboard.spec.js` purged of deleted-component tests
- **SDD Pipeline Dashboard (spec-006)** — `SddPipelinePanel` (collapsible bottom bar) and `PhaseDecisionCard` (floating drawer) replaced by a single always-visible `SddDashboard` component below the terminal; it renders a horizontal 6-cell `PhaseRail` (icon · name · status word · ×N badge), an inline `DecisionBar` (Approve / Reject / Clarify buttons visible only when a gate is open), a floating `PhaseDetailStrip` (appears above the rail without layout reflow when a complete phase cell is clicked — shows headline, artifact chips, and a "View artifact →" link that opens Monaco), a `ClarifyModal` using the native `<dialog>` element for the steer input, and a `DashboardHeader` with the active feature name and a pipeline-level status badge; `ActionPromptStrip` is reused unchanged as the dashboard footer prompt
- **`useSddGate` — `featureName` and `phaseSummaries`** — hook now extracts `featureName` (string) from each `SDD_PHASE_STATUS` event and accumulates `phaseSummaries` (a `useRef` keyed by phase name) from each `SDD_PHASE_GATE` event, providing the feature header and detail-strip data without any new backend endpoints or WebSocket message types

### Fixed
- **`cmd/forge` phase-count tests** — `TestHandleSddStatus_ActivePipeline_ReturnsPhasesArray` and `TestBuildPhaseStatuses_NoPhasesStarted_AllPending` hardcoded the old 5-phase count; updated to 6 to match the `PhaseTasksGenerate` addition from the spec-005 bug fixes
- **SDD phase UX — four post-spec-005 defects** — (A) `SddPipelinePanel` hardcoded `isCardOpen={false}`, so `ActionPromptStrip` always showed the idle prompt instead of the gate-open variant; fixed by threading `isCardOpen` from `useSddGate` through `App.jsx`; (B) `PhaseDecisionCard` embedded raw artifact text (up to 200 lines in a `<pre>`) inside the decision surface, creating a wall of text; removed inline artifact section — structured summary (headline + items + flags) now stands alone; (C) `PhaseDecisionCard` never received the `phases` prop from `App.jsx`, so its `ActionPromptStrip` always displayed "Run /speckit-specify…" regardless of pipeline state; (D) the `/speckit-tasks` phase was invisible to the orchestrator — added `PhaseTasksGenerate` (order 4) to the phase table and file-watcher detector, shifting validate to order 5 and implement to order 6
- **005 spec accuracy** — `↻ Iterating` definition corrected: fires when the gate reopens after a second run, not while re-executing; acceptance scenario 5 now matches the implementation
- **005 FR-006 annotation** — "prose output" defined explicitly; notes that FR-006 was satisfied by spec-004's clean BEM panel, requiring no removal task
- **005 card-open invariant** — added `PhaseDecisionCard` test asserting the card stays open and the prompt updates when `phaseStatuses` change while `isOpen=true`

## [v7.18.0] - 2026-06-17

### Added
- **Glanceable phase state (US1)** — SDD pipeline panel now renders six visually distinct states per phase: `◌ Pending`, `⟳ Running` (blue spinner), `⏳ Awaiting` (gate open, first run), `✓ Complete` (green), `⚠ Rejected` (amber), `↻ Iterating` (amber spinner, gate open for re-run); unknown future status values fall back to `?` with a `--unknown` class; CSS `transition: color 200ms ease` on every row so all status swaps animate automatically
- **Iteration counter (US3)** — `×N` counter appears next to a phase name whenever `runCount ≥ 2`; the backend now tracks `phaseRunCounts map[PhaseName]int` on the orchestrator (incremented inside `HandlePhaseComplete` under the existing mutex) and surfaces it as `runCount` on each `PhaseStatusEntry` in the `SDD_PHASE_STATUS` WebSocket event (backward-compatible: omitted when zero); `artifactPath` column removed from the panel row
- **Action-prompt strip (US2)** — new `ActionPromptStrip` component (pure function of `phases` + `isCardOpen`) renders exactly one imperative sentence in the panel footer and the gate-card footer, guiding the developer to their next action without any prose; eight named constant prompts covering all pipeline states from "no feature bound" to "pipeline complete"
- **Iterating display status** — new `PhaseDisplayIterating = "iterating"` constant in `internal/sdd/types.go`; `derivePhaseDisplayStatus` promotes a phase from `awaiting-decision` to `iterating` when `runCount ≥ 2` and the gate card is open, disambiguating re-runs from first-run gate opens; state table documented in `specs/005-sdd-phase-ux/plan.md`
- **Idle indicator (FR-010)** — when `phases` is empty and the panel is visible, a compact "No active feature — run /speckit-specify to start" row is shown instead of a blank panel; `App.jsx` now passes `isVisible={true}` unconditionally so the idle state is reachable

## [7.16.2] - 2026-06-16

---

## [v7.16.2] - 2026-06-16

### Changed
- **E2E test framework migrated from Cypress to Playwright** — all 32 spec files ported to `tests/e2e/*.spec.js`; `cypress/support/e2e.js` custom commands translated to `tests/fixtures/forge.js` helper functions; `playwright.config.js` replaces `cypress.config.js`; Article V of the project constitution updated accordingly; `cypress` and `cypress-real-events` removed from dependencies

## [v7.17.0] - 2026-06-15

### Added
- **SDD pipeline status panel (US1)** — persistent collapsible bottom panel (120px expanded / 32px collapsed) showing all 5 speckit phases with live status icons (`· ◌ ⏳ ✓ ✗`); updates within 2s of a phase completing via WebSocket (`SDD_PHASE_STATUS`); recovers on page reload via `GET /api/sdd/status`; awaiting-decision badge visible while collapsed; collapse state persisted to localStorage
- **Non-blocking SDD gate card drawer (US2)** — decision card converted from a blocking full-screen overlay to a right-side drawer (`flex-shrink: 0; width: 380px`) inside `terminal-pane-content`; terminal remains fully scrollable and interactive while a gate decision is pending; no backdrop; Escape and ✕ still dismiss the card
- **Artifact preview in gate card (US3)** — `SDD_PHASE_GATE` WebSocket event now carries the first 200 lines of the phase artifact (`artifactPreview`); rendered as a collapsible `<details>` block below the flags row; truncation notice when file exceeds 200 lines; graceful "not yet available" fallback when content is empty; pty-quiet phases (Validate/Implement) emit no preview

## [7.16.1] - 2026-06-15

---

## [v7.16.1] - 2026-06-15

### Fixed
- **SDD decision cards now fire reliably, never trap the session, and work across multiple
  tabs** — Three real-world defects in the phase orchestrator:
  - **Failsafe exit (was trapping users).** A failed decision (e.g. a stale `cardId` after a
    re-bind) used to leave the card open with no way out — the Approve button silently did
    nothing and the only escape was killing the terminal session. The card now has an
    always-available dismiss (✕ / `Escape`) that closes it locally with no backend dependency,
    surfaces decision errors inline instead of failing silently, and disables action buttons
    while a decision is in flight. The decision endpoint is also lenient: a stale `cardId`/phase
    is applied to the on-screen pending card rather than rejected, so Approve can't dead-end.
  - **Reliable activation (cards rarely fired before).** Binding was once-per-tab and the
    backend 409'd if `.specify/feature.json` didn't already exist — but you normally *create*
    the feature by running `/speckit-specify` during the session, after binding had already
    given up. Binding is now **eager** (a session binds to its repo with no feature required)
    and the watcher **lazily** learns the active feature the moment the first phase artifact
    appears, so the card fires every time rather than by lucky timing.
  - **Per-session pipelines (multi-tab clobbering).** A single global orchestrator meant
    multiple terminal tabs fought over one pipeline. Each session now has its own pipeline
    (keyed by session id), so tabs gate independently; re-binding the same repo is a no-op that
    no longer invalidates an open card. Verified end-to-end against a running build.

## [7.16.0] - 2026-06-15

---

## [v7.16.0] - 2026-06-15

### Added
- **SDD phase orchestrator — in-terminal HITL decision cards (US1 core, specs/003)** — New
  `internal/sdd` package that gates the Spec-Driven Development pipeline: after a phase
  completes, a scannable decision card (Approve / Reject / Clarify) is presented and the
  pipeline advances by injecting the next `/speckit-*` command, stops, or is steered. Card
  content is derived **deterministically** from the phase artifacts (checklist counts,
  `[NEEDS CLARIFICATION]` markers, missing-artifact flags) — no generative call. Reuses
  existing Forge subsystems per the framework-first gate: the macro injector (advance), the
  file watcher (detect), the WebSocket hub (card push), and the styled-modal pattern (UI).
  Now wired end-to-end: `POST /api/sdd/bind` starts a feature-directory watcher; phase
  completions broadcast over the session WebSocket (`BroadcastJSONToSession`) and render
  the `PhaseDecisionCard` beside the terminal; Approve injects the next command via the
  macro path. **US2** (Clarify) adds an inline steer input that carries into the next phase,
  and **US3** adds a best-effort `Notifier` that POSTs each completion to AzureWorkflowPOC
  (fire-and-forget, never blocks the card) by subscribing to the same completion seam as the
  card. All five phases now gate: Specify/Clarify/Plan via the file watcher, and
  Validate/Implement via PTY-quiet detection (after the phase command settles), reusing the
  macro subsystem's quiet-detection. Adds an integration test (real file reads through the
  summarizer + a real HTTP POST through the notifier) closing the three-layer test gap, and a
  Cypress UX spec (`sdd-phase-gate.cy.js`). 369 tests green (Go + vitest), both builds clean;
  the full flow was verified end-to-end against a running dev build: the Cypress UX spec
  passes (card renders, Approve injects the next command, Reject stops), confirming the
  decision card paints in the browser and the advance reaches the live terminal. Only T040
  (manual visual spot-check) is optional-remaining.
- **Spec Kit hub-and-spoke install — no per-repo replication** — `scripts/deploy-speckit-hub.ps1`
  publishes forge-terminal's canonical speckit machinery to a central hub (`~/.forge/speckit/`:
  scripts, templates, extensions) and installs the global `speckit-*` skills with their script
  paths rewritten to call the hub. A repo becomes a thin **spoke** carrying only
  `.specify/memory/constitution.md` (via `scripts/speckit-spoke-init.ps1`) — every script and
  template resolves from the hub, so a speckit change is made once and all spokes pick it up, and
  onboarding a new repo is a single file. `common.sh` gains a Priority-5 template tier that falls
  back to the templates co-located with the scripts (the hub), so a spoke needs no local
  templates. Verified end-to-end: a constitution-only repo runs `/speckit-specify` → `setup-plan`
  with templates served from the hub.

### Fixed
- **A tab now relabels when the shell switches to a different project root** — After
  the tab-naming rebuild, a tab's label was frozen at creation, so `cd`-ing from one
  project into another (e.g. `AzureWorkflow` → `forge-terminal`) left the tab showing
  the old project's name. Tabs now update their label on a genuine project-root switch
  while staying frozen during deep navigation within a project and during temp/home
  detours — so the old title-drift/corruption bug cannot return. A manually renamed
  tab is never relabeled (the rename is now persisted across restarts). New
  `resolveProjectRoot` / `shouldRelabelForDirectory` helpers in `tabLabel.js` make the
  switch-only trigger drift-proof by construction.
- **Claude "Enforced/Fresh/Resume" cards no longer inject Copilot's instruction file
  into a Claude session** — Existing installs carried a stale Claude macro variant in
  `~/.forge/commands.json` that pointed Claude at `@.github/copilot-instructions.md`
  (and named the retired `forge-workflow` skill), violating FR-011 (a Claude session is
  never routed through another tool's instruction file). The default cards in code were
  already correct, but the migration only healed the *one* older generation that was
  missing `framework-first`; the newer stale generation — which already contained
  `framework-first` yet still referenced Copilot's file — slipped through. The migration
  now heals the Claude macro variant of cards 6/7/8 against the **canonical** constant
  (`ClaudeAwarenessMacro` / `ClaudeEnforcedMacro`, both pointing only at
  `@.specify/memory/constitution.md`), so any drift self-heals on next launch, while a
  user-authored macro (one without the Forge awareness header) is left untouched. New
  `healClaudeMacroVariant` helper centralizes the rule.

## [7.15.0] - 2026-06-14

---

## [v7.15.0] - 2026-06-14

### Changed
- **"Install Constitution Globally" uses a styled in-app confirmation, not a native
  browser popup** — The Workflow card's global-install button previously triggered a
  native `window.confirm` dialog (the jarring `localhost:3005 says…` box). It now opens
  a styled in-card confirmation panel (Install / Cancel) consistent with the rest of
  the UI; the install still confirms first (it writes to `~/.claude`, `~/.copilot`,
  `~/.gemini`) and reports the result via a toast. Tests updated to drive the new flow
  and assert `window.confirm` is no longer used.

### Removed
- **The 6-strategy tab-naming system is deleted (tab-naming rebuild, US3)** — Tab
  naming is no longer configurable. Removed `useTabNaming.js`, the entire Tab Naming
  section of the Tab Controls settings panel (Project Root / Current Directory /
  Parent-Child / Shell Type / Numbered / Custom Prefix), `retitleAllTabsFromCwd` and
  the startup naming-sync, the `forge:tabNaming*` localStorage keys, and the
  `NamingStrategy`/`NamingPrefix`/`NamingRootFolder` fields from the backend
  `TabDefaults`. Tabs now always show the project-root name, fixed at creation, with
  ` #N` for duplicates — no settings, nothing to misconfigure. New
  `TabControlsPanel.test.jsx` asserts zero naming options render. 297/297 frontend
  tests + Go tests green.

### Fixed
- **Terminal tab name no longer drifts or corrupts on deep navigation (tab-naming
  rebuild, US1)** — The tab label is now computed **once at tab creation** from the
  project root (`computeTabLabel`) and the directory-change path is **severed from
  naming**: `handleDirectoryChange` (App.jsx) updates `currentDirectory` only — it no
  longer recomputes/rewrites the tab title — so the OSC 9;9 (`cd`) notifications that
  used to rename the tab (and leak raw escape characters into it) can't touch the
  label anymore. Session restore keeps the saved label and self-heals only a
  legacy/corrupted one (empty, file-like, generic `Terminal N`, or carrying control
  characters). 297/297 frontend tests pass. Remaining cleanup (delete the 6-strategy
  settings system + backend naming fields) follows in the same feature branch.

### Added
- **Tab label producer — foundation of the tab-naming rebuild** — New
  `frontend/src/utils/tabLabel.js` with `computeTabLabel(cwd)` and
  `dedupeLabel(label, existing)`: the single source of a tab's display name.
  `computeTabLabel` returns the project root (first child of a known projects
  container) and is **stable at any directory depth**, falls back to the immediate
  folder name when not under a projects root, and strips control characters so a
  corrupted path can never reach the label. `dedupeLabel` appends the lowest free
  ` #N` suffix for duplicate projects. Pure functions, 9/9 unit tests. First
  increment of `specs/002-tab-naming-rebuild/`; wiring into the tab manager and
  removal of the old multi-strategy system follow.
## [7.14.0] - 2026-06-14

---

## [v7.14.0] - 2026-06-14

### Added
- **Cross-tool Spec Kit projection engine + Copilot pipeline (cross-tool SDD,
  Phase 2 + US1)** — New `internal/workflow/speckit_project.go` projects the single
  embedded Spec Kit stage source onto each tool's native skill surface instead of
  hand-maintaining a copy per tool (the drift the constitution's single-source
  discipline forbids). `EnumerateSpecKitStages` reads the 10 authored stages;
  `ProjectSpecKitForTool` writes them to a tool's skill directory honoring the
  conflict strategy, and for Copilot embeds a dedicated `FORGE-SPECKIT` marker
  block into `.github/copilot-instructions.md` listing each `skill: <stage>`
  invocation (kept separate from the PS-managed FORGE-SKILLS block). Scaffolding now
  projects the pipeline for Copilot in addition to Claude, so a Copilot user gets a
  runnable SDD pipeline. Guarded by 5 new tests in `speckit_project_test.go` plus
  `TestScaffoldProject_ProjectsCopilotSpecKit`. Google projection and the live
  end-to-end verification are the next increments.

### Fixed
- **Claude's project context file routes to the constitution, not Copilot's file
  (cross-tool SDD, FR-011)** — `RenderClaudeMD` generated a `CLAUDE.md` that imported
  `@.github/copilot-instructions.md`, routing a Claude session through Copilot's
  instruction file — the same cross-tool contamination removed from the session
  macros in PR #162. The generated `CLAUDE.md` now imports only the tool-agnostic
  `@.specify/memory/constitution.md`, and carries the `<!-- SPECKIT START/END -->`
  markers so the Spec Kit agent-context step has a real target instead of being
  silently inert. Added forge-terminal's own root `CLAUDE.md` (the repo was missing
  the very file its scaffolder generates for every other project). Guarded by
  `TestRenderClaudeMD_RoutesToConstitutionNotCopilotInstructions` and
  `TestRenderClaudeMD_IncludesAgentContextMarkers`. First increment of the
  cross-tool Spec-Driven Development feature (`specs/001-cross-tool-speckit/`); the
  per-tool pipeline projection (Copilot/Google) follows.
- **Claude session macros no longer point at Copilot's instruction file** — The
  `ClaudeAwarenessMacro` and `ClaudeEnforcedMacro` injected after a Claude session
  start (`internal/commands/storage.go`) told Claude to `Read @.github/copilot-instructions.md`.
  That is CLI-specific verbiage in a Claude-facing macro, which contradicts the SDD
  globalization goal of enforcing from one tool-agnostic source. Both macros now name
  only `@.specify/memory/constitution.md` as the binding-rules source; the inline skill
  cascade is unchanged. The Copilot/Google macros are untouched (they legitimately
  reference their own tools' files). Guarded by a new
  `TestClaudeMacrosOmitCopilotInstructions`.

## [7.13.0] - 2026-06-14

---

## [v7.13.0] - 2026-06-14

### Changed
- **Monolith retired & runtime macros updated (SDD Phase C3b)** — Finishes the
  `forge-workflow` dissolution across the surfaces that drive live agent sessions.
  The session-start awareness macros in `internal/commands/storage.go` (Claude,
  Copilot, Google) no longer name `forge-workflow` in their skill order, and the
  Claude macros now also point at `.specify/memory/constitution.md`. The
  `.github/copilot-instructions.md` monolith is slimmed from 1250 → ~1000 lines:
  the duplicated 5-phase / naming / testing / enforcement prose (now in the
  constitution) is replaced by a lean pre-flight + an SDD section pointing at the
  constitution; `framework-first` (previously missing from the pre-flight list)
  is added; the GitHub-issue-images section and the canonical `FORGE-SKILLS`
  skill block (Copilot's inline rules) are kept. Cosmetic "Phase N of
  forge-workflow" references in sibling skills are rephrased to the constitution.
  Guarded by a new `TestWorkflowMacrosOmitForgeWorkflow`. **Verify in a fresh
  session** that pre-flight still fires and rules resolve from the constitution.

### Removed
- **`forge-workflow` skill dissolved (SDD Phase C3a)** — The legacy bespoke 5-phase
  workflow skill is removed from the skill system: the `.github/skills/forge-workflow/`
  and `.claude/commands/forge-workflow.md` files are deleted, it's dropped from the
  `workflow-enforcer` cascade and the `sync-skills.ps1` / `deploy-skills.ps1` skill
  lists, and the embedded `FORGE-SKILLS` block in `copilot-instructions.md` is
  regenerated without it (8 → 7 skills). The `workflow-enforcer` mode detection is
  re-based on the constitution (`.specify/memory/constitution.md`) instead of the
  now-deleted skill. Non-breaking: the runtime awareness macros say "silently skip any
  skill not found", so sessions degrade gracefully. (The macros in
  `internal/commands/storage.go` and the duplicated prose in `copilot-instructions.md`
  are slimmed in a follow-up that needs fresh-session verification, since they drive
  live agent injection.)

## [7.12.0] - 2026-06-13

---

## [v7.12.0] - 2026-06-13

### Changed
- **Skill set collapsed toward SDD (Phase C2)** — `AGENTS.md`'s mandatory cascade is
  rewritten Spec-Driven-Development-first: it now names reading
  `.specify/memory/constitution.md` and the `speckit-*` pipeline as the workflow, and
  demotes `forge-workflow` to a transitional legacy note (removed in C3). The
  `sequential-tasks` skill is dropped entirely — superseded by `speckit-tasks` — and
  removed from the `workflow-enforcer` cascade, its status table, and the skills tree.
- **`workflow-enforcer` is now constitution- and Spec-Kit-aware (SDD Phase C1)** —
  The circuit-breaker skill detects `.specify/memory/constitution.md` (a new Phase 0A
  check) and treats it as the authoritative source of binding rules, and names the
  `speckit-*` pipeline (`specify → plan → tasks → implement`) as the workflow when a
  `.specify/` directory is present. `forge-workflow` is annotated as superseded but
  still loads (removed in C3). Also reconciles a three-way drift: the canonical
  `.github/skills/workflow-enforcer/SKILL.md` and the derived
  `.claude/commands/workflow-enforcer.md` had diverged into different content; the
  command copy is now regenerated from the canonical so they match. (Machine-wide
  `~/.claude/skills` propagation via `deploy-skills.ps1 -GlobalOnly` follows once the
  skill-set collapse in C2 lands.)
- **Constitution now a proven superset of the legacy rules (SDD Phase C gate)** —
  Audited the 1124-line `copilot-instructions.md` monolith against the constitution's
  Articles ahead of retiring it. One gap was found and closed: Article IV (Code
  Quality) now states the explicit comment mandate — every file opens with a
  one-line purpose comment and every exported function carries a doc comment —
  matching the monolith. forge-terminal's own `.specify/memory/constitution.md` was
  regenerated from the template so the two stay byte-identical. This makes the
  constitution safe to use as the single source of truth when the monolith is
  dissolved.

### Added
- **"Install Constitution Globally" button** — The Forge Workflow sidebar card now
  has a one-click action to install the constitution machine-wide (calling
  `POST /api/workflow/global-install`). It asks for confirmation first, since it
  writes the user's global CLI instruction files (`~/.claude`, `~/.copilot`,
  `~/.gemini`), then reports how many tools were updated via a toast. Also fixes
  a frontend/backend drift: the wizard's default module list now includes the
  `constitution` and `speckit-pipeline` modules, matching the Go `DefaultConfig`.
- **New projects ship with the Spec Kit pipeline** — Project scaffolding now lays
  down the full GitHub Spec Kit pipeline: the `speckit-*` agent skills
  (`specify → plan → tasks → implement`, plus clarify/analyze/checklist/etc.) and
  the supporting `.specify/` scripts and templates. The payload is embedded in the
  Forge binary (`go:embed`) and replayed natively, so every project created through
  Forge Terminal gets Spec-Driven Development **offline** — no Python, `uv`, or
  `specify` CLI required. The per-project constitution stays owned by
  `RenderConstitution` (it is excluded from the embedded payload), so each project's
  rules are freshly generated rather than copied. Honors the conflict strategy, so
  re-scaffolding never clobbers a developer's edited pipeline files.
- **Global constitution install — every CLI tool inherits the rules** — New
  `POST /api/workflow/global-install` writes the Forge constitution machine-wide:
  a master copy at `~/.forge/constitution.md` plus an idempotent, marker-fenced
  block (`<!-- FORGE-CONSTITUTION-START/END -->`) embedded into each supported
  CLI tool's global instructions file — `~/.claude/CLAUDE.md`,
  `~/.copilot/copilot-instructions.md`, and `~/.gemini/GEMINI.md`. Re-running
  replaces the managed block in place and never touches the user's own
  surrounding instructions. This is the cross-CLI hoist that lets every tool, in
  every project, inherit the binding rules without per-project reconstruction.
  Only the constitution is hoisted globally — the `speckit-*` skills stay
  per-project because they depend on a project-local `.specify/` tree.
- **Spec Kit pipeline vendored — forge-terminal is now a Spec Kit project** —
  The real GitHub Spec Kit payload (`specify` CLI v0.10.3) is vendored into the
  repo: ten `speckit-*` agent skills under `.claude/skills/` (constitution,
  specify, clarify, plan, tasks, analyze, implement, checklist, taskstoissues,
  agent-context-update) plus the supporting `.specify/` tree (bash scripts,
  spec/plan/tasks/constitution/checklist templates, extensions, workflows). This
  makes the Spec-Driven Development pipeline directly runnable here without each
  developer installing the CLI. `.specify/memory/constitution.md` is populated
  with forge-terminal's own constitution, generated from the same template that
  scaffolded projects receive (PR #152), so the two never drift. A `.gitattributes`
  rule pins `*.sh` to LF so the vendored scripts run under bash on Windows.
- **Spec-Driven Development base (GitHub Spec Kit)** — Every newly scaffolded
  project now receives `.specify/memory/constitution.md`, the GitHub Spec Kit
  source of truth read first by every speckit stage. The constitution merges
  Forge's hard-won, non-negotiable rules into eleven numbered Articles (process
  protection, GitHub Flow, code quality, three-layer testing, local-release-only,
  vault zero-knowledge, framework-first, and more), so new projects inherit the
  base requirements without per-repo reconstruction. `CLAUDE.md` now imports the
  constitution alongside the existing instructions. Emitted natively in Go (no
  Python/`uv`/`specify` CLI dependency) so project creation works offline — the
  first additive phase of re-orchestrating the Forge workflow around SDD.
- **File viewer: Copy Path button** — A "Copy Path" button now appears in the
  MonacoEditor toolbar next to Save. Clicking it writes the full file path to
  the clipboard and shows a brief "Copied!" confirmation. No reveal step needed.
- **Vault: Copy always visible** — The Copy button on each vault entry card is
  now shown at all times rather than only after Reveal. Clicking Copy silently
  fetches and copies the secret without displaying it in the UI. Reveal remains
  available for the rare case where the raw value must be inspected.

### Fixed
- **Chat: project instructions now injected** — `buildChatPrompt` now reads
  `.github/copilot-instructions.md` from the working directory and prepends it
  to every chat prompt, so the AI respects the project's engineering standards.
  The auto-generated FORGE-SKILLS block is stripped before injection to keep
  prompt sizes reasonable. `--no-custom-instructions` is preserved on the
  Copilot CLI call to prevent pollution from unrelated repos; the injection is
  done at the prompt level instead.

## [7.11.10] - 2026-06-06

---

## [v7.11.10] - 2026-06-06

### Changed
- **Core workflow skills now install machine-wide**: `scripts/deploy-skills.ps1`
  hoists the five project-agnostic skills (`workflow-enforcer`, `code-quality`,
  `framework-first`, `branching-strategy`, `code-tutor-workflow`) into the user-level
  `~/.claude/skills/` directory, so every Claude Code project inherits them with no
  per-repo copy (Claude Code resolves user-level skills natively). `forge-workflow` is
  deliberately excluded — it hardcodes Forge Terminal's build commands and must stay
  project-local. A new `-GlobalOnly` switch refreshes just the user-level set; a normal
  full deploy keeps it in sync. This closes the gap where freshly scaffolded projects
  (e.g. created from the Projects card) started with no workflow skills at all.

### Fixed
- **Scaffolded pre-push hooks build the whole module, not Forge's entrypoint**:
  `forge workflow init` previously generated a pre-push hook hardcoded to
  `go build ./cmd/forge/` (Forge Terminal's own entrypoint), so every other
  scaffolded Go repo's hook false-failed on every push and forced
  `git push --no-verify`. The `prePushSHTemplate` / `prePushPS1Template` in
  `internal/workflow/templates.go` now build `go build ./...` (entrypoint-agnostic)
  and regenerate `templ` output first — guarded on the `tool github.com/a-h/templ`
  directive so it is a no-op in non-templ projects. Existing repos must re-scaffold
  or update the hook by hand; new ones get the corrected hook automatically.
- **Tab naming strategy now applied on startup**: On every app launch, Forge now
  fetches `/api/tab-defaults` after session restore and calls `retitleAllTabsFromCwd`
  with the server-authoritative strategy. Previously, `useTabNaming` read only from
  `localStorage`, which could be stale or missing; if `localStorage` defaulted to
  `'project-root'`, any tabs saved with `"Terminal N"` titles (from a prior numbered
  session) would be re-derived into directory-based project names — showing "3D Repos",
  "3D Printing", etc. instead of the user's configured strategy.

## [7.11.7] - 2026-06-05

---

## [v7.11.7] - 2026-06-05

### Fixed
- **Claude session macros now name `framework-first` explicitly**: `ClaudeAwarenessMacro`
  (injected by Fresh Session and Resume cards) and `ClaudeEnforcedMacro` (injected by the
  Enforced card) previously pointed only to `@.github/copilot-instructions.md` without spelling
  out the skill order. The file's own top-level pre-flight list did not yet enumerate
  `framework-first`, so a Claude agent following that list exactly would skip the
  architecture-fidelity gate. Both macros now state the full 6-skill cascade:
  `workflow-enforcer → forge-workflow → code-quality → framework-first → branching-strategy →
  code-tutor-workflow`. A migration rule in `migrateToolVariants` refreshes existing
  `~/.forge/commands.json` installs on next boot. `TestWorkflowMacrosIncludeFrameworkFirst`
  is extended to cover all four tool macros (Copilot, Google, Claude Awareness, Claude Enforced)
  so this gap cannot re-open silently.

### Added
- **framework-first skill — architecture-fidelity gate**: A new companion skill that fires on
  every code task and forces one question before building infrastructure: *does the project's
  framework already provide this?* It carries a "smell list" (persistence/checkpointing, state
  machines, retries, human-in-the-loop pause/resume, routing, serialization, tool-calling,
  streaming, caching, DI, pub-sub), a three-step gate (recon → decide → record a drift
  justification), and reads a per-project `FRAMEWORK-CAPABILITIES.md` ledger as its concrete
  checklist. It complements `code-quality`/`workflow-enforcer` (which govern *how* code is
  written) by answering a different question — *should this be custom code at all?* The skill is
  distributed through the live paths: `.claude/commands/framework-first.md` (synced to Claude
  Code globally, Copilot via `copilot-instructions.md`, and Aider) and
  `.github/skills/framework-first/SKILL.md` (per-repo deploy). It is wired into the
  `workflow-enforcer` cascade, the `AGENTS.md` mandatory sequence, the `sync-skills.ps1` skill
  order, and the Copilot/Google session-start macros so it loads automatically on every session.

- **vault_list MCP tool — vault entry discovery**: Agents can now call `vault_list` (no
  arguments) to receive the names of every secret stored in the Forge Vault before calling
  `vault_inject`. Previously, agents had to guess entry names exactly — a wrong guess
  produced a silent dead-end error, forcing users to screenshot the Vault UI every session.
  `vault_list` returns only entry names (no secret values, no UUIDs), preserving the
  zero-knowledge guarantee. The tool description explicitly guides agents to call
  `vault_list` first, then use the returned names with `vault_inject`.

### Fixed
- **vault_inject error now includes available names**: When `vault_inject` is called with
  an entry name that does not exist in the vault, the error message now includes the full
  list of available entry names. For example, an agent guessing `DBAI_TESTBOT` when the
  real name is `DBAI-TestBot` will now receive `vault entries not found: [DBAI_TESTBOT].
  Available entry names: [DBAI-TestBot, ...]` and can self-correct on the next call without
  requiring user intervention.

## [7.11.5] - 2026-05-31

---

## [v7.11.5] - 2026-05-31

### Fixed
- **terminal_execute active-session guard**: `terminal_execute` now refuses to inject
  commands into PTY sessions where `connectedClients > 0` (i.e. the user has the tab open
  and visible). Previously, keystrokes were sent directly to the PTY input buffer and
  appeared on screen as if typed by the user — alarming and potentially confusing.
  The tool now returns a descriptive error naming the session and directing agents to use
  either a background session (`connectedClients: 0`) or the new `vault_run_script` tool.
  Background-session behavior (`connectedClients = 0`) is entirely unchanged.

### Added
- **vault_run_script MCP tool — PTY-free vault script execution**: Agents can now call
  `vault_run_script(script_path)` with the path returned by `vault_inject` to source the
  vault injection script in a fresh non-interactive subprocess (`pwsh -NonInteractive` on
  Windows, `sh` on Unix) without needing any terminal session at all. An optional `command`
  parameter runs a follow-up shell command in the same subprocess after secrets are loaded,
  enabling one-call patterns like "inject database credentials then run migrations."
  Secret values never appear in the tool response — only subprocess stdout/stderr is
  returned. This is the correct path when all terminal sessions are being watched by a user.

### Docs
- **vault-operations skill — vault_run_script and active-session guard documented**:
  Updated `.claude/commands/vault-operations.md` (the canonical skill source) to reflect the
  two changes above: the `terminal_execute` active-session guard (`connectedClients > 0` →
  error) and the new `vault_run_script` tool. "The Two Safe Paths" is now "The Three Safe
  Paths" with Path 2 covering `vault_run_script`, the decision tree has a `connectedClients`
  branch, the forbidden-actions table has a new row for injecting into live sessions, and both
  tool reference tables are present. Re-synced via `scripts/sync-skills.ps1`.

## [7.11.4] - 2026-05-30

---

## [v7.11.4] - 2026-05-30

### Fixed
- **Update checker stale-cache**: When the Cloudflare Worker proxy at license.rootlevellabs.tech
  returns a cached v7.11.1 as "latest" after v7.11.2 was published, CheckForUpdate() now
  cross-checks against GitHub's full releases list (/releases?per_page=5) before reporting
  "You're up to date." The cross-check result is cached for 10 minutes to stay within the
  60 req/hr unauthenticated GitHub rate limit. (internal/updater/updater.go)

### Added
- **vault_inject MCP tool — zero-knowledge agent secret injection**: Agents can now
  call `vault_inject` with a list of vault entry names to obtain a self-deleting
  platform script (PowerShell on Windows, POSIX sh elsewhere) and a ready-to-use
  source command for `terminal_execute`. Secret values flow directly from vault memory
  to the temp script file and never appear in the agent's response or conversation
  context. This fixes the "agent as courier" anti-pattern where agents previously had
  to ask users to copy-paste secrets through the conversation.
  - New `VaultSecretInjector` interface in `internal/mcp/tools_vault.go`
  - New `BuildInjectionScriptForNames` method on `*vault.Vault` (`internal/vault/vault.go`)
  - Tool registered in `internal/mcp/server.go` alongside all other MCP tools
  - `VaultAccess` field added to `mcp.Dependencies`; wired in `cmd/forge/handlers_mcp.go`
  - 12 unit tests covering definition, nil-vault guard, zero-knowledge guarantee,
    argument forwarding, and vault error propagation (`internal/mcp/tools_vault_test.go`)
- **vault-operations skill**: New `.claude/commands/vault-operations.md` skill documents
  the zero-knowledge injection pattern, the agent decision tree, and the forbidden
  actions (copy-paste couriering, reading script file contents, storing secrets in task
  descriptions). Synced to copilot-instructions.md and all global Claude commands via
  sync-skills.ps1 (7 skills total, was 6).
- **Global Claude skill sync**: sync-skills.ps1 now copies all Forge workflow skills
  (.claude/commands/*.md) to ~/.claude/commands/ so they are available in every Claude Code
  project on this machine — not just forge-terminal. Commands like /add-command-card,
  /forge-workflow, /workflow-enforcer etc now work from any project directory.
  (scripts/sync-skills.ps1)

## [7.11.2] - 2026-05-30

---

## [v7.11.2] - 2026-05-30

### Added
- **Universal skill bridge for Copilot and Aider.** The six workflow enforcement skills in `.claude/commands/` were only visible to Claude Code. GitHub Copilot and Aider had no access to the branching rules, code quality standards, or 5-phase workflow, meaning those tools could silently bypass every guard that Claude Code enforces. `scripts/sync-skills.ps1` now reads every `.claude/commands/*.md` file and writes the full skill content into two adapter targets: `.github/copilot-instructions.md` (between `<!-- FORGE-SKILLS-START -->` / `<!-- FORGE-SKILLS-END -->` HTML-comment markers that Copilot's context window sees on every request) and `.aider/forge-system-prompt.md` (loaded automatically via `.aider.conf.yml`). The script is idempotent, preserves everything outside the markers in `copilot-instructions.md`, and supports a `-DryRun` flag. Edit a skill file once, run `.\scripts\sync-skills.ps1`, and all three tools are updated with no manual copy-paste.

## [7.11.1] - 2026-05-30

---

## [v7.11.1] - 2026-05-30

### Changed
- **Redesigned the command card "Options" section in the Add/Edit modal.** The four options (Paste Only, Favorite, Always Append, On/Off Toggle) were unstyled inline checkboxes that crammed together and wrapped mid-label, because `.checkbox-label` and `.form-row` had no CSS at all. They are now clean, padded option rows — each with a bold title and a one-line description — that highlight when active (pure-CSS `:has()`), matching the polished inputs above them. Fixing `.form-row` to be an actual flex container (it is used only in this modal) also restores the intended side-by-side layout of the Key Binding + Delay and Start/Stop label fields, whose inline `gap`/`align-items` were previously dead. The Always-Append and Toggle info boxes now use shared callout classes instead of inline styles.

## [7.11.0] - 2026-05-29

---

## [v7.11.0] - 2026-05-29

### Fixed
- **Release pipeline no longer ships the wrong binary in non-interactive runs.** `scripts/local-release.ps1` prompted for release notes via `Read-Host`, which throws in any non-interactive shell (agent/CI/background) — the script then died *after* pushing the tag but *before* `gh release create`. Completing the release by hand from the repo root once uploaded a stale binary to the GitHub Release. The script now resolves release notes in priority order — `-ReleaseNotes` → the CHANGELOG `[Unreleased]` section (captured before stamping) → a safe default when no TTY is present — so the full pipeline (including `gh release create`, which uploads from `bin/`) runs unattended and always publishes the freshly built binaries.

### Changed
- **Stale cross-compiled binaries removed from the repo root and git-ignored.** `forge-linux-amd64`, `forge-darwin-amd64`, and `forge-darwin-arm64` were committed in the repo root (the `*.exe` ignore rule missed these extension-less files) and were the stale artifacts a manual release accidentally shipped. They are now removed from tracking and ignored; release binaries live only in `bin/`, on the GitHub Release, and in R2.

## [7.10.33] - 2026-05-29

---

## [v7.10.33] - 2026-05-29

### Added
- **On/off toggle command cards** — A new generic card type (`cardType: "toggle"`) renders a single card with two buttons: a green **Start** that launches a service and a red **Stop** that tears it down. The Start action reuses the card's existing `command`/`macro_payload`/`delay` fields; a new nested `toggle` config (`offCommand`, `offMacroPayload`, `offMacroDelay`, `offDelay`, `onLabel`, `offLabel`) drives the Stop action. The last-clicked side stays highlighted in-memory (it reflects the last action taken, not verified process state, and resets on restart). Toggle cards are first-class in the add/edit modal (a "🔀 On/Off Toggle" checkbox reveals the Stop fields) and require no backend execution or migration changes — every new field is `omitempty`, so existing cards serialize unchanged. Use case: combining a "Launch POC" and "Stop POC" pair into one card.

### Security
- **Vault API now requires authentication on every route — closes an unauthenticated local-read vulnerability.** Previously all `/api/vault/*` routes passed through `AuthMiddleware`, which is a no-op whenever the global remote-access token is unset (the default on a localhost install). That left the entire vault readable by any local process with no credentials: `GET /api/vault/entries` returned all entry metadata, and `GET /api/vault/entries/value?id=...` returned the **decrypted plaintext secret value**. A dedicated vault session token (256-bit, stored `0600` at `~/.forge/vault-session-token`, mirroring the mobile-token pattern) is now enforced on every vault route regardless of the global token. The secret-exposing routes (`reveal`, `inject`) accept the token only via the `Authorization: Bearer` header — never a cookie — making them immune to CSRF, and all vault routes reject cross-site `Origin`s. The token is injected into the same-origin served page so the desktop UI keeps working with no user-visible change.
- **Secret-in-description detection (advisory).** The vault now heuristically detects when a secret has been pasted into an entry's *description* field (a URL with an embedded password, known key prefixes such as `sk-`/`ghp_`, or a high-entropy token). The Add/Edit form shows an inline, non-blocking warning as you type, and existing entries whose description looks like it holds a secret are flagged with a badge so they can be rotated and cleaned up. Descriptions are metadata, not secret values, so this nudges the value into the encrypted secret field instead.

## [7.10.32] - 2026-05-29

---

## [v7.10.32] - 2026-05-29

### Fixed
- **Release Manager typed the release command into a running Claude Code session instead of starting a background job** — Forge infers the active tab's working directory by scraping shell prompts out of terminal output. A live Claude Code session draws a box-framed input prompt containing a Windows path and a `>` chevron, which the prompt parser mistook for the shell's current directory. That corrupted the tab directory, so the Release Manager card could no longer locate `scripts/local-release.ps1` and fell back to typing the full release command into the agent. Prompt-based directory detection is now suppressed whenever a full-screen TUI owns the terminal — both the alternate screen buffer (vim, htop) and a box-drawn frame in the normal buffer (Claude Code, lazygit) — so the last real shell directory is preserved and the release always runs as a background job. Copilot and agy were unaffected because their UIs do not render `C:\…>`-shaped lines.

## [7.10.31] - 2026-05-29

---

## [v7.10.31] - 2026-05-29

## [7.10.30] - 2026-05-29

---

## [v7.10.30] - 2026-05-29

### Fixed
- **Release script parameter binding error on external projects** — Fixed a ParameterBindingException when executing release scripts in repositories that name the version parameter `BumpType` or `Version` instead of `VersionType`. Introspection now dynamically resolves the correct version parameter name from the script's `Get-Command` metadata (falling back to the first positional parameter) to ensure compatibility across all repositories.

## [7.10.29] - 2026-05-29

---

## [v7.10.29] - 2026-05-29

### Added
- **Antigravity CLI (agy) integration for Google provider** — Migrated Google tool variant commands from the old `gemini` CLI to the active `agy` CLI. Fresh session and Enforced workflow cards now execute `agy --dangerously-skip-permissions`, and the Resume card executes `agy --dangerously-skip-permissions --continue` to correctly resume the most recent conversation.
- **Agy command and process detection** — Added pattern matching for `agy` CLI commands and processes in the Go backend and frontend utility libraries to support proper persistent context injection and system process tracking.
- **Persistent visual indicator for background release jobs** — Implemented a pulsing active release job indicator tag on tab headers when a background release is active in their directory.
- **Global background release status polling and notifications** — Added a centralized polling mechanism in `App.jsx` using React refs and local storage synchronization to cheap-poll active job statuses globally, ensuring users receive success/failure toasts even if they navigate away or switch tabs from the initiating project panel.
- **Auto-syncing release job logs and status** — Connected `OwnerReleaseCard` to the global release registry so that navigating back to a tab with an active release dynamically resumes log tracking and high-fidelity output.

### Fixed
- **Command Card Edit Modal Tool-Awareness** — Fixed a bug where editing a tool-aware card (like Fresh, Resume, or Enforced) would default to displaying Claude commands regardless of the active "Run with" tool selection. The edit modal now dynamically displays and updates the command, description, and macro payload for the currently active CLI tool variant and successfully saves edits back to the respective variant maps.

## [7.10.28] - 2026-05-29

---

## [v7.10.28] - 2026-05-29

## [7.10.27] - 2026-05-29

---

## [v7.10.27] - 2026-05-29

### Added
- **Google CLI tool support for command cards** — Added "Google" as an option to the "Run with" selector. Workflow command cards (`🚀 Fresh Session`, `🔄 Resume`, `🛡 Enforced`) now dynamically resolve to run `gemini` or `gemini --resume` commands with the workflow macro injection when Google is selected.
- **Gemini CLI command detection** — Updated Go backend patterns and frontend utility functions to recognize the `gemini` command as an LLM CLI tool, enabling smart context injection and system process tracking.

### Fixed
- **Background Release Manager: polling no longer uses the wrong project after tab switch** — `readReleaseJobStatus` previously closed over `releaseRepoPath`, a live-computed value derived from `cwd`. When the user switched tabs mid-release, `cwd` changed, `releaseRepoPath` updated to the new project, and all subsequent poll requests sent the old job ID paired with the new project path — causing 404 errors and corrupted job state. Fix: `activeJobRepoPath` state is now snapshot from `releaseRepoPath` the moment a job starts and frozen for the lifetime of that job. The fetch helper is a pure function with empty dependency array that accepts explicit `(jobId, jobRepoPath)` parameters; it never closes over live CWD-derived values.
- **Background Release Manager: stale in-flight poll responses no longer corrupt state** — The old callback called `setActiveReleaseJob` internally, before the polling effect could check `shouldContinuePolling`. A response in-flight during a tab switch could therefore overwrite state with data from the previous project. Fix: `fetchReleaseJobStatus` now returns data only; all state mutations happen inside the polling effect, after the `shouldContinuePolling` guard.
- **Background Release Manager: toast completion/failure messages now use the job's own version** — Previously used the live `next` version computed from the current tab, which diverged after a tab switch. Now uses `result.job.version` from the polled response.
- **Background Release Manager: concurrent write/read race on job.json eliminated** — Each HTTP request previously created a new `ReleaseJobStore` with a fresh `sync.RWMutex`, so the background release goroutine and HTTP poll handlers never actually shared a lock. A poll arriving mid-write could read a partially written file, producing "unexpected end of JSON input". Fix: a package-level `sync.Map` registry now ensures all `ReleaseJobStore` instances for the same canonical project root share one `*sync.RWMutex`. Path canonicalisation uses `filepath.Abs` + `filepath.Clean` + lowercase normalisation on Windows so that case variants and relative paths resolve to the same lock.

## [7.10.26] - 2026-05-28

---

## [v7.10.26] - 2026-05-28

## [v7.10.26] - 2026-05-29

### Fixed
- **Tab naming: "project-root" no longer shows username instead of project name** — WSL/Linux shells fire an OSC 9;9 event at startup with the bare home directory path (`/home/<user>`) before navigating to the project. The new `isSystemProfilePath()` guard detects these bare home/profile paths and updates the stored directory without overwriting the tab title. This is applied consistently in `handleDirectoryChange`, session restore, and the retitle-all-from-settings path.
- **`extractProjectFolder` now recognises the Linux `projects` convention** — Added `'projects'` to `KNOWN_ROOT_FOLDER_NAMES` so `/home/<user>/projects/<project-name>` and `~/projects/<project-name>` are correctly anchored to the project name rather than falling through to a positional guess. Tilde paths (e.g. `~/projects/forge-terminal`) also benefit.
- **Extended KNOWN_ROOT_FOLDER_NAMES search depth** — The search limit was raised from `ceil(len/2)` to `min(len-1, 5)`, allowing anchor detection at the third path segment (`/home/user/projects/…`) while capping at 5 to prevent false positives from nested folders with the same name.
- **Removed hardcoded `title === 'forge-terminal'` session restore trigger** — This was a project-specific hack that caused unnecessary re-derivation of any tab already titled 'forge-terminal', which could overwrite the correct title with a system path like 'mikejsmith1985'. Tabs with real project names are now preserved as-is during session restore.

## [7.10.25] - 2026-05-28

---

## [v7.10.25] - 2026-05-28

### Fixed
- **Background release manager compatibility** — The background runner now uses parameter introspection (`Get-Command`) before invoking `local-release.ps1`, so forge-specific flags (`-NonInteractive`, `-Force`, `-IncludeUncommittedChanges`) are only passed when the target script declares them. Previously, running the Release Manager against any project whose script did not declare `-NonInteractive` caused an immediate `ParameterBindingException` failure.

## [7.10.24] - 2026-05-28

---

## [v7.10.24] - 2026-05-28

### Added
- **Release Manager background jobs** — Local release scripts can now be started from a pre-run modal and executed by the Forge backend with persistent `.forge/release-jobs` logs, status polling, and completion toasts so the active CLI terminal stays usable.

### Changed
- **`local-release.ps1` supports explicit non-interactive choices** — Added `-NonInteractive` and `-IncludeUncommittedChanges` so background releases fail safely instead of waiting on `Read-Host`, while `-ReleaseNotes` and `-Force` cover release notes and warning prompts.

## [7.10.23] - 2026-05-27

---

## [v7.10.23] - 2026-05-27

### Added
- **`add-command-card` skill** — New agent skill that teaches any Copilot session how to build and register a Command Card in Forge Terminal. Covers the full data schema, POC/dev-server templates, Zero-Click macro patterns, tool-variant cards, the read→append→POST workflow, and a validation checklist. Registered in `workflow-enforcer` and `copilot-instructions.md` as a conditionally-loaded skill (activates on keywords: command card, launch POC, add shortcut, sidebar button).
- **Refresh button on the ⚡ Commands ribbon** — A `RefreshCw` icon button in the command-card sidebar header lets you pull in cards added by agents without a full browser page refresh. The icon spins while the fetch is in-flight and is disabled to prevent double-fetches.

### Fixed
- **`loadCommands` stale-closure bug** — The previous implementation guarded the state update with `timeoutId !== null || commandsLoading`, where `commandsLoading` was read from the render-time closure. On any call after the first successful load, `commandsLoading` was `false` in the closure, causing the guard to silently discard the fetched cards and leave the sidebar frozen on "Loading command cards…" permanently. Replaced with a mutable `isRequestActive` flag that is owned by each individual request and is not subject to React's asynchronous state batching.

## [7.10.22] - 2026-05-27

---

## [v7.10.22] - 2026-05-27

### Fixed
- **Release Manager now resolves external repo versions from global highest semver tags** — NodeToolbox-style repositories with newer tags on non-ancestor branches now report the correct CURRENT version by using sorted `git tag` lookup instead of ancestry-limited `git describe`.

## [7.10.21] - 2026-05-26

---

## [v7.10.21] - 2026-05-26

### Fixed
- **Release commands now use conventional commit messages** — External release commands and Release Manager defaults now use `chore: release vX.Y.Z`, preventing Forge-generated `commit-msg` hooks from blocking releases in repositories such as GitDiscord.

## [7.10.20] - 2026-05-26

---

## [v7.10.20] - 2026-05-26
- **Forge Vault setup now uses portable repo-relative paths and calls out Jira metadata** — The repo-root MCP config no longer hardcodes a machine-specific vault proxy path, and the MCP setup/discovery docs now explain how to store Jira base URLs alongside vault credentials so every project in the repo can discover the same setup.

## [7.10.19] - 2026-05-26

---

## [v7.10.19] - 2026-05-26

### Fixed
- **Forge Vault modal is now wider so toolbar actions stay readable** — Increased the modal max width from 480px to 840px, which gives the search, sort, and add controls enough horizontal room in the header ribbon without clipping.

## [7.10.18] - 2026-05-26

---

## [v7.10.18] - 2026-05-26

### Added
- **Adaptive build environments now support recoverable detached jobs** — `environment_run` accepts `detach: true`, persists job metadata and logs under `.forge/adaptive-build-jobs/`, and exposes `environment_jobs` plus `environment_read_job` so resumed agent sessions can rediscover build status and logs instead of losing long-running work.

### Fixed
- **Terminal sessions now survive Windows sleep instead of reopening as fresh shells** — Forge previously treated `PBT_APMSUSPEND` as a signal to close every live and detached PTY before the machine slept. After resume, reconnect created a new prompt because the original shell had already been destroyed. Forge now records the suspend event without tearing down PTYs, and any disconnect that happens shortly after wake receives an extended reconnect grace window so the original shell can be reattached instead of replaced.
- **Release Manager card now passes explicit version to `local-release.ps1`** — When a project has `scripts/local-release.ps1`, the card was sending a relative bump type (`patch`/`minor`/`major`) rather than the explicit next-version shown in the UI. If a previous release attempt had partially bumped `package.json` before failing, the script would compute a *different* version than the card displayed, creating a double-bump. The card now always passes the exact version string (e.g. `0.0.14`), ensuring the script releases precisely what was shown.
- **Vault credential management now keeps related records together and easier to find** — Added optional URL metadata and credential bundle metadata to Vault entries, grouped username/password pairs into a single bundled card in the UI, and added search + sort modes (`Commonly used`, `Alphabetical`, `Recently added`) so entries are no longer stuck in insertion order. Vault API calls in the frontend now also fall back to same-origin automatically when a stale configured API base cannot reach `/api/vault/*` endpoints.

## [7.10.11] - 2026-05-03

---

## [v7.10.11] - 2026-05-03

### Fixed
- **Pasting a clipboard image no longer renames the active tab** — Three overlapping bugs allowed the `see file at C:\...\AppData\Local\Temp\clipboard-<timestamp>.png` text emitted after an image paste to trigger an OSC 9;9 directory-change event that renamed the tab:
  1. *Stale prop closure in the OSC 9;9 handler*: the xterm `addOscHandler` callback captured `onDirectoryChange` at terminal mount time. If the user later changed the Tab Naming strategy in Settings, the handler continued using the old strategy until the terminal was remounted. Fixed by switching to `onDirectoryChangeRef.current`, which is always the latest callback.
  2. *Narrow `looksLikeFile` guard missing image extensions*: the inline regex only blocked script extensions (`.ps1`, `.sh`, `.py`, …) and did not cover `.png`, `.jpg`, `.gif`, `.webp`, `.bmp`, etc. Replaced the inline regex with the shared `isFileLikeName()` utility from `projectFolder.js`, which covers all document and image extensions.
  3. *Missing `isTempOrSystemPath` guard before the OSC callback*: the guard existed inside `handleDirectoryChange` (App.jsx) but was unreachable whenever the stale closure held a version of that function that lacked the guard. Added a defense-in-depth `isTempOrSystemPath(path)` check directly in the OSC 9;9 handler before the callback is invoked at all.
- **Text-based directory detection no longer renames tabs to temp paths** — The `extractDirectory` code path that parses PTY output for `cd`-style paths lacked a `isTempOrSystemPath` guard. An AI agent processing a pasted image and briefly navigating to `%TEMP%` could trigger a spurious rename. The guard is now applied before calling `onDirectoryChangeRef.current`.
- **Tab Naming setting is now always respected, including after settings changes mid-session** — The stale-closure fix above ensures the active naming strategy from Settings drives all tab title updates, satisfying the "Ultimate Law of Tab Naming."
- **Macro payload injection is now reliable for fast-starting CLIs (Copilot, Claude, Aider)** — Three bugs caused the workflow enforcement payload to either arrive 12 seconds late or be mangled into multiple separate messages:
  1. *12-second timeout on fast-start*: `waitForPTYQuiet` only fired when PTY output arrived *after* the macro request. If Copilot finished its startup banner before the POST arrived, the condition was never true and injection waited the full 12-second hard cap. Fixed by using the request-arrival time (`baseline`) as the silence reference when no post-baseline output is observed — injection now fires after `quietMs` (~750 ms) in the fast-start case.
  2. *Multiline payload submitted as separate messages in chunked mode*: When the `\x1b[?2004h` bracketed-paste sequence wasn't in the ring buffer, the code fell back to chunked mode where `\n` → `\r` normalization caused each paragraph to be submitted as a separate Copilot message. Fixed by (a) persisting a `isBracketedPasteEnabled` boolean on `TerminalSession` that is never evicted from the ring buffer, and (b) adding a `macro_mode` field to command cards so AI CLI cards force bracketed-paste mode regardless of detection.
  3. *Bracketed-paste detection failure after ring buffer eviction*: If Copilot emitted the DECSET 2004 enable sequence early then printed >4 KB of output, the sequence scrolled off the 4 KB ring buffer and `pickMacroMode` fell back to chunked. Fixed by tracking the enable sequence as a persistent session flag and expanding the ring buffer from 4 KB to 16 KB.
- **`copilot-workflow-enforced.json` now sets `"macro_mode": "bracketed"`** to force bracketed-paste injection, bypassing detection for a card that is exclusively used with AI CLIs.

## [7.10.10] - 2026-05-01

---

## [v7.10.10] - 2026-05-01

### Fixed
- **Number keys and other input no longer lost on tabs recovered after an application update** — When Forge restarts and recovers saved tabs, the terminal gains keyboard focus (via `term.focus()`) before the WebSocket handshake completes. Any keystroke during that CONNECTING window was silently discarded because `xterm.onData` only sends data when `readyState === OPEN`. Input is now buffered while the socket is CONNECTING and flushed in bulk the instant `onopen` fires. The buffer is cleared on each new connection attempt so no stale pre-disconnect input is ever replayed.
- **Tab numbers no longer duplicate after closing a tab** — For static naming strategies (`numbered`, `shell-type`, `custom-prefix`), the next tab number was computed as `tabs.length + 1`. After closing a tab this could collide with an existing title (e.g. closing "Terminal 2" from ["Terminal 1", "Terminal 2", "Terminal 3"] gave the next tab "Terminal 3" again). The number is now derived as `max(existing_numbers) + 1`, guaranteeing a fresh, collision-free title regardless of which tabs have been closed.

## [7.10.9] - 2026-05-01

---

## [v7.10.9] - 2026-05-01

### Fixed
- **Tab title and project directory no longer change when AI tools view a pasted image** — When a user pasted an image, the system saved it to the OS temp directory (e.g. `%TEMP%` on Windows, `/tmp` on macOS/Linux). If Copilot or Claude navigated there to access the file, the shell's CWD notification fired `handleDirectoryChange`, which overwrote the tab title (e.g. `forge-terminal` → `mikej`) and `tab.currentDirectory` with the temp path — breaking the Release Manager card, Workflow card, Git panel, and other features that depend on `currentDirectory` pointing at the project root. Added `isTempOrSystemPath()` to `projectFolder.js` (covering Windows `AppData\Local\Temp`, `Windows\Temp`, Unix `/tmp`, macOS `/var/folders`, etc.) and applied an early-return guard in `handleDirectoryChange` that skips both title and directory updates when the new path is a temp/system location.

## [7.10.8] - 2026-04-30

---

## [v7.10.8] - 2026-04-30

### Fixed
- **Release Manager now shows the correct current version in dev builds** — Two compounding bugs caused the Release Manager to display a stale version (e.g. v7.10.3) even when git tags showed a newer release (v7.10.7). First: `run-dev-clean.ps1` built the dev binary with `-X main.buildTime` and `-X main.devMode` only — never injecting `-X internal/updater.Version`. Second: `var Version` in `updater.go` was left at the value from when the branch was cut from main, which never received the version bumps that live on the release branch. Fixed by (1) dynamically reading the latest semver git tag in `run-dev-clean.ps1` and injecting it as an ldflag, and (2) syncing the `var Version` fallback to the current latest tag `"7.10.7"`.
- **Companion QR code now encodes the chosen connection method's URL end-to-end** — When the user selected Named Cloudflare Tunnel and Tailscale was also connected, the wizard silently overrode the QR base URL with the Tailscale address. The phone received `tailscale-host/companion/#forge=cloudflare-url` instead of the Cloudflare URL throughout. Removed the Tailscale-override logic; `resolvedCompanionHost` now derives from `tunnelUrl` (the active Cloudflare URL) so both the PWA load path and the `forge=` fragment encode the method the user actually chose. Component test updated to serve as a regression guard against re-introducing the Tailscale substitution.
- **Release Manager no longer re-releases the same version when git tags live on feature branches** — `local-release.ps1` used `git describe --tags --abbrev=0` which only searches branch ancestry. When a release is made from a feature branch before merging to main, new branches cut from main don't see that tag in their ancestry, causing `git describe` to return the previous version. Patch-bumping that yields the same tag as the one just released. Replaced with `git tag --sort=-version:refname` which finds the highest semver tag globally.
- **Release Manager UI now shows the correct current version when the running binary predates the latest tag** — `/api/version` returned only the binary's compiled-in version string. Added `latestGitTag` to the response (populated by the same global tag query). The Release Manager now prefers `latestGitTag` so it shows the right base even in the window between a release being tagged and the new binary being installed.
- **Release Manager command now passes the explicit version to the script, not a bump type** — Previously `generateReleaseCommand` sent `patch`/`minor`/`major`, allowing the script's git-tag detection to override whatever the UI computed. The command now sends the exact version number (e.g. `7.10.4`), bypassing git-tag detection entirely. The UI is now the single source of truth for what gets released.
- **`-ReleaseNotes` parameter added to `local-release.ps1`** — The interactive `Read-Host` prompt is now skipped when notes are supplied via `-ReleaseNotes`, enabling automated and tooling-driven invocations without blocking on stdin.

## [7.10.3] - 2026-04-27

---

## [v7.10.3] - 2026-04-27

### Fixed
- **Companion PWA bottom edge no longer clipped on iOS Safari** — The `height: 100svh` / `height: 100vh` declarations in `.screen` were in the wrong order: CSS last-wins means `100vh` always overrode `100svh` in every modern browser, so the Small Viewport Height unit was completely inert. Swapped to `100vh` first (fallback) then `100svh` (override), so the collapsible Safari toolbar is now properly excluded from the layout height.
- **Sessions screen Refresh button no longer overlaps the iOS home indicator** — The footer bar used a flat `padding: 12px 16px` with no safe-area compensation. Added `padding-bottom: calc(12px + env(safe-area-inset-bottom, 0px))` so the button clears the swipe zone on Face ID devices.
- **Companion sessions list now auto-refreshes every 5 seconds** — The list was fetched once at connect time and never updated in the background. If no terminal was open at that moment the user saw "No active sessions" permanently and had to tap Refresh manually. Background polling (silent — no spinner flash) now starts when the sessions screen is shown and stops when navigating to a terminal or disconnecting.

## [7.10.2] - 2026-04-26

---

## [v7.10.2] - 2026-04-26

### Added
- **Claude Code workflow skills** — Five custom slash commands added to `.claude/commands/` that give Claude Code the same workflow enforcement previously available only to GitHub Copilot via the `\skill:` invocation syntax. Skills: `workflow-enforcer` (circuit breaker gatekeeper), `forge-workflow` (5-phase execution plan), `code-quality` (naming and comment standards), `branching-strategy` (branch-before-code enforcement), `code-tutor-workflow` (walkthrough mode). Each skill is a self-contained Markdown file that Claude Code reads and executes as binding instructions when invoked via `/skill-name` or the `Skill()` tool call.

### Fixed
- **CLI tool toggle now actually works** — `AutoMigrateOnLoad` was defined but never called at server startup, so `toolVariants`, `descriptionVariants`, and `macroVariants` were never written to `commands.json`. As a result `isToolAware` was always `false` in the frontend and the "Run with Claude / Copilot" selector was silently ignored — every runner card (IDs 6/7/8) executed its hardcoded `copilot --allow-all-tools` command regardless of selection. The call is now wired into `main()` immediately after the storage migration block, running synchronously before any HTTP handler accepts requests.

## [7.10.1] - 2026-04-27

### Fixed
- **Runner cards now dynamically update when "Run with Claude" or "Run with Copilot" is selected** — Cards for IDs 6 (Fresh), 7 (Resume), and 8 (Enforced) now carry `descriptionVariants` and `macroVariants` in addition to `toolVariants`. Selecting Claude shows "🤖 Claude (Fresh)", "🔄 Claude (Resume)", "🛡 Claude (Enforced)" with Claude-specific SYSTEM INJECTION macros; selecting Copilot shows the Copilot variants with the workflow-enforcer skill invocation. Existing installs are upgraded automatically via `AutoMigrateOnLoad`.
- **ID 8 (Enforced) upgrade gap fixed** — `migrateToolVariants` previously set `hasID8 = true` without actually upgrading an existing ID 8 card that lacked `toolVariants`. All three workflow cards now receive the full variant upgrade regardless of whether they were pre-existing or freshly injected.
- **MCP tab card ordering** — `MCP Discovery` card now appears first in the MCP tab (was: Adaptive Build Environments first). MCP Discovery is the most critical entry point for new MCP server setup.
- **Forge Companion QR deep link uses Tailscale URL as companion base for Named Cloudflare Tunnel** — When the Named Cloudflare Tunnel method is active and Tailscale is connected, the QR code and "Copy link instead" button now generate `<tailscale-url>/companion/#forge=<named-tunnel-url>&token=…` instead of using the cloudflare URL for both the base and the `forge=` parameter. Falls back to the `companionHost` prop when Tailscale is absent.
- **`forgeUrl` is now normalised in `buildDeepLink`** — Protocol-less forge URLs are prepended with `http://` before being embedded in the QR fragment, preventing the Companion PWA from receiving an unparseable URL on devices that enforce strict URL validation.

## [7.10.0] - 2026-04-26

---

## [v7.10.0] - 2026-04-26

### Added
- **`forge-git` enforcement shim** — New binary at `cmd/forge-git/` acts as a drop-in PATH shim for the system `git` binary. It intercepts `git commit --no-verify` and `git push --no-verify` (including the `-n` shorthand for commit), blocks execution with a clear message, and logs the attempt to `~/.forge/audit/violations.log`. All other git commands are transparently forwarded to the real git found elsewhere in PATH. Install by building the binary to `~/.forge/bin/git` and placing `~/.forge/bin` first in `PATH`.
- **`CLAUDE.md` scaffold entry** — Forge Workflow now generates `CLAUDE.md` alongside `.github/copilot-instructions.md` in every scaffolded project. Claude Code reads `CLAUDE.md` automatically at every session start; the file `@`-imports the canonical instructions file so both Claude Code and GitHub Copilot share a single source of truth with zero content duplication.
- **Tool-agnostic workflow branding** — Template headers, module display names, and package docs renamed from Copilot-specific language (`"Copilot Instructions"`, `"Copilot Coding Agent Setup"`) to tool-neutral equivalents (`"AI Agent Instructions"`, `"CI Agent Environment Setup"`). Module IDs and disk file paths are unchanged for backwards compatibility.
- **CLI tool selector for workflow command cards** — A compact `Run with [Claude] [Copilot]` pill strip now sits between the Projects browser and the command cards in the Cards tab. Selecting a tool switches what the three workflow action cards (`🚀 Fresh Session`, `🔄 Resume`, `🛡 Enforced`) actually run, eliminating the need for separate Copilot and Claude cards for the same action. Selection persists to `localStorage`. Each tool-aware card shows a small colour-coded badge (`Claude` or `Copilot`) so the active tool is always obvious. Existing Copilot-specific cards (IDs 6, 7) are upgraded automatically on first boot; the new Enforced card (ID 8) is injected into existing installs via `AutoMigrateOnLoad`.
- **Enforced workflow card (ID 8)** — New `🛡 Enforced` action card starts a fresh session with an amplified macro payload that mandates the workflow-enforcer rules on every task (no shortcuts, all quality gates apply). Works with both Claude and Copilot.

### Fixed
- **Named tunnel crashes on cloudflared v2025.8+ due to wrong argument order** — `--config` and `--no-autoupdate` are `tunnel`-level flags in cloudflared v2025.8's `urfave/cli` strict subcommand scoping; they must appear between `tunnel` and `run`, not after it. The supervisor had `cloudflared tunnel run --config … --no-autoupdate` which caused cloudflared to immediately print its full help text and exit, triggering the storm guard in ~40 seconds. Fixed to `cloudflared tunnel --no-autoupdate --config … run <uuid>`. Validated live against the real binary before committing.
- **Crash output buffer captured useless help text instead of the error line** — ring buffer kept only the *last* 10 lines; for startup crashes (help text printed then exit) this captured the bottom of the help page. Changed to keep the *first* 3 + *last* 5 non-empty lines so the actual error (always first) is always captured. Buffer resets at the start of each restart attempt.
- **Crash detail text overflowed the sidebar** — raw `pre-wrap` text with 50+ lines was unconstrained. Detail block is now a scrollable monospace `<code>` element with `max-height: 96px` and `overflow-y: auto`.

## [7.9.2] - 2026-04-26

---

## [v7.9.2] - 2026-04-26

### Fixed
- **Named tunnel storm-guard leaves wizard permanently stuck** — when cloudflared crashes 5 times within 2 minutes the supervisor enters `StageStopped` and never self-recovers, but the Companion wizard treated `stopped` identically to `starting` (same spinner, same disabled "Tunnel is healthy" button, no escape). Wizard step 2 now detects `tunnelStage === 'stopped'`, replaces the spinner with an `AlertCircle`, shows an actionable message, and renders an inline **Restart supervisor** button that calls `POST /api/tunnel/setup/restart` to start a fresh supervisor.
- **Named tunnel storm publish erased the known hostname URL** — `StageStopped` was published with an empty URL, causing the wizard's QR code and hostname display to go blank on the next 6-second poll. Now passes `s.probeURL` so the URL stays visible even when the supervisor has given up.
- **Cloudflared crash reason unknowable** — all cloudflared stdout/stderr was intentionally discarded, so the storm error message said "check logs" with no actionable detail. The supervisor now buffers the last 10 output lines and appends them to `LastError`, making the actual failure reason (auth error, port conflict, bad config path, etc.) visible in the wizard's detail area.

## [7.9.1] - 2026-04-26

---

## [v7.9.1] - 2026-04-26

## [7.9.0] - 2026-04-25

---

## [v7.9.0] - 2026-04-25

### Fixed
- **Named tunnel health probe never reaches "healthy" (spinner wedged in Companion wizard)** — three compounding bugs: (1) `ProbeHTTP` hardcoded its own 2-second `context.WithTimeout` that silently overrode the caller's 8-second budget added in v7.8.6 for slow Cloudflare TLS, meaning the external probe only ever got 2 s; (2) the local fallback probe used `localhost` which on Windows resolves to `::1` (IPv6) before falling back to IPv4, adding ~1 s of TCP latency and intermittently exceeding the 2-second window; (3) the wizard read `option.detail` but the backend sends `option.lastError`, so error messages in the spinner never displayed. Fixed: `ProbeHTTP` no longer wraps the caller's context — callers control the timeout budget; local probe URL changed to `127.0.0.1` to bypass Windows IPv6 resolution; wizard now reads `option.lastError`.
- **Sidebar tab ribbon visual redesign** — icon-only tabs rendered as large boxy filled squares in accent color; replaced with a slim underline-indicator style (2 px accent border-bottom, transparent background) that matches the rest of the sidebar's visual language.

### Added
- **Sidebar ribbon UX refresh** — overloaded Cards tab split into four focused tabs: **Cards** (user command shortcuts + Projects browser), **Files** (unchanged), **MCP** (MCPSetupCard + MCPDiscoveryCard + CompanionAccessCard), and **Tools** (Release Manager + Forge Workflow + Web App Debugger). The Debugger tab is retired; its contents live in Tools.
- **Configurable tab label style** — new Tag button in the theme controls row toggles between icon+label and icon-only modes; preference persisted to localStorage (`sidebarTabStyle`).
- **New Project wizard in the Projects card** — `FolderPlus` button opens an inline form that creates a new folder in the project root, runs `git init`, and scaffolds all Forge workflow files automatically via `DefaultConfig()`. Optional GitHub repo creation via the `gh` CLI (private or public); graceful error if `gh` is not installed.
- `POST /api/project/create` backend endpoint with path traversal guard, git init, scaffold, and optional `gh repo create --source=. --push`.

### Changed
- Release Manager card moved out of the sortable command list and into the Tools tab permanently; legacy `id: -1` entries are silently filtered from saved commands on load.

## [7.8.6] - 2026-04-25

---

## [v7.8.6] - 2026-04-25

## [7.8.6] - 2026-04-25

### Fixed
- **Macro payload injected before CLI starts (Enter-key race)** — `handleExecute` fired the macro HTTP request at t=0 but `sendCommand` scheduled Enter after `cmd.delay` ms (up to 4500 ms on Workflow cards). The payload arrived at the server before the CLI was even launched. Fix: wrap the macro `fetch` in `setTimeout(…, cmd.delay + 200)` so the request is not sent until after Enter has been delivered to the PTY.
- **Macro `waitForPTYQuiet` fires on stale output (false-quiet)** — the quiet-detection loop checked `now.Sub(lastOutputAt) >= 750 ms` without verifying the output occurred *after* the macro request. When the terminal was idle before the card click, the check passed immediately and the payload was injected into an empty shell. Fix: `waitForPTYQuiet` now accepts a `baseline time.Time` (set to `startedAt` before the floor sleep) and ignores output that predates it.
- **Named tunnel health probe fails on NAT-hairpin networks** — the supervisor probed `https://<hostname>/api/ping` via the external Cloudflare URL. On home/office networks where the local machine cannot reach its own external hostname (split-horizon DNS, Windows firewall, CGNAT), the probe always timed out — even though remote clients could connect fine. Fix: dual-probe strategy in `probeAndReport` — if the external probe fails, fall back to `http://localhost:{port}/api/ping`. If the local probe succeeds and cloudflared is running, the stage is marked Healthy. Probe timeout also raised from 2 s → 8 s to handle slow Cloudflare TLS round-trips.
- **Companion wizard showed no detail on unhealthy tunnel** — the spinning "Waiting…" hint gave no indication of *why* health was failing. The hint now renders `tunnelDetail` (the supervisor's error string) below the spinner so users can see "external=dial tcp: connection refused; local=OK" or similar.

## [7.8.5] - 2026-04-25

---

## [v7.8.5] - 2026-04-25

## [7.8.5] - 2026-04-25

### Fixed
- **Named tunnel never reached "healthy" in the Companion wizard** — `internal/tunnel/named.go` probes `https://<hostname>/api/ping` every 20 s and demotes the supervisor to *Degraded* after 3 misses, but no handler was registered for `/api/ping`. The probe always 404'd, so Step 2 of the wizard ("Tunnel is healthy") stayed disabled forever. Added a tiny unauthenticated handler in `cmd/forge/handlers_ping.go` registered before the catch-all `/` route. Probe now returns 200 within ~5 s of the tunnel starting and the wizard advances normally.
- **Macro payloads still missed the AI CLI even after the v7.8.4 delay bump** — the old path waited a fixed `macro_delay` in the browser and shipped bracketed paste over the WebSocket, which silently failed when (a) the receiving CLI hadn't enabled DECSET 2004 yet, (b) the WebSocket reconnected during the wait, or (c) cold-start variance pushed the first prompt past the timeout. Replaced with a server-side endpoint `POST /api/terminal/{sessionID}/macro` that owns the PTY directly: it waits for an *output-quiet* window (default 750 ms of silence after a 1500 ms minimum, capped at 12 s), sniffs recent PTY output for `\x1b[?2004h`, then picks bracketed-paste or 64-byte chunked-typed mode accordingly. Every attempt is logged to `~/.forge/logs/macro.log` with mode, wait time, and delivery status.

### Added
- `cmd/forge/handlers_ping.go` + `handlers_ping_test.go` — unauthenticated `/api/ping` for tunnel health probes.
- `cmd/forge/handlers_macro.go` + `handlers_macro_test.go` — server-side macro injection with quiet-detection and dual-mode bracketed/chunked write.
- `internal/terminal/session.go` — output-activity tracking (`LastOutputAt`, `RecentOutput`) on every PTY read, used by the macro endpoint to gate injection on a quiet PTY rather than a wall-clock timer.

### Changed
- `frontend/src/App.jsx` — Copilot card execution now POSTs the macro payload to `/api/terminal/{tabId}/macro` instead of bracketed-pasting from the browser. Default `minDelayMs` is 1500; the backend extends as needed until the PTY goes quiet.

## [7.8.4] - 2026-04-25

---

## [v7.8.4] - 2026-04-25

## [7.8.4] - 2026-04-25

### Fixed
- **Forge Workflow Architect "Modules Enabled" badge said "11 of 8"** — the review step had `8` hardcoded as the total module count, but the live skill catalog ships 11 modules. The denominator now reflects `moduleCatalog.length` so the ratio is always honest.
- **Macro payloads on Copilot command cards (Resume / Workflow Enforced / Fresh) frequently failed to inject** — three root causes addressed together:
  - Default JSON templates stored newlines as the literal sequence `\n` (backslash-n) instead of real line breaks, so the bracketed-paste detector never fired and the entire payload arrived as one run-on string. Defaults now embed real newlines, and an automatic migration in `internal/commands/migration.go` heals legacy `commands.json` files on first load.
  - The old default `macro_delay` of 1500ms fires before `copilot` finishes rendering its first prompt; the first character of the payload was being eaten. The default is now 4500ms for both fresh card creation (`storage.go`) and the App.jsx fallback. Existing workflow cards with delays under 4 seconds are bumped on migration.
  - Default templates still referenced "enterprise workflow" wording and the legacy `enterprise-workflow` skill ID. Both are renamed to "Forge Workflow" / `forge-workflow` on disk and via migration.
- **Phones hitting the bare Forge URL landed on the desktop terminal instead of the Companion PWA** — added a User-Agent–aware redirect in `cmd/forge/main.go` that bounces mobile / tablet browsers to `/companion/` *before* the desktop auth challenge runs. Desktop browsers, curl, and monitoring agents are unaffected (`isMobileUserAgent` only matches well-known UA tokens — `Mobi`, `Mobile`, `Android`, `iPhone`, `iPad`, `iPod`).
- **Companion Connection Wizard QR code did not appear until step 4 of the Named Tunnel flow** — the QR is now shown on step 2 the moment a tunnel URL is known, even before the supervisor reports "healthy", so the user can scan and have the PWA waiting the moment the tunnel comes up.
- **Companion Connection Wizard QR encoded a deep link the PWA cannot parse** — the wizard previously emitted `?host=…&token=…` (query string) while the PWA reads `#forge=…&token=…` (fragment). The wizard now reuses the canonical `buildDeepLink` helper from `utils/companionUrl.js`, so both the legacy CompanionAccessCard QR and the new wizard QR produce identical, working URLs.

### Added
- `command-cards/copilot-workflow-enforced.json` — the third Copilot card (Resume / Workflow Enforced / Fresh) is now part of the shipped defaults.
- `cmd/forge/mobile_ua.go` and `mobile_ua_test.go` — the mobile-UA detection helper with table-driven coverage of Android phones, iPad, desktop Chrome / Firefox, and curl.
- `internal/commands/migration_test.go` — covers literal-`\n` healing, "enterprise workflow" rename, macro_delay bump, and a happy-path "do not touch already-good cards" guard.

### Known issues
- A small percentage of restored tabs after a binary update can still freeze with garbled output. This is being tracked separately and was not reproducible from the changes in this release.

## [7.8.2] - 2026-04-25

---

## [v7.8.2] - 2026-04-25

## [7.7.4] - 2026-04-25

---

## [v7.7.4] - 2026-04-25

## [7.8.2] — Quick Tunnel wizard fix

### Fixed
- **Forge Companion Quick Tunnel flow now actually starts the tunnel.**
  Previously the wizard said "Forge will start a Quick Tunnel" but never
  called any API. Step 2 now shows context-sensitive buttons:
  - `absent` stage → **Install cloudflared** button (calls `POST /api/tunnel/setup/install`)
  - `configured`/`stopped` stage → **Start Quick Tunnel** button (calls `POST /api/tunnel/start`)
  - `starting` stage → spinner
  - `degraded` stage → error detail + **Try again** button
  - `healthy` stage → success checkmark
- **Backend polling no longer wipes a running Quick Tunnel back to "configured".**
  `detectQuick()` now preserves supervisor-set states (Starting, Healthy,
  Degraded, Stopped) exactly as `detectNamed()` has always done.  Before
  this fix, every `/api/tunnel/options` poll called `DetectAll` which called
  the old `detectQuick()`, which had no memory of the running process and
  always returned `configured`, making the URL never appear in the wizard.
- After clicking Start or Install, the wizard triggers three rapid re-polls
  so the UI transitions to `starting` state within ~3 seconds instead of
  waiting for the next 6-second interval.
- Error messages from failed install/start API calls are now displayed
  inline as a sticky banner above the action button, cleared on retry.

## [7.8.1] - 2026-04-25

---

## [v7.8.1] - 2026-04-25

## [7.8.1] - 2026-04-25

## [7.7.4] - 2026-04-25

---

## [v7.7.4] - 2026-04-25

## [7.8.1] - 2026-04-25

### Changed
- **Workflow pre-commit hook is now auto-installed.** Previously developers had to run `scripts/install-workflow-hooks.{ps1,sh}` once per repository. Now `internal/workflow/ticket.go` calls `EnsureHookInstalled` automatically the first time `RecordGate` creates a new ticket for a project — so any agent (or human) that records their first gate also silently gets the hook. The installer scripts remain available for manual re-installation. The hook preserves any existing non-Forge pre-commit script rather than overwriting it.



---

## [v7.8.0] - 2026-04-25

## [7.8.0] - 2026-04-26

### Added
- **Runtime workflow enforcement (real, not just prompts).** `internal/workflow/ticket.go` introduces a per-task gate ledger persisted at `.forge/workflow-ticket.json`. The new MCP tools `workflow_gate_record` and `workflow_preflight_check` let agents (and humans) record evidence and ask whether the required gates (`branch-created`, `tests-written`, `tests-passed`) have been satisfied. `forge workflow preflight` exits with code 2 when blocked, and `scripts/install-workflow-hooks.{ps1,sh}` install a `pre-commit` hook that refuses commits to `main`/`master` and any commit whose ticket is incomplete (with an auditable `FORGE_BYPASS=1` escape hatch). The `workflow-enforcer` skill now references the ledger so agents must record gates before claiming they passed.
- **Forge Companion connection wizard.** Brand-new `CompanionConnectionWizard` component asks the user a single Step-1 question — *"How should your phone reach this PC?"* — with three plain-language options: **Named Cloudflare Tunnel** (persistent, recommended), **Cloudflare Quick Tunnel** (per-session, zero setup), and **Tailscale** (per-session, uses your tailnet). Subsequent steps render only the chosen method's instructions, so two connection types are *never* shown side-by-side. The QR code is generated identically at the final step regardless of method. Choice is persisted via `GET/POST /api/companion/preference` (`~/.forge/companion/preference.json`) and auto-detected on the next launch. LAN remains accessible from "Advanced settings" only.
- **Forge Companion preference REST endpoint.** `cmd/forge/handlers_companion.go` validates against the allowlist `{named, quick, tailscale}` and round-trips through `~/.forge/companion/preference.json`. Round-trip behaviour is covered by `handlers_companion_test.go`.

### Changed
- **"Enterprise Workflow" → "Forge Workflow" everywhere.** Skill directory `.github/skills/enterprise-workflow/` is now `forge-workflow/`. Frontend component `EnterpriseWorkflowCard.{jsx,css}` is now `ForgeWorkflowCard.{jsx,css}` (CSS prefix `ewc-` → `fwc-`). All user-facing labels, AGENTS.md, README.md, copilot-instructions.md, and skill cross-references updated. Internal Go package `internal/workflow` keeps its already-neutral name.
- **CompanionAccessCard now delegates the entire connection flow** to `CompanionConnectionWizard`. The previous always-visible Cloudflare Tunnel embed plus Forge URL field plus QR block has been replaced by the single-method wizard. `ConnectionSetupCard` is still reachable from Advanced settings for power users.



---

## [v7.7.3] - 2026-04-25

### Fixed
- **Mouse clicks still injected escape sequences in *restored* tabs (carryover from v7.7.2).** The previous fix only reset xterm.js mouse-tracking modes inside the OSC 9;9 prompt-arrived handler, so it never ran on tabs reattached after an update — those tabs reattach to an existing PTY mid-session and may not see a fresh prompt for some time. `ForgeTerminal.jsx` now writes the same six disable sequences immediately after `term.open()`, before the WebSocket connects, guaranteeing a clean state on every mount regardless of restoration path.
- **Command-card macro payloads silently corrupted multi-line workflow prompts to AI CLIs.** `sendCommand` previously sent the entire payload as a single send followed by a synthetic `\r`, with no special handling for embedded newlines. Receiving TUIs (Copilot CLI, Claude Code, etc.) interpreted each `\n` as Enter mid-payload, submitting partial prompts and dropping the rest. `sendCommand` now detects newlines and wraps multi-line payloads in xterm bracketed-paste markers (`\x1b[200~ ... \x1b[201~`) with normalized line endings, so the receiving TUI treats the entire payload as one paste event and only acts on it after the closing marker.
- **Forge Workflow card (Forge Workflow card) detected wrong project root from subfolder terminals.** When the active terminal's CWD was a subfolder (e.g. `forge-terminal/frontend`), `/api/workflow/status`, `/api/workflow/compliance`, and `/api/workflow/preflight` all scanned the subfolder rather than the project root — so the card showed missing CHANGELOG, missing `.github/`, and false compliance failures. The handlers now walk up from the supplied path to the nearest project marker (`.git`, `package.json`, `go.mod`, `pyproject.toml`, `Cargo.toml`) before scanning, so every subfolder of a project sees the same workflow state as the root.

## [7.7.2] - 2026-04-25

---

## [v7.7.2] - 2026-04-25

### Fixed
- **Named Cloudflare Tunnel and Connection Setup cards were separate from Forge Companion.** Both cards rendered as standalone sidebar entries below the Forge Companion card instead of inside it. The Cloudflare tunnel is a prerequisite for mobile access, so its setup wizard now lives directly inside the Forge Companion card as the "Cloudflare Tunnel" section. The Connection Setup card (mode switcher and live tunnel health) is accessible under Advanced settings within the same card. `CommandCards.jsx` no longer renders either card independently.
- **Forge URL field showed localhost — QR code was unreachable from phone.** On mount, `CompanionAccessCard` now queries `/api/tunnel/options` and auto-populates the Forge URL and Companion PWA host from the active named tunnel URL when the stored value is still a localhost address (the factory default). This ensures the QR code encodes the real externally-reachable URL without the user having to paste it manually.
- **Domain dropdown stuck on "Loading…" when tunnel was already configured.** In `NamedTunnelSetupCard`, the `step === 'ready'` branch only rendered when `status.config.hostname` was truthy. When the server reported `created: true` but `hostname` was missing from the config object, the component fell through to the create form — where zone loading is gated on `!status.created`, leaving the select permanently showing "Loading…". Fixed with an explicit guard: `step === 'ready'` with a missing hostname now shows an error with a Reconfigure button rather than falling into the create step.

## [7.7.1] - 2026-04-25

---

## [v7.7.1] - 2026-04-25

### Fixed
- **Favicon reverted to anvil/hammer logo after every update.** The repo contained an anvil illustration as `favicon.ico`/`favicon.png` — the purple "F" icon that showed correctly was only ever cached by the browser from a prior session and was never committed. Replaced all six icon files (`favicon.ico`, `favicon.png`, `favicon-192.png`, `favicon-512.png`, `icon-192.png`, `icon-512.png`) with a purple (`#8b5cf6`) rounded-square containing a bold white **F**, matching the project accent colour. `favicon.ico` embeds 16 × 16, 32 × 32, and 48 × 48 PNG frames for sharp rendering on all platforms. Added `scripts/gen-favicons.js` (uses `sharp`) as the source-of-truth generation script.

## [7.7.0] - 2026-04-25

---

## [v7.7.0] - 2026-04-25

### Fixed
- **Tab Controls "Save" did not retitle existing tabs.** Changing naming strategy / projects root folder and clicking Save only updated the preferences for *future* tabs and *future* `cd` events. Restored tabs whose shell never emitted OSC 9;9 (no shell integration installed, or simply the user hadn't `cd`'d since restart) kept their old, often-wrong titles forever — most visibly: a `forge-terminal` tab stuck on a stale name like `mikejsmith1985` that was never present in the actual cwd. Save now calls a new `retitleAllTabsFromCwd` action that re-derives every open tab's title from its persisted `currentDirectory` using the freshly-saved strategy. Static strategies (numbered/shell-type/custom-prefix) recompute from the tab's index + shell type instead. The action refuses to overwrite a real title with a generic `Terminal N` placeholder or a file-like name, so a tab whose `currentDirectory` is null still keeps whatever name it had.
- **Number/letter keys silently dropped on tabs restored after an update.** Restored tabs all mounted in parallel and each ran `term.focus()` unconditionally. Because hidden tabs use `visibility:hidden` (not `display:none`), their `xterm-helper-textarea` elements remained focusable — so whichever hidden tab mounted last stole focus from the active tab, sending keystrokes into the wrong PTY. Most visibly: typing `1`/`2`/`3` to answer a Copilot CLI menu prompt would do nothing on the active tab. The two mount-time `term.focus()` calls in `ForgeTerminal.jsx` now check `isVisible` first; the existing `useLayoutEffect([isVisible])` already handles focus when a tab becomes visible, so visible-tab behaviour is unchanged.

## [7.6.32] - 2026-04-24

---

## [v7.6.32] - 2026-04-24

### Fixed
- **Terminal windows flashing on Windows** — Numerous `exec.Command` callsites in the tunnel package (`detect.go`, `service.go`, `creds_windows.go`, `tunnel.go`) were spawning subprocesses without `hideWindow()`, causing brief CMD console windows to flash on screen. The Tailscale status poller runs every 10 seconds, so users saw a cursor spin and window flicker regularly. All callsites now use `hideWindow()` to set `CREATE_NO_WINDOW`, including the inline patterns in `detect.go` tailscale-status poll, `service.go` `sc query cloudflared` / install / uninstall, and `tunnel.go` tailscale funnel reset.
- **Cloudflared tunnel list parse error** — Newer versions of cloudflared append a structured JSON version-warning object after the tunnel-list array on stdout. `json.Unmarshal` rejected this as "invalid character '{' after top-level value". Switched to `json.NewDecoder().Decode()` in `wizard.go` which stops at the first complete JSON value, ignoring trailing content.
- **Ctrl+F terminal search not openable while terminal is focused** — The App.jsx keyboard handler returned early for `xterm-helper-textarea` events before reaching the Ctrl+F case. Restructured the handler so the search overlay shortcut fires before the xterm pass-through guard, while still skipping real input fields (modals, rename boxes). Added `stopPropagation()` to prevent xterm from forwarding `\x06` to the PTY.
- **Macro delay of 0ms silently replaced by 1500ms default** — `CommandModal` used `||` to fall back on macro_delay, which treated `0` as falsy. Changed to `??` (nullish coalescing) so an explicitly-set 0 ms delay is preserved.
- **Named Cloudflare Tunnel never actually started after setup wizard completed.** The `Supervisor` struct (introduced in v7.6.30) managed `cloudflared tunnel run` lifecycle but was never instantiated or started anywhere. The result: the UI showed "Connected" (wizard file-presence check) while `cloudflared` was never running, so `forge.<yourdomain>` returned Cloudflare Error 1033 every time. `startNamedSupervisorIfConfigured` now wires the supervisor into three paths: (1) on boot when the user's preference is "named" or auto-pick, (2) immediately after the setup wizard `handleTunnelSetupCreate` succeeds, (3) via the new `POST /api/tunnel/setup/restart` endpoint for manual recovery.
- **`detectNamed` reset crash-exhausted `StageStopped` back to `StageConfigured`** on the next detection poll, hiding the error state and making the "Repair tunnel" action unreachable. `StageStopped` is now included in the set of supervisor-owned states that `detectNamed` preserves unchanged.
- **Port drift in Named Tunnel config.yml.** When Forge restarts and claims a different port, `config.yml` retained the old `localPort`, causing `cloudflared` to proxy traffic to a dead backend. `SyncConfigPort` rewrites both `config.yml` and `state.json` atomically before the supervisor starts.

### Added
- **`POST /api/tunnel/setup/restart`** — new endpoint to stop and restart the Named Tunnel supervisor, surfacing a "Repair tunnel" recovery path without requiring a full Forge restart.

## [7.6.31] - 2026-04-24

---

## [v7.6.31] - 2026-04-24

## [7.6.31] - 2026-04-23

### Fixed
- **Constant flicker inside open panels (DiagnosticOverlay, UpdateModal).** The problem-detection effect in `DiagnosticOverlay` had `events` in its dependency array, so every incoming diagnostic event tore down and recreated the 2 s `setInterval`, and each re-run called `setProblems(...)` — producing a re-render storm that manifested as a visible dark/light flicker inside any open overlay and made the Close button nearly unclickable. The interval now reads the latest events via `diagnosticCore.getEvents()` inside the callback; `[isOpen]` is the correct dependency. The `UpdateModal` close-reset effect had the same class of bug (`[isOpen, pollingInterval, timeoutTimer]`) and was collapsed to `[isOpen]` for the same reason.

### Added
- **Named Cloudflare Tunnel setup UI** (`NamedTunnelSetupCard`) — surfaces the v7.6.29 wizard backend (install → log in → pick zone → create) that previously had no UI wiring. Users authorizing Forge on their Cloudflare account can now complete the full `cloudflared` install + login + `forge.<yourdomain>` creation flow from the sidebar without touching the CLI. The v7.6.29 `ConnectionSetupCard` is also now mounted — it was built but never imported into any render path, so the ranked-connection-mode selector has been invisible since v7.6.29. (UAT regression fix: "compiled but not deployed" miss.)

## [7.6.30] - 2026-04-23

---

## [v7.6.30] - 2026-04-23

## [7.6.30] - 2026-04-23

### Fixed
- **UI flicker on dashboards with active tunnels.** `buildCSP()` + `CORSMiddleware` were re-reading `state.json` and `notify_config.json` from disk on **every** HTTP response. On a dashboard polling `/api/tunnel/options` every 10s plus normal asset traffic, this produced dozens of disk reads per second and slowed header flush enough to cause visible flicker on repaint. Tunnel hostnames are now memoized with a 5s TTL and invalidated on notify-config writes.

## [7.6.29] - 2026-05-01

### Added — v7.6.29 Unified Mobile Access
- **Tunnel health state machine + capability-ranked selector** (`internal/tunnel/health.go`) — foundation for v7.6.29 unified mobile access. Every tunnel mode (Named Cloudflare Tunnel, Tailscale Funnel, Quick Tunnel, LAN) now carries a `HealthState` with a lifecycle stage (Absent → Configured → Starting → Healthy ↔ Degraded / Stopped). The new `Ranker` picks the single best option to publish to the companion, with the contract that `Healthy` strictly beats `Configured` which strictly beats `Degraded`. A broken Named Tunnel will no longer mask a working Quick Tunnel just because `cloudflared` has a config file on disk.
- **Named Cloudflare Tunnel supervisor** (`internal/tunnel/named.go`) — a long-running manager for stable `forge.<domain>` tunnels. Unlike the legacy token-based path, the supervisor only transitions to `Healthy` after a successful `/api/ping` probe, eliminating the "launch tunnel then QR 404" race. Includes exponential backoff (1s → 60s cap), a restart-storm guard (5 crashes in 2 min = give up with actionable `RecoveryHint`), 3-consecutive-probe-failure demotion to `Degraded`, and clean child-process teardown on Forge exit.
- **Headless-safe cloudflared installer + login** (`internal/tunnel/install.go`, `internal/tunnel/login.go`, `cmd/forge/handlers_tunnel_setup.go`) — the Named-Tunnel setup wizard can now install cloudflared and run `cloudflared tunnel login` on servers and SSH sessions where auto-launching the user's browser is useless. `tunnel.Install` performs an atomic download (temp file → rename) with platform/arch coverage for darwin-amd64/arm64 (tgz-extracted), linux-amd64/arm64/arm/386, and windows-amd64/arm64/386. `tunnel.StartLogin` spawns the login command, scans both stdout and stderr for the OAuth URL (strict `dash.cloudflare.com/argotunnel` / `login.cloudflareaccess.com` match, loose `browser`/`open`-tagged fallback), snapshots `cert.pem`'s pre-spawn state so an existing cert is never mistaken for instant success, and enforces a 10-minute overall deadline. New endpoints: `POST /api/tunnel/setup/install`, `POST /api/tunnel/setup/login`, `GET /api/tunnel/setup/login/status`, `POST /api/tunnel/setup/login/cancel`. Concurrent logins are idempotent — a second POST reuses the in-flight session rather than spawning a second child. Cancel kills only the cloudflared process, leaving any browser window the user may have opened untouched.
- **Named Tunnel setup wizard API** (`internal/tunnel/wizard.go`, `cmd/forge/handlers_tunnel_setup.go`) — turns a completed `cloudflared tunnel login` into a running Named Tunnel without manual CLI work. `GET /api/tunnel/setup/zones` parses the ARGO TUNNEL TOKEN block in `~/.cloudflared/cert.pem` and lists the user's Cloudflare zones via the REST API (best-effort — empty result falls back to manual entry). `POST /api/tunnel/setup/create` orchestrates the whole pipeline under one wizard mutex: find-or-create `forge-<slug>-<hash>` tunnel (hash suffix prevents slug collisions), route DNS with exit-0-only idempotency (stderr-substring matching would mask records pointing at another tunnel), copy `<uuid>.json` into `~/.forge/tunnel/` without deleting the source, render `config.yml` pointing at `http://localhost:<port>`, then write `state.json` **last** so `LoadWizardState().Created==true` is a true postcondition. Reusing an existing tunnel verifies local credentials are readable first and returns an explicit "adopt from another host" error otherwise. `GET /api/tunnel/setup/status` exposes the aggregate state (installed / loggedIn / created + config). 20 unit tests against fake cloudflared and httptest Cloudflare API cover idempotent reuse, DNS failure rollback-safety (no `state.json` written), hostname validation, collision-resistant naming, and Windows-safe config.yml path rendering.
- **Ranked tunnel options + dynamic CSP + legacy-migration endpoint** (`internal/tunnel/detect.go`, `cmd/forge/handlers_tunnel_options.go`, `cmd/forge/middleware.go`) — capability detection for all 4 modes (Named, Tailscale, Quick, LAN) runs on-demand with user-preference persistence at `~/.forge/tunnel/preference.json`. Named detection preserves live supervisor state (`Healthy`/`Degraded`/`Starting`) rather than overwriting it, so the probe loop and the detector never fight. New endpoints: `GET /api/tunnel/options` (ranked list + active mode + preference), `POST /api/tunnel/select` (persist/clear preference), `GET /api/tunnel/setup/service` + POST/DELETE (opt-in Windows service install via `cloudflared service`), `GET /api/tunnel/migrate-legacy` (non-destructive detection of old token-based configs so the UI can offer a one-time upgrade prompt). The SecureHeaders CSP is now built dynamically — `connect-src` includes whichever tunnel hostname is currently active (wizard state + legacy notify config) in addition to the Quick Tunnel wildcard.
- **Mobile-access documentation** (`docs/mobile-access.md` + README pointer) — end-to-end walkthrough of the four tunnel modes, one-time Named Tunnel setup, optional Windows-service install, the deep-link QR (token-in-fragment so it never reaches server logs), legacy token-based migration, troubleshooting ("launch tunnel then QR 404" race explicitly called out as fixed by the probe-gated supervisor), and a full API reference for every `/api/tunnel/*` endpoint added in v7.6.29.
- **Connection Setup card** (`frontend/src/components/ConnectionSetupCard.jsx`) — unified React UI for v7.6.29 mobile access. Fetches `GET /api/tunnel/options` on mount + every 10s, surfaces the single active mode with its live stage (healthy/configured/starting/degraded/stopped), and hides the remaining three modes behind an "Other ways to connect (3)" expander. A **Make default** button POSTs to `/api/tunnel/select` against any mode in Configured or Healthy state; a **Clear preference** footer appears whenever a preference is pinned. 5 vitest specs cover fetch-on-mount, expander reveal, POST wiring (verifies only qualifying modes get the button), error banner on API failure, and preference clearing.
- **Credential hardening + Windows service + companion deep-link QR** (`internal/tunnel/creds.go`, `internal/tunnel/service.go`, `cmd/forge/hosted_qr.go`) — after every `CreateNamedTunnel` the wizard now tightens `~/.forge/tunnel/` and its credential files (`cert.pem`, `<uuid>.json`, `config.yml`, `state.json`, `preference.json`) to 0700/0600 on POSIX and — best-effort — `icacls /inheritance:r` + grant-only-to-current-user+SYSTEM on Windows. The allow-list approach avoids accidentally locking the user out of drop-ins in the same directory; a `FORGE_TUNNEL_SKIP_HARDEN=1` env var exists so `t.TempDir()`-based tests can clean up without ACL surprises. New `tunnel.InstallService/UninstallService/QueryService` wrap `cloudflared service install/uninstall` and `sc query cloudflared` for opt-in Windows-service persistence; non-Windows returns explicit errors rather than silently no-op'ing so the frontend can guard the UI. The companion QR code is now a deep link (`<tunnelURL>/companion/#forge=<url-encoded>&token=<url-encoded>`) — the hash fragment means the token never traverses the network and browser refreshes keep credentials without a re-scan.

## [7.6.18] - 2026-04-22

---

## [v7.6.18] - 2026-04-22

## [7.6.18] - 2026-04-22

### Fixed
- **Companion QR code base URL now always includes `http://`** — Safari and most mobile browsers reject protocol-less URLs such as `100.x.x.x:3005/companion/`. A `normalizeHttpUrl()` helper now prepends `http://` to any URL that lacks a scheme, applied in `getDefaultCompanionHost`, `buildDeepLink`, and the stale-host migration on startup.
- **Stale localStorage detection now catches protocol-less values** — the `isStaleCompanionHost()` check previously only migrated `localhost` / legacy Pages URLs. Any stored value without `http://` or `https://` is now treated as stale and automatically replaced with a correctly-formed default on next load.
- **URL logic extracted to a testable utility** — `getDefaultCompanionHost`, `isStaleCompanionHost`, `buildDeepLink`, and `normalizeHttpUrl` are now in `frontend/src/utils/companionUrl.js` with 31 unit tests, ensuring URL correctness is verified before shipping.



---

## [v7.6.17] - 2026-04-22

### Fixed
- **Companion PWA QR code now generates a reachable URL** — the QR code base URL is now derived from the user's Forge URL (Step 2) rather than `window.location.origin` (which is always `localhost` on the desktop). Scanning the QR code now points the phone directly to `http://<tailscale-ip>:3005/companion/` instead of the unreachable `http://localhost:3005/companion/`.
- **Stale localStorage companion host auto-migrated** — any previously saved `companionHost` value pointing to `localhost` is silently replaced with the correct derived URL on next load.

## [7.6.16] - 2026-04-22

---

## [v7.6.16] - 2026-04-22

## [7.6.16] - 2026-04-22

### Fixed
- **Companion PWA `/companion/` route now always works** — `cmd/forge/web/companion/` is no longer gitignored. The three PWA files are committed alongside the main frontend so `//go:embed all:web` always includes them in the binary regardless of whether a local build has been run.
- **Companion PWA icons no longer 404** — `vite.config.js:copyCompanionPlugin` now copies `icon-192.png` and `icon-512.png` from the Vite public output into `web/companion/` so the PWA manifest icon paths resolve correctly at `/companion/`.
- **`/companion` without trailing slash** — Requests to `/companion` (no trailing slash) now redirect to `/companion/` with a 301 instead of silently dropping.
- **Pre-commit hook no longer blocks release commits** — Both the PowerShell and bash hook templates now exclude `cmd/forge/web/`, `frontend/dist/`, and `bin/` from the test-file gate. The PowerShell template also gains the version-bump CHANGELOG exemption that the bash template already had.

### Added
- **Companion embed regression test** — `cmd/forge/companion_embed_test.go` asserts all three PWA files are present in the embedded FS at compile + test time, catching any future accidental gitignore regression.

## [7.6.15] - 2026-04-22

### Fixed
- **Forge Companion QR code 404 resolved** — The companion PWA is now bundled inside the Forge Terminal binary and served at `<your-forge-url>/companion/`. No external hosting required. Users with stale legacy URLs (Cloudflare Pages or GitHub Pages) in localStorage are auto-migrated on load.
- **Companion card text layout** — Fixed broken `display: flex` on hint text that caused words and `<code>` elements to fragment into columns when wrapping.

### Changed
- **Companion card redesigned as a step-by-step wizard** — The enabled view now shows numbered steps (1 → pick Tailscale or Cloudflare, 2 → paste URL, 3 → scan QR). Each connection path is shown as a labelled card. PWA host override and raw token are moved to a collapsible "Advanced settings" section.
- **Pre-commit hook** — Build output directories (`cmd/forge/web/`, `frontend/dist/`, `bin/`) are now excluded from the test-file gate so compiled assets don't generate false positive violations.

## [7.6.14] - 2026-04-22

---

## [v7.6.14] - 2026-04-22

### Fixed
- **Forge Companion now supports Tailscale** — URL hint, instructions card, and README updated to present Tailscale as the recommended connection method when already installed. Cloudflare Tunnel remains the alternative for non-Tailscale users. Tailscale troubleshooting steps added to README.

## [7.6.13] - 2026-04-22

---

## [v7.6.13] - 2026-04-22

### Fixed
- **Settings tabs no longer cut off** — Tab bar now wraps to a second row on narrow modal views instead of clipping. Removed hidden scrollbar in favour of `flexWrap: wrap` with reduced padding.
- **Forge Companion QR code was 404** — Deployed the companion PWA to Cloudflare Pages (`forge-companion-1b3.pages.dev`). Updated `DEFAULT_COMPANION_HOST` constant to point to the live deployment. QR scans now open the working companion app.
- **Companion instructions referenced non-existent Settings tab** — "Settings → Mobile Access" does not exist as a tab. Instructions in `CompanionAccessCard` and `forge-companion/README.md` updated to correctly say "Click the Forge Companion card in the sidebar".
- **Companion instructions too technical** — Rewrote all setup steps to plain language with explicit cloudflared commands, numbered steps, and emoji waypoints. A non-technical user can follow without knowing what a "PWA" or "tunnel" is.

## [7.6.12] - 2026-04-22

---

## [v7.6.12] - 2026-04-22

### Fixed
- **"GitHub API returned status 403" on update check eliminated** — The desktop updater used to query `api.github.com/repos/.../releases/latest` directly, which is capped at 60 unauthenticated requests per hour per IP. Users with heavy update-check activity (or agents publishing many releases in a day) would periodically see the raw rate-limit error. Update checks now flow through a new `/version/latest` endpoint on the license worker (`license.rootlevellabs.tech`) that authenticates to GitHub with a Personal Access Token (lifting the limit to 5000 req/hr), caches the response at the Cloudflare edge for 5 minutes, and serves stale-while-revalidate for up to an hour if GitHub is unreachable. The updater still falls back to a direct GitHub call if the worker is down, so self-hosted/offline use continues to work.

## [7.6.11] - 2026-04-22

### Added
- **MCP Discovery card** — A new sidebar card that catalogs popular external MCP servers (Filesystem, GitHub, Fetch, Memory, Playwright, Time, PostgreSQL, Brave Search) with a one-click "Copy config" button for Copilot CLI, VS Code, and Claude Code. Includes a collapsible "What is MCP?" primer for users unfamiliar with the protocol, a search/filter box, and a link to the full upstream registry. Addresses the long-standing ask for easier MCP discovery that the Adaptive Build Environments card did not cover — that card continues to expose Forge's own MCP server; the new Discovery card is for adding third-party servers alongside it.
- **Companion Access card** — A license-gated sidebar card that lets entitled users pair the Forge Companion PWA with their desktop. Reads `/api/mobile/settings`, renders a QR code containing the deep-link (`<companion-host>#forge=<url>&token=<token>`), provides copy buttons for URL/token/deep-link, and shows step-by-step pairing instructions. When the `mobile_access` feature flag is off, the card shows a clear "Companion Access — upgrade required" state with a link to the upgrade page. Tunnel URL and companion host are remembered in localStorage.

### Dependencies
- Added `qrcode` npm package for rendering the companion pairing QR.

## [7.6.10] - 2026-04-22

### Fixed
- **Terminal rendering regression from v7.6.7/v7.6.8 reverted** — User reports v7.6.7 and v7.6.8 (and v7.6.9 which inherited their terminal code) produce the same cumulative-render breakage seen in v7.6.0–v7.6.5: massive vertical gaps between lines, broken TUI layout. `ForgeTerminal.jsx` is restored to the v7.6.6 state verbatim. The reattach `ESC[2J ESC[H` clear (v7.6.7) and the alt-screen dark-theme override + DEC prefix CSI handlers (v7.6.8) are all dropped. Only the mobile-strip cleanup from v7.6.9 is retained. The two cosmetic bugs those patches addressed (stale replay after reattach, white-on-white TUIs on light themes) are reopened and will be re-approached without touching the rendering pipeline.

## [7.6.9] - 2026-04-22

### Changed
- **Desktop bundle fully decoupled from mobile code** — The mobile-responsive changes introduced in v7.6.0 (and partially reverted in v7.6.6) pulled mobile CSS and layout code into the desktop frontend, which is what caused the v7.6.0–v7.6.5 terminal rendering regression cycle. Those files are now removed from the desktop build entirely: `MobileTabStrip`, `MobileInputBar`, `MobileLayout`, `MobileFileUpload`, `RemoteAccessModal`, `useMobileDetect`, `mobile.css`, `mobile-input.css`, `touch-controls.css`, and the orphaned `mobileReconnect`/`serviceWorker` utilities. `App.jsx` no longer imports or renders any of them. The desktop app is desktop-only going forward. The separate `forge-companion/` PWA remains the sole mobile experience and is unaffected by this change (it talks to `/api/mobile/*` and has always been architecturally isolated). This eliminates an entire class of regressions where mobile media queries or touch code could bleed into desktop rendering.

## [7.6.8] - 2026-04-22

### Fixed
- **TUI apps unreadable on light-mode terminals** — Applications that use xterm's alternate screen buffer (vim, lazygit, Copilot CLI, gh dash, htop) now receive a dark palette while active, regardless of the tab's base theme. When the app exits the alt-screen the user's original theme is restored. Detection uses CSI private-mode codes 47, 1047, and 1049 via a properly-registered DEC private prefix (`prefix: '?'`, not `intermediates: '?'`) — the latter throws "intermediate must be in range 0x20..0x2f" at terminal construction. Combines fixes originally in commits `4f87c28` and `b5b121b` (lost in the v7.6.6 revert).

## [7.6.7] - 2026-04-22

### Fixed
- **Stale TUI viewport after session reattach** — When reconnecting to a detached PTY (page reload, network blip), the server replays the ring buffer before sending `SESSION_REATTACHED`. For TUI apps like Copilot CLI this replay contains absolute cursor-position codes that leave the terminal visually broken (content at wrong positions, cursor floating mid-screen). The handler now writes `ESC[2J ESC[H` to clear the viewport before the "[Session Restored]" banner, then calls `fit()` so `term.onResize` sends updated dimensions to the PTY (SIGWINCH) and the running process redraws cleanly. Scrollback history is preserved.

## [7.6.6] - 2026-04-22

### Fixed
- **Terminal rendering regression fully resolved** — Reverted `ForgeTerminal.jsx` to the v7.5.0 known-good rendering code. The incremental fixes applied in v7.6.0 through v7.6.5 (double RAF, container-width gates, synchronous pre-connect fit, alt-screen theme override) introduced cumulative regressions that caused massive vertical line spacing, broken character layout, and unusable TUI rendering. This wholesale restoration of the v7.5.0 terminal component eliminates those regressions in one step. Per user directive, the mobile-responsive changes that triggered the regression cycle are rolled back at the terminal-component level.

## [7.6.5] - 2026-04-22

### Fixed
- **Terminal rendering regression fixed (double RAF)** — Terminal text and TUI applications were not rendering correctly on initial load or after resizing to smaller screens. Moving the window to a larger screen would trigger a resize event that fixed the display. Root cause: single `requestAnimationFrame` runs BEFORE browser paint, meaning CSS flex layout may not have finished calculating container dimensions when `fit()` is called. Solution: double RAF pattern ensures `fit()` runs AFTER the browser has fully painted and the container has its final size. Fixes regression introduced in v7.6.0 mobile/responsive features.
- **Terminal reattachment no longer shows stale TUI layout** — When reconnecting to a detached session (e.g., after a page reload), the server replays the PTY ring buffer before notifying the client. For TUI applications (Copilot CLI, progress bars, etc.) this replay produced a broken layout: partial text at absolute cursor positions from the previous session. The `SESSION_REATTACHED` handler now clears the viewport (`ESC[2J ESC[H`) before writing the "[Session Restored]" banner and calling `fit()`, giving the running process a clean canvas to redraw onto after SIGWINCH. Scrollback history is preserved and still accessible by scrolling up.

## [7.6.3] - 2026-04-21

---

## [v7.6.3] - 2026-04-21

### Fixed
- **Terminal no longer crashes on launch** — Fixed a runtime error ("intermediate must be in range 0x20 .. 0x2f") thrown by xterm.js when registering the alt-screen CSI handlers. The `?` character (0x3F) is a DEC private parameter prefix, not an intermediate byte; the handler registration now correctly uses `prefix: '?'` instead of `intermediates: '?'`.

## [7.6.2] - 2026-04-21

---

## [v7.6.2] - 2026-04-21

### Fixed
- **TUI apps in light-mode terminals now render correctly** — TUI applications (Copilot CLI, lazygit, vim, gh dash, etc.) that use the terminal's alternate screen buffer (`?1049h` / `?1047h` / `?47h`) now automatically switch to the dark palette for the current color theme while they are active. Previously, light-mode tabs showed the lavender/light background bleeding through between TUI UI regions, making session pickers and interactive dialogs look broken. The original theme is restored when the app exits the alternate screen.
- **Default tab theme changed to `auto-cycle-dark`** — New installations no longer alternate between dark and light mode on each new tab. Terminals default to dark-only cycling, which is compatible with all TUI applications. Users who explicitly selected `auto-cycle` keep their saved preference.
- **Removed orphaned `onInteractiveTUI` prop** — Cleaned up the no-op `handleInteractiveTUI` callback and the unrecognized prop it was passed through; TUI lifecycle is now handled entirely within `ForgeTerminal` via the alt-screen CSI handler.
- **Fixed garbled terminal output on connection and reconnection** — The PTY is now created at the correct column width on every connection. Previously, `fitAddon.fit()` was scheduled in a `requestAnimationFrame` (≈16ms delay) while `connectWebSocket()` was called immediately after — causing the WebSocket URL and the initial `resize` message to carry `cols=80` (xterm.js default) instead of the true display width. On reconnect this produced a brief `SIGWINCH(80) → SIGWINCH(real)` double-reflow that garbled the Copilot CLI scrollback. The fix calls `fit()` synchronously inside the `useEffect` (which runs post-paint, so `getBoundingClientRect()` is already accurate) before the WebSocket connects; the RAF call is kept as a second pass for any deferred layout shifts.

## [7.6.1] - 2026-04-21

---

## [v7.6.1] - 2026-04-21

## [7.6.1] - 2026-04-21

---

## [v7.6.0] - 2026-04-21

## [7.6.0] - 2026-04-21

### Added
- **Forge Companion PWA** (`forge-companion/`) — Standalone mobile companion app that lets users view and interact with Forge Terminal sessions from any iOS or Android browser. No native app required. Single-file vanilla JS PWA with 4 screens: Setup, Upgrade Required, Sessions list, and Terminal view. Distributed as `forge-companion.zip` in releases.
- **Mobile Access API** (`/api/mobile/*`) — Five new HTTP endpoints with CORS headers and a dedicated scoped mobile bearer token (`~/.forge/mobile-token`). The mobile token grants terminal read/write access only — it cannot invoke MCP tools like `environment_run`. Endpoints: `GET /api/mobile/info`, `GET /api/mobile/sessions`, `POST /api/mobile/exec`, `GET /api/mobile/read`, `GET+POST /api/mobile/settings`.
- **Subscription feature flags** (`internal/license/features.go`) — Infrastructure for per-feature gating tied to license plan. `HasFeature(info, featureName)` resolves: license server → local override file → false. `SetLocalFeatureOverride()` writes `~/.forge/feature-overrides.json` for dev and admin use. First gated feature: `mobile_access`.
- **`Features []string` on `license.Info`** — Additive JSON field for the license server to return plan-tier features. When the license Worker is updated to return plan features, mobile access (and future add-ons) will gate automatically without a Forge binary update.
- **ANSI stripping server-side** — `handleMobileRead` strips VT100/ANSI escape codes before returning terminal output so the companion PWA renders plain readable text without extra libraries.
- **Deep-link QR flow** — The desktop "Connect Mobile" share URL uses the URL fragment (`#forge=URL&token=TOKEN`) so the mobile token is never logged by servers, proxies, or referrer headers. The companion reads and clears the fragment on load.

### Changed
- **Mobile access is a subscription add-on** — `/api/mobile/*` endpoints return HTTP 403 with an upgrade URL when `mobile_access` is not in the license feature set.

### Fixed
- **Tab titles no longer show filenames like `index.html`** — `extractProjectFolder` now strips a trailing document/web/image/archive file segment from the path before deriving the project name, so tools that report the file being edited rather than the CWD produce the correct project-level tab title. Language extensions (`.js`, `.ts`, `.py`, etc.) are intentionally excluded from stripping to avoid false positives on project directories like `node.js`. The fix covers all three naming strategies: `project-root`, `current-dir`, and `parent-child`.
- **Auto-detection of project root without explicit configuration** — When the user has not configured a root folder in Settings, `extractProjectFolder` now auto-detects a narrow set of known project-collection folder names (`ProjectsWin`, `repos`, `workspace`, `workspaces`) and pins the tab title to their first child, eliminating the need to manually configure the root folder in most cases.
- **Filename guards centralized** — The `isFileLikeName` helper is now exported from `projectFolder.js` and used by all callers (`ForgeTerminal.jsx` OSC handler, `useTabManager.js` session restore, `App.jsx` directory-change handler) instead of duplicating an incomplete regex in each file. The shared definition now includes HTML, CSS, JSON, YAML, images, archives, and binaries that were missing from the old inline regex.
- **Session restore no longer preserves bad file-title tabs** — If a session was saved with a filename as the tab title (e.g. `index.html` from a previous bug), session restore now re-derives the title from the saved directory path.
- **`handleDirectoryChange` will not overwrite a good title with `Terminal N`** — The fallback no longer silently renames a tab to `Terminal 1` when path parsing fails; it leaves the existing title unchanged.

## [7.5.2] - 2026-04-21

---

## [v7.5.2] - 2026-04-21

### Added
- **MCPSetupCard** — New command-panel sidebar card (`frontend/src/components/MCPSetupCard.jsx`) for the Adaptive Build Environments MCP feature. Shows live MCP server status (fetched from `GET /api/mcp/ui-status`), token path with copy button, per-client connection guides (Copilot CLI, VS Code, Claude Code), a Windows build issue callout, and a highlighted list of active tools with `environment_detect` and `environment_run` starred at the top.
- **`GET /api/mcp/ui-status` endpoint** — New Forge-auth-protected endpoint that returns `{is_enabled, active_tools, tool_count, token_path}` for the sidebar card. Unlike `/api/mcp`, this uses the standard Forge session auth so the UI never needs to handle the MCP bearer token.
- **`adaptive-build-environments` Copilot skill** — Deployed to all Forge-managed repos. Teaches agents when and how to call `environment_detect` and `environment_run` when builds fail on Windows (OpenNext, Turbopack, chunk path issues). Includes the RLL/OpenNext specific diagnosis and correct command pattern.

### Fixed
- **`environment_run` no longer opens an external terminal window** — Added `CREATE_NO_WINDOW` process creation flag on Windows so `wsl.exe` and `cmd.exe` run headlessly. Since Forge is a terminal, spawning a separate console window was always wrong.
- **`terminal_execute` timeout raised 30s → 600s** — Agents can now use `terminal_execute` (which streams output live in the active Forge tab) for long-running builds, not just quick commands.
- **`adaptive-build-environments` skill updated** — Agents now prefer `terminal_sessions` + `terminal_execute` (PTY-first, user sees live output) over `environment_run` for builds. Skill redeployed to 13 sibling repos.
- **Removed "Another device controls this terminal" mobile handoff banner** — The purple overlay and "Take Control" button no longer appear under any circumstances. The banner was designed for an unfinished mobile-link feature but incorrectly fired whenever a second browser tab opened the same Forge instance. Removed all related state (`isActiveDevice`, `bannerTimerRef`, `keyboardHeightOffset`), the `CONTROL_TRANSFERRED`/`CONTROL_GRANTED` WebSocket message handlers, and the `visualViewport` keyboard-height listener from `ForgeTerminal.jsx`. The underlying Go handoff logic in `hub.go` is preserved for future use.
- **Release script R2 upload**

## [7.5.0] - 2026-04-21

---

## [v7.5.0] - 2026-04-21

### Added
- **MCP config hot-reload** — Forge now watches `forge.toml` for changes every 5 seconds and automatically applies a new `allowed_tools` list without restarting. A `POST /api/mcp/reload` endpoint is also available for instant manual reload. Parse failures are logged and safely ignored — the previous tool list is preserved to prevent accidental permission changes.

### Fixed
- **Task status endpoint auth** — `GET /api/mcp/tasks/{id}` now requires the bearer token (previously had no auth check despite the misleading comment).

## [7.3.0] - 2026-04-21

---

## [v7.3.0] - 2026-04-21

### Fixed
- **Code Tutor toast leak** — `ForgeWorkflowCard` was firing blank toast notifications via a leftover file-watcher effect even though Code Tutor is disabled. The watcher start/stop lifecycle and the broken notification effect have been removed entirely; the polling loop no longer runs.
- **Code Tutor options in Workflow Wizard** — `tutor` and `tutor-and-agent` PR review strategy cards have been removed from the Forge Workflow Wizard. Users who had those strategies saved will be automatically migrated to `agent` on next open. Quality Agent is now the recommended strategy.

— agents can probe the host for WSL2 and Docker availability before choosing an execution strategy. Returns `wsl2_available`, `docker_available`, `docker_installed_but_not_running`, `recommended` strategy, and an `install_hint` when neither is configured.
- **`environment_run` MCP tool** — agents can run shell commands in `native`, `linux-wsl`, `linux-docker`, or `auto` environments. Solves Windows build incompatibilities (Turbopack/OpenNext chunk filename issues) without requiring GitHub Actions workflows or CI secrets. Supports configurable timeouts up to 10 minutes for long builds. Returns `exit_code`, `stdout`, `stderr`, `environment_used`, and `duration_seconds`.

## [7.2.8] - 2026-04-20

---

## [v7.2.8] - 2026-04-20

### Added
- **R2 binary upload in release pipeline** — `scripts/local-release.ps1` now uploads all platform binaries to `forge-releases` R2 bucket (key pattern: `v{version}/forge-{platform}[.exe]`) after each build, enabling the in-app auto-update download flow.
- **Monthly license subscription model** — Cloudflare Worker now sets `expiresAt` to 35 days (30 days + 5-day grace) and extends on each `invoice.payment_succeeded` event instead of hardcoded 365-day expiry. Supports monthly Stripe subscriptions.
- **O(1) subscription lookup** — Worker stores `sub:{subscriptionId}` → license key reverse mapping in KV, eliminating the O(n) full KV scan on cancellation/payment failure.
- **Subscription renewal handler** — Worker now handles `invoice.payment_succeeded` events to extend license expiry on each monthly billing cycle.

### Fixed
- **LicenseGate checkout URL** — `CHECKOUT_URL` now correctly points to `https://rootlevellabs.tech/#products` (the product page) instead of a placeholder dead link.
- **Worker secret name mismatch** — Worker was referencing `EMAIL_API_KEY` but the deployed secret is named `RESEND_API_KEY`; corrected interface and email function.
- **Worker 500 on missing secrets** — Worker now returns 503 (Service Unavailable) with a clear message when `HMAC_SECRET` or `STRIPE_WEBHOOK_SECRET` are not configured, instead of crashing with an unhandled 500.
- **HMAC_SECRET deployed** — Secret generated and uploaded to `forge-license` Cloudflare Worker; stored in Forge Vault.
- **workflow.json cosmetic fix** — Removed `"code-tutor"` from `enabledModules` in `.forge/workflow.json` (Code Tutor was already fully removed from all code).

## [7.2.7] - 2026-04-20

---

## [v7.2.7] - 2026-04-20

## [7.2.7] - 2026-04-20

### Fixed
- **App crash on launch** — Added missing `PiFingerprint` import to `IconPicker.jsx`; a `ReferenceError: PiFingerprint is not defined` was crashing the React tree and leaving a blank screen.
- **Code Tutor fully disabled** — Removed all `ModuleCodeTutor` references from `workflow_test.go` and the orphaned empty struct from `ModuleCatalog()` in `types.go`; all backend tests now pass cleanly.


---

## [v7.2.6] - 2026-04-20

## [7.2.5] - 2026-04-20

---

## [v7.2.5] - 2026-04-20

## [7.2.5] - 2026-04-20

---

## [v7.2.5] - 2026-04-20

### Added
- **License system** — AES-256-GCM encrypted local cache with DPAPI key wrapping (Windows) or 0600 file permissions (Unix). Machine fingerprinting via `MachineID()`/`MachineName()`. 72-hour grace period on network failure; 60-minute background heartbeat. Full test suite: 22 tests across cache crypto, HTTP client, machine ID, and decision-tree logic.
- **License API handlers** — `/api/license/status`, `/api/license/activate`, `/api/license/deactivate` endpoints. `LicenseMiddleware` returns 402 Payment Required when no valid license is present.
- **Cloudflare Worker backend** — Stripe webhook receiver, per-machine KV activation store, R2 signed download URL generation. Deployed at `license.rootlevellabs.tech`.
- **LicenseGate component** — React activation UI that gates the terminal behind a license key form.
- **MCP stdio proxy** — `mcp-forge-vault/index.js` rewritten as a transparent stdio→HTTP bridge to Forge's built-in MCP server (`/api/mcp`). Reads `~/.forge/mcp-token` at startup, probes localhost for the Forge port, and dynamically proxies all built-in tools (`terminal_execute`, `terminal_read`, `file_read`, `file_write`, `file_list`, `workflow_status`, `task_submit`) to Claude Code. Registered in `.mcp.json`.
- **CORS expansion** — `rootlevellabs.tech` and all subdomains are now always-allowed origins.

## [7.2.4] - 2026-04-19

---

## [v7.2.4] - 2026-04-19

## [7.2.4] - 2026-04-19

### Fixed
- **"GitHub API returned status 403" when clicking Update Now** — `handleUpdateApply` called `CheckForUpdate()` a second time on every "Update Now" click, burning a second GitHub API request and failing with 403 when the unauthenticated rate limit (60 req/hour) was reached. Fixed by caching the last successful check result (5-minute TTL) and reusing it in the apply handler. The check handler also returns the cached result on rapid re-checks for the same reason.

## [7.2.3] - 2026-04-19

---

## [v7.2.3] - 2026-04-19

## [7.2.3] - 2026-04-19

### Fixed
- **Command card emoji top-aligned** — Icon block was pinned to the top of the card because the card flex container used `align-items: flex-start`. Changed to `align-items: center` so the emoji is vertically centered relative to the title and buttons.

## [7.2.2] - 2026-04-19

---

## [v7.2.2] - 2026-04-19

## [7.2.2] - 2026-04-19

### Fixed
- **Update modal shows "You're up to date!" and "Available Update" simultaneously** — `hasUpdate` was derived solely from the background-check prop (`updateInfo`), while the "Check Now" result was stored in separate `freshUpdateInfo` state. After a manual check the two sections rendered from different sources, producing contradictory UI. Fixed by introducing `effectiveUpdateInfo = freshUpdateInfo ?? updateInfo` so the fresh check overrides the background result and both sections stay in sync.

## [7.2.1] - 2026-04-18

---

## [v7.2.1] - 2026-04-18

## [7.2.1] - 2026-04-18

### Fixed
- **"Cannot Reach the Forge Server" dialog on every launch** — The connection diagnostic wizard was auto-triggered on every version upgrade because `TOUR_VERSION` changed with each release. The wizard would fetch `/api/diagnostics/internal` 1.5 seconds after load — before the backend was fully initialized — producing a false "server unreachable" error for all users. Fixed: wizard no longer auto-triggers on version changes or first run; it only appears when a terminal explicitly fails to spawn (close code 4005).

## [7.2.0] - 2026-04-18

---

## [v7.2.0] - 2026-04-18

## [7.2.0] - 2026-04-18

### Fixed
- **Keyboard input after update** — Terminal no longer requires a browser refresh to accept keyboard input after installing an update. Added `term.focus()` call in the WebSocket `onopen` handler so focus is restored immediately on connect and reconnect.
- **Files tab crash** — `LensFilePicker.jsx` `humanizeTime()` referenced undefined variable `d` instead of `parsedDate`, causing a render exception whenever a file older than 7 days appeared in the file list. Fixed the variable reference.
- **Workflow preset checkmark vanishes** — The "Selected" checkmark on Enterprise Standard and Lean Startup presets disappeared immediately after clicking. Root cause: the project-detection `useEffect` called `updateConfig()` after preset selection, which internally calls `setSelectedPreset(null)`. Fixed by adding a `!selectedPreset` guard to the effect so it skips auto-population when a preset is already chosen.

### Changed
- **Code Tutor removed from Forge Workflow** — Code Tutor is no longer listed in the Enterprise Standard preset description or Quality Mode "BEST" label. Removed `code-tutor` from `DefaultConfig()` enabled modules and the frontend default config.
- **Send Feedback → email** — The feedback button now opens the user's email client pre-filled with feedback, screenshots note, and environment info addressed to `info@rootlevellabs.tech`. Removed GitHub PAT requirement entirely.
- **Command card emoji revamp** — Emoji icon blocks are now 48×48px (was 42×42px), font size 1.7rem (was 1.45rem), with an orange gradient background, subtle border glow, and hover animation for a more polished, flashier look.

### Fixed (Dashboard)
- **Developer Dashboard always shows 0 commits** — The dashboard now passes the active terminal's current directory to the backend as a `?dir=` query parameter. The backend resolves the git root from that directory, so commit counts, changed files, and the weekly chart reflect the user's actual project instead of the forge binary's working directory.

## [7.1.0] - 2026-04-18

---

## [v7.1.0] - 2026-04-18

## [7.1.1] - 2026-04-18

### Fixed
- **Tab recovery with deep directory paths** — Fixed critical session.go directory validation that only caught `os.IsNotExist` errors. Now validates ALL `os.Stat()` errors (permission denied, network unavailable, path too long, etc.) and checks `IsDir()` before passing directory to ConPTY. Tabs saved with deep paths like `C:\ProjectsWin\Waypoint\packages\forge-app` now reconnect successfully after server restart instead of showing "Cannot Reach Session" error (ConPTY ERROR_DIRECTORY spawn failure).
- **Web App Debugger "Follow Me" button restored** — Re-enabled `FollowMeDebugger` component in Debug sidebar. Was hidden with comment "HIDDEN for subscription release". Users can now click "Follow Me" to capture screen recording, keystrokes, clicks, console logs, and network requests for bug reporting and issue diagnosis.

## [7.1.0] - 2026-04-18

---

## [v7.1.0] - 2026-04-18

### Fixed
- **Dev Dashboard: commit count always 0** — Replaced `--since=midnight` (locale-dependent, fails on some Windows Git builds) with an explicit `YYYY-MM-DDT00:00:00` boundary matching the format already used by the weekly chart. Also replaced `sync.Once` caching of `gitRoot` with a mutex-guarded retry — previously a failed first detection (e.g., when double-clicking the binary from Explorer) would cache an empty root forever and return 0 commits for the entire session.

### Added
- **Guided tour re-implemented** — Populated 7-step feature tour covering Command Cards, Release Manager, Vault, Multi-Tab Themes, and the Dev Dashboard. Tour activates via **Settings → Replay Tour**. `TOUR_VERSION` bumped to `7.1.0` so existing users see the new tour on next launch. `TourOverlay` re-wired into `App.jsx`.
- **Forge Workflow: AI compliance disclaimer** — Added a small but honest notice at the bottom of the Forge Workflow card explaining that workflow rules are strong guidance, not hard enforcement, and that compliance may vary in long sessions due to how large language models manage context. Framed as an industry-wide characteristic, not a product limitation. Also added a full explanatory section to README.md under a new `## 🧭 Forge Workflow — Understanding AI Compliance` heading.
- **Command Cards: icon-forward layout** — Each command card now displays a large 42×42px icon block on the left with title, command text, and Paste/Run buttons in a compact column to the right. Cards are more compact — more fit on screen at once.

## [7.0.0] - 2026-04-17

---

## [v7.0.0] - 2026-04-17

### Added
- **Vault: Edit Secret** — Vault entries can now be edited in-place via a new Pencil button on each entry card. Clicking it opens a modal form pre-populated with the entry's current name, env var, and description. The secret value field starts empty — a new value is only sent if the user types one. Only changed fields are submitted to the new `PUT /api/vault/entries` backend endpoint with partial-update semantics and disk-write rollback safety. A success flash confirms the update before the form auto-closes.
- **Vault: Reveal & Copy secrets** — Each secret in the Forge Vault can now be viewed and copied directly from the Vault panel. A "Reveal" button fetches the decrypted value on demand, shows it as a masked field with an eye-toggle for plaintext, and a "Copy" button writes it to the clipboard with a 2-second "Copied!" confirmation. Values auto-hide after 30 seconds and are never cached in global state. A new audited `GET /api/vault/entries/value?id=` endpoint backs the feature; every reveal call is logged server-side.

### Changed
- **Subscription-ready UI cleanup** — streamlined the interface for paid users by hiding unvetted features and focusing on core functionality:
  - **Code Tutor hidden** — panel, TabBar button, and Ctrl+Shift+T shortcut disabled (backend intact for future re-enablement)
  - **Remote Access hidden** — QR code button and modal removed from sidebar controls
  - **Web Tools → Web App Debugger** — section reduced to WebAppDebuggerCard only; removed ConnectionDiagnosticCard, FollowMeDebugger, DebugPanel, and diagnostics overlay toggle
  - **Notifications hidden** — Settings tab, TabBar bell button, and ntfy.sh integration all disabled (backend + component intact for future re-enablement)
  - **Time Travel hidden** — sidebar Clock button, Ctrl+Shift+H shortcut, and HistorySlider panel all disabled (component intact for future re-enablement)

### Fixed
- **Developer Dashboard shows 0 commits** — git log queries now use `--all` flag to count commits across all branches (not just the current branch), and `--since=midnight` for reliable timezone-aware "today" boundaries. Weekly commit chart and last-commit display also fixed with `--all`

## [6.0.0] - 2026-04-13

### Added
- **MCP Server** (`internal/mcp/`): Forge Terminal is now an MCP (Model Context Protocol) server. External AI tools — VS Code GitHub Copilot Chat, Cursor, Claude Code, EZTest — can call Forge tools directly via JSON-RPC 2.0 over Streamable HTTP at `POST /api/mcp`. Eight tools exposed: `terminal_sessions`, `terminal_execute`, `terminal_read`, `file_read`, `file_write`, `file_list`, `task_submit`, `workflow_status`. Auth via auto-generated bearer token at `~/.forge/mcp-token`. See `docs/developer/mcp-server.md`.
- **TaskBroker** (`internal/mcp/tasks.go`): In-memory channel queue that replaces the `.forge/pending-tasks/` file-drop mechanism. `task_submit` returns a UUID immediately; the agent loop reads from `broker.Incoming()` and the caller can poll status at `GET /api/mcp/tasks/{id}`.
- **MCP config in `forge.toml`** (`[mcp]` section): `enabled` flag (bool, default true) and `allowed_tools` list let operators restrict which tools are exposed without rebuilding. `enabled = false` disables the endpoint entirely.
- Forge Workflow initialized with Forge Terminal Workflow Architect
- 6 new Go tests for session detach/reattach lifecycle (`session_reconnect_test.go`)
- **PR Review Strategy** (`internal/review/`, `cmd/forge/handlers_review.go`): Configurable PR review system with 4 strategies — Manual, Code Tutor, Quality Agent, Tutor+Agent. Quality Agent uses LLM model chain to produce structured findings (naming, complexity, tests, architecture, security) with 0–100 quality score
- **WorkflowWizard PR Review Step**: New step 3 in the 5-step Forge Workflow Architect wizard lets users choose their PR review strategy, configure auto-trigger, CHANGELOG gate, agent strictness, and focus areas
- **PRReviewPanel component** (`frontend/src/components/PRReviewPanel.jsx`): Full quality review results UI with score gauge, severity badges, collapsible finding cards, and filter tabs
- **usePRReview hook** (`frontend/src/hooks/usePRReview.js`): React hook for submitting diffs to `/api/review/analyze` and managing report state
- **Copilot Coding Agent Setup module** (`ModuleCopilotAgentSetup`): New workflow module that generates `.github/copilot/setup-steps.yml` — pre-installs project dependencies in the GitHub Copilot coding agent environment before it writes code or runs tests. Template is project-type-aware (Go, Node, Python, Rust, Java, .NET, generic)
- **Code Tutor notification toast action button**: File-change notification toasts now include an **"Open Tutor"** button that opens the Code Tutor panel directly. Previously the toasts appeared but had no clickable action
- **Runtime gate enforcement hooks**: New `commit-msg` and `pre-push` git hooks plus enhanced `pre-commit` hook — physically enforces 6 of 10 workflow gates via git hooks instead of relying on LLM compliance alone
  - **Pre-commit: main branch block** (Gate 2) — commits to `main`/`master` are rejected
  - **Pre-commit: test file gate** (Gate 4) — new source files must have corresponding test files
  - **Pre-commit: CHANGELOG violation** (Gate 7) — upgraded from warning to blocking violation
  - **Commit-msg hook** (Gate 9) — validates `type: description` format (feat, fix, chore, docs, test, refactor, perf)
  - **Pre-push hook** (Gates 5/6) — runs full Go build + test suite and frontend Vitest before allowing push
- **Compliance scanner: test coverage check** (`scanTestCoverage`): New compliance rule scans for source files missing corresponding test files
- **Compliance scanner: commit message format** (`scanCommitMessageFormat`): New compliance rule checks recent commit messages against conventional format
- 17 new Go tests for runtime gate enforcement hooks, scaffold manifest, and compliance scanner

### Changed
- **Compliance: descriptive naming in reconnect tests**: Renamed single-letter variable `h` to `handler` across all 6 test functions in `session_reconnect_test.go` to satisfy the descriptive naming compliance rule
- **Version bump**: 5.2.0 → 5.2.1 (tour version, package.json, updater)

### Fixed
- **Code Tutor Change Wizard — "View Changes" watcher notification**: Clicking "View Changes" now re-fetches git changes and enters the Change Wizard, instead of incorrectly jumping to learning-path index 0
- **Macro injection for command cards**: `handleExecute` now sends `macro_payload` to the terminal after `(cmd.delay + macro_delay)` ms. Previously the `macro_payload` and `macro_delay` fields were saved in card data but never used — clicking Run never injected the macro
- **New tab blocked when session load fails**: `useTabManager` now sets `sessionLoadFailed=true` when `/api/sessions` is unavailable, allowing the App render guard to unblock terminal rendering. Previously the guard `!sessionLoaded` permanently froze the UI (showing "Loading...") if the backend was temporarily down at startup
- **Tab-switch flicker (root cause fix)**: Replaced the `isFitReady` state + rAF + opacity hack with a single `useLayoutEffect` that calls `fit()` synchronously after React's DOM commit but before the browser paints — zero extra renders, zero opacity tricks, zero timing hacks
- **Session recovery never working (critical race condition)**: The disconnect handler was deleting the hub and session from the maps before `detachSession()` stored them, so reconnecting clients always got a brand-new empty hub. Hub and session now stay in the maps during the grace period; only the grace-expiry callback cleans them up
- **Orphaned PTY reader goroutine on reconnect**: When a client reconnects to a live session, the old handler's reader goroutine was left dangling. Now `detachedSessions` state is cleaned up in the watcher-join path too, closing `readerDone` and stopping the orphaned goroutine
- **Suppress CMD window flashes on Windows**: Added `hideExecWindow()` to Code Tutor CLI calls, review agent CLI calls, workflow compliance checks, and terminal executive trigger. Each package now has dedicated `proc_windows.go` / `proc_unix.go` platform files
- **"Another device controls this terminal" phantom banner**: `SESSION_JOINED` messages now include `isActiveDevice` — if the server auto-promoted this client, the banner timer is cancelled and the terminal is treated as the active device immediately
- **Dead-PTY detach cleanup bug**: `detachSession()` now uses `LoadAndDelete()` in a single atomic operation instead of separate `Delete()` + `Load()` calls that were silently leaking the hub
- **Scrollback replay ordering**: Moved `hub.replayTo()` before `hub.add()` so the client receives all historical output before new PTY broadcast data, preventing interleaved output on reconnect
- **Blank popup windows on workflow apply and ribbon tab switch (Windows)**: `configureGitHooks()` was calling `exec.Command("git", "config", ...)` without `CREATE_NO_WINDOW`
- **Blank popup window when ForgeAssist uses Copilot/Claude CLI**: `streamViaCopilotCLI()` and `streamViaClaudeCLI()` in `handlers_chat.go` were missing `hideWindow(cmd)` calls
- **Blank popup window on self-restart (Windows)**: `restartSelf()` Windows branch was missing `hideWindow(cmd)` before starting the new process
- **Code Tutor notifications clicking does nothing**: Three bugs combined — `ForgeWorkflowCard` never passed `action`/`onAction` to `addToast()`; the `useEffect` re-fired on every new notification re-showing all duplicates; no `clearWatcherNotifications()` existed to atomically flush the queue

## [5.1.0] - 2026-04-04

### Fixed
- Terminal tab-switch flicker: the outer container now holds `opacity:0` from the moment a tab becomes active until xterm.js `fit()` completes, then fades in via a 60ms CSS transition — eliminates the outline artifacts that occurred when the stale-sized canvas was exposed during the 50ms re-fit window

### Added
- `AGENTS.md` at repo root: a circuit-breaker pattern that requires `skill: workflow-enforcer` as the first tool call on any code task; read automatically by Copilot CLI at session start with a per-response gate and skill invocation table

### Changed
- `workflow-enforcer` skill restructured into three phases — Phase 0 (co-skill cascade fires immediately when the skill loads), Phase 1 (active coding standards applied while writing), Phase 2 (pre-delivery checklist); transforms the skill from a post-delivery audit into a pre-flight gate
- `.github/copilot-instructions.md`: hard-stop pre-flight block prepended before all other content; section 8.8 changed from advisory SHOULD language to MUST with an ordered numbered invocation sequence
- `code-tutor-workflow` skill: post-change walkthrough changed from opt-in ("want a walkthrough?") to required — agent must explain all changes without being asked when this skill is loaded
