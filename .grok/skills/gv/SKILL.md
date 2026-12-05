---
name: gv
description: >
  Use the gv CLI for GitVerse: repositories, pull requests, issues, releases,
  packages, Actions, and GigaID login. Triggers: GitVerse, gitverse.ru, gv,
  gitverse-cli, GigaID, "аналог gh". Use when the user runs /gv or asks to do
  something on GitVerse from the terminal. Read this before guessing flags.
---

# gv

`gv` is the GitVerse CLI. The package name is `gitverse-cli`; the command is `gv`. Do not `apt install gv` — that package is GNU gv, a PostScript viewer.

Help in the binary is English and is the source of truth:

```bash
gv <command> --help
```

The same text, plus the Russian reference:

- English: `docs/commands.md` in this repo, or https://veryviolet.gitverse.site/gv/commands.html
- Russian: `docs/commands.ru.md`, or https://veryviolet.gitverse.site/gv/commands.ru.html
- Index: https://veryviolet.gitverse.site/gv/llms.html

Read the reference for the command you are about to run. Do not invent flags.

## Auth

`gv auth login` opens a browser for GigaID. The public client id is built in. Access tokens last one hour and refresh themselves for 30 days.

A token in `GV_TOKEN` or `GITVERSE_TOKEN` overrides the saved session and is not refreshed.

## Repository

Commands that act on a repository take `-R OWNER/REPO`. Without it, gv uses the git remote of the current directory: upstream, then gitverse, then origin.

## API paths that are not GitHub

`gv api` prints the server body unchanged.

- `GET /repos/{owner}/{repo}/tags` is not in the API. It returns 400 `VALIDATION_ERROR`. Tags are `GET /repos/{owner}/{repo}/git/matching-refs/tags`.
- A repository with no releases returns 404 `REPO_NOT_FOUND` on `GET /repos/{owner}/{repo}/releases`. `gv release list` turns that into an empty list when the repository itself exists. `gv api` does not.
- `GET /orgs/{org}/repo-groups/tree` returns 400 `VALIDATION_ERROR` with no field name. The cause is not established.
- List pages are 30 items. A `Link` to `gitverse.ru/public/api/...` is not followed; gv asks the API host for the next page.
