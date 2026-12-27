#!/usr/bin/env bash
# PreToolUse hook for the Bash tool, enforcing the Git and Remote Boundaries of .claude/CLAUDE.md
# and the server rules of CLAUDE.md:
# - deny: dev servers and the release build, which are the user's alone;
# - allow: creating the request's branch, staging, committing, a plain push, a version tag, going back
#   to `main` and fast-forwarding it to a branch;
# - ask: every other git command that changes the index, the history, a branch or a remote, and
#   every `gh` call, so that the user approves or refuses each one in the permission prompt.
# A pattern matches only at a command start (line start, or after ; & | ( ` ), past any prefix
# running the command (VAR=value, env, command, time, nohup, sudo, exec, xargs, sh -c "...") and a
# path to it, so a quoted mention passes; a heredoc line starting with such a command is still
# caught: write that file with a tool.
set -euo pipefail

cmd="$(jq -r '.tool_input.command // empty')"
[ -z "$cmd" ] && exit 0

deny() {
    echo "BLOCKED by project hook: $1 Give the command to the user instead." >&2
    exit 2
}

ask() {
    jq -n --arg reason "Project hook: $1 needs the user's explicit approval." \
        '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "ask", permissionDecisionReason: $reason}}'
    exit 0
}

has() { printf '%s' "$cmd" | grep -qP "$1"; }

# A command start: the line start, or after ; & | ( ` or a newline, then the prefixes running a
# command, then a path to it.
start='(^|[;&|(`\n]\s*)((\w+=\S*|env|command|builtin|time|nohup|sudo|exec|xargs)\s+(-\S+\s+)*|(ba|z|da)?sh\s+-c\s+["\x27]?)*(\S*/)?'
# `git`, then its global options (-C <dir>, -c <k=v>, --no-pager, --git-dir=...), then a space.
git="${start}"'git(\s+-[Cc]\s+\S+|\s+--?[A-Za-z][\w-]*(=\S+)?)*\s+'

has "${start}go(\s+-C\s*\S+)?\s+run\b" && deny "'go run' launches a dev process."
has "${start}npm\s+run\s+start-dev\b" && deny "'npm run start-dev' launches the frontend dev server."
has "${start}(npx\s+)?vite\b" && deny "launching vite directly is not allowed."
has "${start}mise\s+run\s+(dev\S*|build-app)\b" && deny "dev servers and the release build are the user's."

has "${start}gh\b" && ask "a GitHub CLI call"

# The merge of a finished branch (.claude/CLAUDE.md): only these two exact forms, taken out of the
# command so that whatever goes with them is still checked below.
end='(\s*(2>&1\s*)?($|[;&|]))'
cmd="$(printf '%s' "$cmd" | sed -E \
    -e "s/(^|[;&|])\s*git switch main${end}/\1 true\2/g" \
    -e "s/(^|[;&|])\s*git merge --ff-only [A-Za-z0-9][A-Za-z0-9._\/-]*${end}/\1 true\2/g")"

# What Claude runs on a request's branch (.claude/CLAUDE.md): creating the branch, staging,
# committing, a plain push and a version tag (`X.Y.Z`, `X.Y.Z-beta`); a
# forced push, deleting a tag and every rewrite still ask.
if ! has "${git}(rm|mv|rebase|merge|cherry-pick|reset|revert|restore|clean|stash|pull|fetch|clone)\b"; then
    has "${git}push\b.*(\s-f\b|--force)" && ask "a forced push"
    has "${git}(add|commit|push)\b" && exit 0
    has "${git}(switch\s+-c|checkout\s+-b)\s+\S+\s+main\s*($|[;&|])" && exit 0
    has "${git}tag\s+v?\d+\.\d+\.\d+(-beta)?\s*($|[;&|])" && exit 0
fi

has "${git}(add|rm|mv|commit|rebase|merge|cherry-pick|reset|revert|checkout|switch|restore|clean|apply|am|push|pull|fetch|clone)\b" &&
    ask "a state-changing or remote git command"
has "${git}(update-ref|update-index|symbolic-ref|commit-tree|read-tree|filter-branch|filter-repo|replace|notes|gc|prune|init|submodule)\b" &&
    ask "a git plumbing or maintenance command that writes"
has "${git}config\s+(?!(--get|--get-all|--get-regexp|--list|-l|--show-origin)\b)\S" && ask "a git config change"
has "${git}stash(?!\s+(list|show)\b)" && ask "git stash (other than list/show)"
has "${git}worktree\s+(add|remove|move|prune)\b" && ask "git worktree add/remove"
has "${git}remote\s+(add|remove|rm|rename|set-url|prune)\b" && ask "a git remote change"
has "${git}tag\s+(?!(-l|--list)\b)[^\s|;&]" && ask "creating or deleting a git tag"
has "${git}branch\s+(?!(-l|--list|-a|--all|-r|--remotes|-v|-vv|--show-current|--contains|--merged|--no-merged)\b)[^\s|;&]" &&
    ask "creating, renaming or deleting a git branch"

exit 0
