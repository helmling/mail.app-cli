Never change git state in any repository. Do not run any command that writes to git history, refs, or the index — no `git commit`, `git commit --amend`, `git push`, `git tag`, `git rebase`, `git merge`, `git reset`, `git cherry-pick`, `git stash`, `git add`, or equivalents, whether directly, via subagents, or through shell scripts. Only read-only git commands are allowed (e.g., `status`, `diff`, `log`, `show`, `blame`). Leave all changes in the working tree for the user to review, commit, and publish themselves.

Release content must be user-facing only: never include verification details, private inbox/message/account evidence, or other internal proof.

`.surface` is a snapshot of every command and flag. `go test ./cmd` fails when it is stale; regenerate with `UPDATE_SURFACE=1 go test ./cmd -run TestSurfaceSnapshot` and leave the diff uncommitted so reviewers see surface changes.

Plans live in `docs/` (CLI ergonomics, TUI) and `plans/` (reliability roadmap).
