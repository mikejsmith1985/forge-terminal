# Where this appears: a pull request's "Hard rules" check, and its run page under Actions.
# What it does: fails a pull request that breaks one of the rules in the "Hard rules" section of CLAUDE.md.
"""Only what the pull request adds is checked, so older files never block new work."""
import fnmatch
import os
import re
import subprocess
import sys

HEADER_LINES_SEARCHED = 15
MOST_WARNINGS_SHOWN = 10
EXEMPT_LIST = ".github/hard-rules/exempt-paths.txt"

NAMES = re.compile(r"claude|anthropic", re.I)
ATTRIBUTION = re.compile(
    r"co-authored-by:.*(claude|anthropic)"
    r"|(generated|created|written|built|made|authored)\s+(with|by|using)\s+\W*(claude|anthropic)"
    r"|noreply@anthropic\.com|^\W*claude-session:",
    re.I,
)
# These files state the rules or set up the tool, so they have to use the names.
MAY_USE_NAMES = ("CLAUDE.md", "*/CLAUDE.md", ".claude/*", ".github/hard-rules/*")

# Real tenant addresses are company data. Made-up ones, and personal developer instances, are fine.
TENANT_ADDRESS = re.compile(
    r"([a-z0-9][a-z0-9-]*)\.(?:atlassian\.net|service-now\.com|sharepoint\.com|onmicrosoft\.com)\b", re.I
)
MADE_UP_TENANT = re.compile(
    r"(example|contoso|fabrikam|acme|your|test|demo|sample).*|.*example"
    r"|my-?(company|org|site|instance|tenant).*|dev\d*|x|company|tenant|instance|site|domain|subdomain"
    r"|org|host|www|api|id|community|developer|docs|ecosystem|mikejsmith1985",
    re.I,
)

# File types that can hold a comment. JSON, images and similar cannot, so APP_MAP.md covers them.
NEEDS_HEADER = set(
    ".bat .c .cc .cpp .cs .css .go .h .hpp .htm .html .ino .java .js .jsx .kt .lua .luau .md .mjs .cjs .ps1 .psm1"
    " .py .razor .rb .rs .scss .sh .sql .svelte .swift .toml .ts .tsx .vue .yaml .yml".split()
)
NO_HEADER_NEEDED = [
    "CLAUDE.md", "*/CLAUDE.md", "AGENTS.md", "*/AGENTS.md", "pnpm-lock.yaml", "*/pnpm-lock.yaml",
    "*.min.js", "*.min.css", "*.lock",
]
# Tool settings, generated planning files and other people's code are not the app's own folders.
NOT_APP_FOLDERS = [
    ".claude/*", ".specify/*", ".forge/*", "specs/*", "node_modules/*", "*/node_modules/*", "vendor/*",
    "*/vendor/*", "third_party/*", "*/third_party/*", "dist/*", "*/dist/*", "bin/*", "*/bin/*", "obj/*", "*/obj/*",
]


def git(*arguments):
    command = ["git", "-c", "core.quotepath=off", *arguments]
    return subprocess.run(command, check=True, capture_output=True).stdout.decode("utf-8", "replace")


def matches_any(path, patterns):
    return any(fnmatch.fnmatchcase(path, pattern) for pattern in patterns)


def read_exempt_paths():
    """Extra path patterns a repository excuses from the header and APP_MAP rules, one per line."""
    if not os.path.exists(EXEMPT_LIST):
        return []
    with open(EXEMPT_LIST, encoding="utf-8") as file:
        return [line.strip() for line in file if line.strip() and not line.startswith("#")]


def read_private_names(problems):
    """The names live only in the HARD_RULES_PRIVATE_NAMES secret, one name or pattern per line."""
    names = []
    for number, line in enumerate(os.environ.get("PRIVATE_NAMES", "").splitlines(), 1):
        if not line.strip():
            continue
        try:
            names.append(re.compile(line.strip(), re.I))
        except re.error:
            problems.append(("", f"Line {number} of the private names list is not a valid pattern."))
    return names


def list_added_lines(base, head):
    """Yields (path, line number, text) for every line the pull request adds."""
    path, number, in_hunk = None, 0, False
    for line in git("diff", "--no-color", "--no-ext-diff", "-U0", "-M", base, head).split("\n"):
        if line.startswith("diff --git "):
            path, in_hunk = None, False
        elif not in_hunk and line.startswith("+++ b/"):
            path = line[len("+++ b/"):].rstrip("\t")
        elif line.startswith("@@ "):
            number, in_hunk = int(re.search(r"\+(\d+)", line).group(1)), True
        elif in_hunk and path and line.startswith("+"):
            yield path, number, line[1:]
            number += 1


