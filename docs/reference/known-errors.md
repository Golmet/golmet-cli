<p align="center">English | <a href="known-errors.pt-br.md">Português (Brasil)</a></p>

# KNOWN_ERRORS — Known errors of the Golmet workflow

> Reactive: entries are born from real support or operations incidents. Format: symptom, cause, workaround, status. Never proactive. This page translates [known-errors.pt-br.md](known-errors.pt-br.md). If the two disagree, the PT-BR version is the source of truth.

## KE-001 — `publish-core.sh` hangs on push when run through WSL

- **Symptom:** `publish/publish-core.sh` builds the snapshot and creates the commit in the `gm-core` clone, but the `git push` step hangs indefinitely (tool timeout) when the script runs through WSL/bash on Windows.
- **Cause:** the WSL git has no credential helper configured, so it asks for a credential interactively and never gets one.
- **Workaround:** the commit already exists. Push from the Windows side: `git -C ~ push origin main`. The permanent fix (to do) is for the script to delegate the push to the Windows git (`git.exe`) or to require `gh auth setup-git` in WSL.
- **Status:** ✅ resolved (IMP-117). The script uses `GIT_TERMINAL_PROMPT=0` (it never hangs, it fails fast) and, if the push fails, prints the exact push command for the Windows side (`wslpath -w`). It happened in the releases `af3da4a`, `16bae95` and `44637a3` (before the fix).
- **Reference:** IMP-113/IMP-115 · Oct 20-21, 2026.