def names_company(text, private_names):
    has_real_tenant = any(not MADE_UP_TENANT.fullmatch(found.group(1)) for found in TENANT_ADDRESS.finditer(text))
    return has_real_tenant or any(name.search(text) for name in private_names)


def check_lines(base, head, private_names, problems, warnings):
    for path, number, text in list_added_lines(base, head):
        place = f"file={path},line={number}"
        # The log of a public repository is public, so the match itself is never printed.
        if names_company(text, private_names):
            problems.append((place, "Company data: a company name or a real tenant address."))
        if matches_any(path, MAY_USE_NAMES):
            continue
        if ATTRIBUTION.search(text):
            problems.append((place, "Attribution to Claude or Anthropic."))
        elif NAMES.search(text):
            warnings.append((place, "Mentions Claude or Anthropic. Fine only if the product itself needs it."))


def check_messages(base, head, private_names, problems):
    """Commit messages and the pull request's own text follow the same rules as the files."""
    texts = {"Pull request title": os.environ.get("PR_TITLE", ""), "Pull request description": os.environ.get("PR_BODY", "")}
    for commit in git("rev-list", "--no-merges", f"{base}..{head}").split():
        texts[f"Commit message {commit[:8]}"] = git("log", "-1", "--format=%B", commit)
    for place, text in texts.items():
        # A file path such as .claude/settings.json or CLAUDE.md is the name of a file, not a mention.
        prose = re.sub(r"CLAUDE\.md|\.claude/\S*", "", text)
        if NAMES.search(prose):
            problems.append(("", f"{place} mentions Claude or Anthropic."))
        if names_company(text, private_names):
            problems.append(("", f"{place} contains company data."))


def check_headers(base, head, exempt, problems):
    skipped = NO_HEADER_NEEDED + NOT_APP_FOLDERS + exempt
    for path in git("diff", "--name-only", "-M", "--diff-filter=A", "-z", base, head).split("\0"):
        if os.path.splitext(path)[1].lower() not in NEEDS_HEADER or matches_any(path, skipped):
            continue
        top = "\n".join(git("show", f"{head}:{path}").splitlines()[:HEADER_LINES_SEARCHED]).lower()
        if not top.strip():
            continue
        if "where this appears" not in top or "what it does" not in top:
            problems.append((f"file={path},line=1", 'New file without a "Where this appears / What it does" header.'))


def list_folders(commit, exempt):
    folders = set()
    for path in git("ls-tree", "-r", "-z", "--name-only", commit).split("\0"):
        parts = path.split("/")[:-1]
        # Folders starting with a dot are tool settings, not part of the app.
        if any(part.startswith(".") for part in parts) or matches_any(path, NOT_APP_FOLDERS + exempt):
            continue
        folders.update("/".join(parts[:depth]) for depth in range(1, len(parts) + 1))
    return folders


def check_app_map(base, head, exempt, problems):
    changed = list_folders(base, exempt) ^ list_folders(head, exempt)
    is_map_updated = "APP_MAP.md" in git("diff", "--name-only", "--diff-filter=AM", "-z", base, head).split("\0")
    if changed and not is_map_updated:
        shown = ", ".join(sorted(changed)[:5])
        problems.append(("", f"Folders were added or removed ({shown}) but APP_MAP.md at the top folder was not updated."))


def main():
    head = os.environ["HEAD_SHA"]
    base = git("merge-base", os.environ["BASE_SHA"], head).strip()
    problems, warnings = [], []
    exempt = read_exempt_paths()
    private_names = read_private_names(problems)
    if not private_names:
        warnings.append(("", "Company names were NOT checked: the HARD_RULES_PRIVATE_NAMES secret is empty or not available. "
                         "Tenant addresses were still checked."))
    check_lines(base, head, private_names, problems, warnings)
    check_messages(base, head, private_names, problems)
    check_headers(base, head, exempt, problems)
    check_app_map(base, head, exempt, problems)

    for place, message in warnings[:MOST_WARNINGS_SHOWN]:
        print(f"::warning {place}::{message}")
    for place, message in problems:
        print(f"::error {place}::{message}")
    print(f"Hard rules: {len(problems)} problem(s), {len(warnings)} warning(s).")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
