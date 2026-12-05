# gv command reference

Full description of every command, flag and example. This is the same text `gv <command> --help` prints. Russian: [commands.ru.md](commands.ru.md).

## Contents

- [gv api](#gv-api)
- [gv auth](#gv-auth)
- [gv auth docker-login](#gv-auth-docker-login)
- [gv auth git-credential](#gv-auth-git-credential)
- [gv auth login](#gv-auth-login)
- [gv auth logout](#gv-auth-logout)
- [gv auth setup-git](#gv-auth-setup-git)
- [gv auth status](#gv-auth-status)
- [gv auth token](#gv-auth-token)
- [gv group](#gv-group)
- [gv group create](#gv-group-create)
- [gv group delete](#gv-group-delete)
- [gv group edit](#gv-group-edit)
- [gv group grant](#gv-group-grant)
- [gv group grant add](#gv-group-grant-add)
- [gv group grant delete](#gv-group-grant-delete)
- [gv group grant list](#gv-group-grant-list)
- [gv group invitation](#gv-group-invitation)
- [gv group invitation accept](#gv-group-invitation-accept)
- [gv group invitation cancel](#gv-group-invitation-cancel)
- [gv group invitation decline](#gv-group-invitation-decline)
- [gv group invitation list](#gv-group-invitation-list)
- [gv group tree](#gv-group-tree)
- [gv group view](#gv-group-view)
- [gv issue](#gv-issue)
- [gv issue attach](#gv-issue-attach)
- [gv issue close](#gv-issue-close)
- [gv issue comment](#gv-issue-comment)
- [gv issue create](#gv-issue-create)
- [gv issue delete](#gv-issue-delete)
- [gv issue develop](#gv-issue-develop)
- [gv issue edit](#gv-issue-edit)
- [gv issue list](#gv-issue-list)
- [gv issue reopen](#gv-issue-reopen)
- [gv issue sub](#gv-issue-sub)
- [gv issue sub add](#gv-issue-sub-add)
- [gv issue sub list](#gv-issue-sub-list)
- [gv issue sub remove](#gv-issue-sub-remove)
- [gv issue types](#gv-issue-types)
- [gv issue view](#gv-issue-view)
- [gv label](#gv-label)
- [gv label create](#gv-label-create)
- [gv label edit](#gv-label-edit)
- [gv label list](#gv-label-list)
- [gv milestone](#gv-milestone)
- [gv milestone close](#gv-milestone-close)
- [gv milestone create](#gv-milestone-create)
- [gv milestone delete](#gv-milestone-delete)
- [gv milestone edit](#gv-milestone-edit)
- [gv milestone list](#gv-milestone-list)
- [gv milestone view](#gv-milestone-view)
- [gv org](#gv-org)
- [gv org list](#gv-org-list)
- [gv package](#gv-package)
- [gv package delete](#gv-package-delete)
- [gv package list](#gv-package-list)
- [gv package push](#gv-package-push)
- [gv package versions](#gv-package-versions)
- [gv pr](#gv-pr)
- [gv pr checkout](#gv-pr-checkout)
- [gv pr checks](#gv-pr-checks)
- [gv pr close](#gv-pr-close)
- [gv pr comment](#gv-pr-comment)
- [gv pr commits](#gv-pr-commits)
- [gv pr create](#gv-pr-create)
- [gv pr diff](#gv-pr-diff)
- [gv pr edit](#gv-pr-edit)
- [gv pr files](#gv-pr-files)
- [gv pr list](#gv-pr-list)
- [gv pr reopen](#gv-pr-reopen)
- [gv pr review](#gv-pr-review)
- [gv pr view](#gv-pr-view)
- [gv project](#gv-project)
- [gv project close](#gv-project-close)
- [gv project column](#gv-project-column)
- [gv project column create](#gv-project-column-create)
- [gv project column delete](#gv-project-column-delete)
- [gv project column edit](#gv-project-column-edit)
- [gv project create](#gv-project-create)
- [gv project delete](#gv-project-delete)
- [gv project edit](#gv-project-edit)
- [gv project item-add](#gv-project-item-add)
- [gv project item-delete](#gv-project-item-delete)
- [gv project item-list](#gv-project-item-list)
- [gv project list](#gv-project-list)
- [gv project view](#gv-project-view)
- [gv release](#gv-release)
- [gv release create](#gv-release-create)
- [gv release delete](#gv-release-delete)
- [gv release download](#gv-release-download)
- [gv release list](#gv-release-list)
- [gv release upload](#gv-release-upload)
- [gv release view](#gv-release-view)
- [gv repo](#gv-repo)
- [gv repo clone](#gv-repo-clone)
- [gv repo create](#gv-repo-create)
- [gv repo delete](#gv-repo-delete)
- [gv repo fork](#gv-repo-fork)
- [gv repo group](#gv-repo-group)
- [gv repo group get](#gv-repo-group-get)
- [gv repo group set](#gv-repo-group-set)
- [gv repo list](#gv-repo-list)
- [gv repo migrate](#gv-repo-migrate)
- [gv repo migrate-status](#gv-repo-migrate-status)
- [gv repo read-file](#gv-repo-read-file)
- [gv repo view](#gv-repo-view)
- [gv run](#gv-run)
- [gv run cancel](#gv-run-cancel)
- [gv run download](#gv-run-download)
- [gv run list](#gv-run-list)
- [gv run rerun](#gv-run-rerun)
- [gv run view](#gv-run-view)
- [gv run watch](#gv-run-watch)
- [gv secret](#gv-secret)
- [gv secret delete](#gv-secret-delete)
- [gv secret list](#gv-secret-list)
- [gv secret set](#gv-secret-set)
- [gv variable](#gv-variable)
- [gv variable delete](#gv-variable-delete)
- [gv variable get](#gv-variable-get)
- [gv variable list](#gv-variable-list)
- [gv variable set](#gv-variable-set)
- [gv version](#gv-version)
- [gv workflow](#gv-workflow)
- [gv workflow list](#gv-workflow-list)
- [gv workflow run](#gv-workflow-run)
- [gv workflow view](#gv-workflow-view)

## gv

GitVerse from the command line

Work with GitVerse repositories, pull requests and issues without leaving the terminal.

```
gv <command> <subcommand> [flags]
```

Flags:

- `--hostname` — GitVerse hostname to operate against
- `-v, --version` — Show gv version

Examples:

```
$ gv repo view veryviolet/gv
  $ gv pr list
  $ gv issue create --title "Bug" --body "..."
  $ gv api /user
```

## gv api

Make an authenticated GitVerse API request

Make an authenticated HTTP request to the GitVerse API.

The endpoint is a path such as "/user" or "repos/{owner}/{repo}/pulls"; a full
URL is also accepted. The placeholders {owner}, {repo} and {hostname} are
filled in from the repository in the current directory.

The default method is GET, or POST when parameters are supplied. Parameters are
sent as a query string for GET and HEAD, and as a JSON body otherwise.

With --paginate, every page of a collection is fetched and the arrays are
merged into a single JSON array.

```
gv api <endpoint> [flags]
```

Flags:

- `-F, --field` — Add a typed parameter in `key=value` format
- `-H, --header` — Add an HTTP request header in `key:value` format
- `-i, --include` — Include the HTTP status line and response headers
- `--input` — Send the contents of `file` as the body (use "-" for stdin)
- `-q, --jq` — Filter the JSON response with a jq `expression`
- `--limit` — Stop after fetching `n` items when paginating
- `-X, --method` — HTTP method for the request
- `--paginate` — Fetch every page of a paginated collection
- `-f, --raw-field` — Add a string parameter in `key=value` format
- `--silent` — Do not print the response body
- `-t, --template` — Format the JSON response with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
# the authenticated user
  $ gv api /user

  # pull requests of the current repository
  $ gv api repos/{owner}/{repo}/pulls

  # every repository you can see, as a flat list of names
  $ gv api /user/repos --paginate --jq '.[].full_name'

  # create an issue
  $ gv api repos/{owner}/{repo}/issues -f title='Bug' -f body='Steps...'

  # close a pull request
  $ gv api -X PATCH repos/{owner}/{repo}/pulls/12 -f state=closed
```

## gv auth

Authenticate gv with GitVerse

Manage the credentials gv uses.

GitVerse issues personal access tokens from the web interface; gv stores the
token you paste in `$GV_CONFIG_DIR/hosts.yml` with 0600 permissions.
The environment variables GV_TOKEN and GITVERSE_TOKEN take precedence over the
stored credential and are never written to disk.

```
gv auth <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv auth docker-login

Log the container engine in to the GitVerse registry

Authenticate docker or podman against the GitVerse container registry
using the token gv already holds.

The registry lives on the same host as the repositories, so images are named
`<host>/<owner>/<image>`. The token is passed to the engine on standard
input and never appears in the process list or the shell history.

```
gv auth docker-login [flags]
```

Flags:

- `--engine` — Container engine to use: {docker|podman|nerdctl}
- `-h, --hostname` — The GitVerse host whose registry to log in to
- `--verify` — Check the token against the registry before logging in

Examples:

```
$ gv auth docker-login
  $ gv auth docker-login --engine podman
```

## gv auth git-credential

Hidden command: `gv` does not list it.

Implement the git credential helper protocol

```
gv auth git-credential
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv auth login

Authenticate with a GitVerse host

Log in through the browser, or store a personal access token.

The browser flow is Authorization Code with PKCE. GitVerse signs the user in
with GigaID on that page; device flow is not offered. gv has a built-in
public client id. The application redirect is exactly:

  http://127.0.0.1:53682/callback

A public client has no secret. --client-id and GV_OAUTH_CLIENT_ID override
the built-in id. --client-secret is only for a confidential application.

The access token lasts one hour. gv refreshes it with the refresh token,
which lasts 30 days and is rotated on every refresh. Log in again only after
30 days without any gv command.

--with-token reads a personal access token from standard input. That is the
path for CI. Create one at https://gitverse.ru/settings/tokens.

```
gv auth login [flags]
```

Flags:

- `--client-id` — OAuth client id of a public GitVerse application
- `--client-secret` — OAuth client secret, only for a confidential application
- `-p, --git-protocol` — The protocol to use for git operations: {https|ssh}
- `-h, --hostname` — The GitVerse host to authenticate with
- `--scopes` — Scopes to request, separated by spaces
- `--skip-verify` — Store the token without checking it against the API
- `--with-token` — Read the token from standard input

Examples:

```
# open the browser and sign in with GigaID
  $ gv auth login

  # read a personal access token from a file
  $ gv auth login --with-token < token.txt
```

## gv auth logout

Remove stored credentials for a host

Forget the token stored for a GitVerse host.

Tokens supplied through GV_TOKEN or GITVERSE_TOKEN are not stored by gv and
cannot be removed this way; unset the variable instead.

```
gv auth logout [flags]
```

Flags:

- `-h, --hostname` — The host to log out of

## gv auth setup-git

Configure git to authenticate with the stored token

Register gv as a git credential helper for a GitVerse host.

Afterwards `git clone`, `git fetch` and `git push` over
HTTPS use the token gv holds, so no separate git credential setup is needed.

```
gv auth setup-git [flags]
```

Flags:

- `-h, --hostname` — The host to configure

## gv auth status

Show the authentication state

Report which hosts gv has credentials for, where each credential came
from, and whether it is still accepted by the API.

```
gv auth status [flags]
```

Flags:

- `-h, --hostname` — Check a single host
- `-t, --show-token` — Display the token in the output
- `--skip-verify` — Do not contact the API

## gv auth token

Print the token gv would use

Print the authentication token gv resolves for a host.

Useful for feeding other tools, e.g. `curl -H "Authorization: Bearer $(gv auth token)"`.

```
gv auth token [flags]
```

Flags:

- `-h, --hostname` — The host to look up

## gv group

Work with repository groups

Work with GitVerse repository groups.

A group belongs to an organization and can contain repositories and nested
groups. The first argument of every command is the organization login.

```
gv group <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group create

Create a repository group

```
gv group create <org> <name> [flags]
```

Flags:

- `-d, --description` — Description
- `--display-name` — Name shown in the interface
- `--parent` — Parent group id
- `--private` — Make the group private

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv group create acme platform --display-name "Platform"
  $ gv group create acme api --parent 12 --private
```

## gv group delete

Delete a repository group

```
gv group delete <org> <id> [flags]
```

Flags:

- `--yes` — Do not ask for confirmation

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group edit

Edit a repository group

```
gv group edit <org> <id> [flags]
```

Flags:

- `-d, --description` — New description
- `--display-name` — New display name
- `--name` — New address name
- `--parent` — New parent group id
- `--private` — Visibility; pass --private=false to make it public

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group grant

Manage who can access a repository group

```
gv group grant <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group grant add

Grant a user or a team access to a group

```
gv group grant add <org> <group-id> [flags]
```

Flags:

- `--access` — Access mode: {read|write|admin}
- `--subject-id` — Numeric id of the user or team
- `--subject-type` — user or team

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv group grant add acme 12 --subject-type user --subject-id 34 --access write
```

## gv group grant delete

Remove a grant

```
gv group grant delete <org> <group-id> <grant-id> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group grant list

List grants on a group

```
gv group grant list <org> <group-id> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group invitation

Manage repository group invitations

Manage repository group invitations.

list without --group shows invitations addressed to you. list --group shows
invitations that group has sent. accept and decline act on an invitation
addressed to you. cancel withdraws one the group has sent.

```
gv group invitation <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group invitation accept

Accept a repository group invitation

```
gv group invitation accept <org> <invitation-id> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group invitation cancel

Cancel an invitation a group has sent

```
gv group invitation cancel <org> <group-id> <invitation-id> [flags]
```

Flags:

- `--yes` — Do not ask for confirmation

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group invitation decline

Decline a repository group invitation

```
gv group invitation decline <org> <invitation-id> [flags]
```

Flags:

- `--yes` — Do not ask for confirmation

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group invitation list

List repository group invitations

```
gv group invitation list <org> [flags]
```

Flags:

- `--group` — List invitations sent by this group id

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group tree

List one level of repository groups

```
gv group tree <org> [flags]
```

Flags:

- `--parent` — List the children of this group id

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv group view

Show a repository group

```
gv group view <org> [<id>] [flags]
```

Flags:

- `--path` — Group path, for example platform/api

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv issue

Work with issues

List, inspect, open and close issues.

GitVerse returns issues and pull requests from the same endpoint; gv filters
pull requests out of issue listings unless --include-prs is given.

```
gv issue <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv issue attach

Attach files to an issue

```
gv issue attach <number> [<file>...] [flags]
```

Flags:

- `--delete` — Delete the attachment with this id

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue attach 12 screenshot.png
  $ gv issue attach 12 --delete 34
```

## gv issue close

Close an issue

```
gv issue close <number> [flags]
```

Flags:

- `-c, --comment` — Leave a closing `comment`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue close 12 --comment "Fixed in 1.4.1"
```

## gv issue comment

Comment on an issue or pull request

Add a comment.

The same endpoint serves issues and pull requests, so this works for either.

```
gv issue comment <number> [flags]
```

Flags:

- `-b, --body` — Text of the comment
- `-F, --body-file` — Read the comment from `file` (use "-" for stdin)

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue comment 12 --body "Reproduced on 1.4.0"
  $ git log -1 | gv issue comment 12 --body-file -
```

## gv issue create

Open a new issue

Create an issue.

A title is required; gv does not open an editor. Use --body-file - to read a
long description from standard input.

```
gv issue create [flags]
```

Flags:

- `-a, --assignee` — Assign `people` to the issue
- `-b, --body` — Body of the issue
- `-F, --body-file` — Read the body from `file` (use "-" for stdin)
- `--due-date` — Due `date` in YYYY-MM-DD format
- `-l, --label` — Add `labels` to the issue
- `-m, --milestone` — Milestone `title`
- `-t, --title` — Title of the issue
- `--type` — Issue type code from `gv issue types`
- `-w, --web` — Open the new-issue form in a browser instead

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue create --title "Crash on startup" --body "Steps: ..."
  $ gv issue create -t "Docs" -F notes.md --label docs --assignee veryviolet
```

## gv issue delete

Delete an issue

Delete an issue. This cannot be undone.

Interactively you are asked to retype the issue number. In scripts, pass --yes.

```
gv issue delete <number> [flags]
```

Flags:

- `--yes` — Skip the confirmation prompt

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue delete 12 --yes
```

## gv issue develop

Manage branches and pull requests linked to an issue

```
gv issue develop <number> [flags]
```

Flags:

- `-b, --branch` — Attach this branch
- `-l, --list` — List linked branches and pull requests
- `--pull` — Attach this pull request number
- `--remove-branch` — Detach this branch
- `--remove-pull` — Detach this pull request number

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue develop 12 --list
  $ gv issue develop 12 --branch feature
  $ gv issue develop 12 --pull 4
  $ gv issue develop 12 --remove-branch feature
```

## gv issue edit

Edit an issue

Change the title, body, labels or assignees of an issue.

Only the flags you pass are sent. Note that --label and --assignee replace the
existing sets rather than adding to them, because the API takes whole lists.

```
gv issue edit <number> [flags]
```

Flags:

- `-a, --assignee` — Replace the assignees with these `logins`
- `-b, --body` — New body
- `-F, --body-file` — Read the new body from `file` (use "-" for stdin)
- `--due-date` — New due `date` in YYYY-MM-DD format
- `-l, --label` — Replace the labels with these `names`
- `-m, --milestone` — Milestone `title`
- `-t, --title` — New title

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue edit 12 --title "Clearer title"
  $ gv issue edit 12 --label bug --label regression
```

## gv issue list

List issues

```
gv issue list [flags]
```

Flags:

- `-a, --assignee` — Filter by assignee `login`
- `--author` — Filter by author `login`
- `--include-prs` — Include pull requests in the listing
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the issues as JSON
- `-l, --label` — Filter by `labels`
- `-L, --limit` — Maximum number of issues to list
- `--mention` — Filter by mentioned `login`
- `--milestone` — Filter by `milestone`
- `-S, --search` — Search issues with a `query`
- `-s, --state` — Filter by state: {open|closed|all}
- `-t, --template` — Format the JSON output with a Go `template`
- `-w, --web` — List issues in a browser

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue list
  $ gv issue list --state all --label bug --limit 100
  $ gv issue list --assignee veryviolet --json --jq '.[].title'
```

## gv issue reopen

Reopen a closed issue

```
gv issue reopen <number> [flags]
```

Flags:

- `-c, --comment` — Leave a `comment` when reopening

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue reopen 12
```

## gv issue sub

Work with sub-issues

```
gv issue sub <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv issue sub add

Link a sub-issue

```
gv issue sub add <parent> <child> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv issue sub list

List sub-issues

```
gv issue sub list <number> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv issue sub remove

Unlink a sub-issue

```
gv issue sub remove <parent> <child> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv issue types

List an organization's issue types

```
gv issue types <org> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv issue view

Show an issue

```
gv issue view <number> [flags]
```

Flags:

- `-c, --comments` — Show the comment thread
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the issue as JSON
- `-t, --template` — Format the JSON output with a Go `template`
- `-w, --web` — Open the issue in a browser

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv issue view 12
  $ gv issue view 12 --comments
```

## gv label

Work with labels

List, create and edit labels in a repository.

The GitVerse API has no endpoint for deleting a label, so there is no
"label delete" command.

```
gv label <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv label create

Create a label

Create a label.

The color is a 6 digit hex value. When it is omitted, one is chosen from a
fixed palette so the command matches gh, which does not require a color.
--force updates the color and description when the label already exists.

```
gv label create <name> [flags]
```

Flags:

- `-c, --color` — Color of the label, as hex
- `-d, --description` — Description of the label
- `--exclusive` — Exclusive label; the name must be scope/value
- `-f, --force` — Update the label if it already exists

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv label create bug --description "Something isn't working" --color E99695
  $ gv label create bug --force --color B60205
```

## gv label edit

Edit a label

```
gv label edit <name> [flags]
```

Flags:

- `-c, --color` — New color, as hex
- `-d, --description` — New description
- `--exclusive` — Whether the label is exclusive (scope/value)
- `-n, --name` — New name

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv label edit bug --color B60205
  $ gv label edit bug --name defect
```

## gv label list

List labels in a repository

```
gv label list [flags]
```

Flags:

- `--archived` — Include archived labels
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of labels to list
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv milestone

Work with milestones

```
gv milestone <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv milestone close

Close a milestone

```
gv milestone close <title> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv milestone create

Create a milestone

```
gv milestone create <title> [flags]
```

Flags:

- `-d, --description` — Description
- `--due` — Due date, as understood by the API

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv milestone create "v0.4" --description "Next release" --due 2026-12-31
```

## gv milestone delete

Delete a milestone

```
gv milestone delete <title> [flags]
```

Flags:

- `--yes` — Skip the confirmation requirement in scripts

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv milestone edit

Edit a milestone

```
gv milestone edit <title> [flags]
```

Flags:

- `-d, --description` — New description
- `--due` — New due date
- `-t, --title` — New title

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv milestone list

List milestones

```
gv milestone list [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of milestones to list
- `-s, --state` — Filter by state: {open|closed|all}
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv milestone view

Show a milestone

```
gv milestone view <title> [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv org

Work with organizations

```
gv org <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv org list

List organizations for the authenticated user

```
gv org list [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of organizations to list
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv org list
```

## gv package

Work with packages and container images

List and delete packages published to GitVerse.

Container images live in the registry on the same host as the repositories:
an image is named `gitverse.ru/<owner>/<image>` and `docker login gitverse.ru`
takes the same token gv uses — see `gv auth docker-login`.

The REST API can only address a package whose name is already known, so
`gv package list` reads the registry catalogue instead.

```
gv package <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv package delete

Delete a package or one of its versions

Delete a whole package, or a single version with --version.

This cannot be undone: an image deleted from the registry is gone, and anyone
pulling that tag will start getting errors.

```
gv package delete [<owner>/]<package> [flags]
```

Flags:

- `--org` — The owner is an organization
- `--type` — Package `type`: {container|generic|debian|rpm|maven|npm|pypi|helm|nuget|go}
- `--version` — Delete only this version `id`
- `--yes` — Skip the confirmation prompt

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv package delete gv --version 42
  $ gv package delete veryviolet/gv --yes
```

## gv package list

List container images of an owner

List the registry repositories belonging to an owner.

The REST API cannot enumerate packages, so this reads the registry catalogue,
which is shared by the whole platform and sorted by name: gv starts at the
owner's prefix rather than walking the catalogue from the beginning.

```
gv package list [<owner>] [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the packages as JSON
- `-L, --limit` — Maximum number of packages to list
- `--tags` — Also fetch the tags of each image
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv package list
  $ gv package list veryviolet --tags
```

## gv package push

Publish packages to the GitVerse registries

Upload .deb, .rpm or arbitrary files to the package registries.

The registry signs the repository metadata itself, so clients verify the
packages against a published key — unlike a plain file share. The kind is
guessed from the extension and can be forced with --kind.

Files are immutable: republishing the same name, version and architecture
fails until the existing version is deleted.

```
gv package push <file>... [flags]
```

Flags:

- `--component` — Debian `component`
- `--distribution` — Debian `distribution`
- `--group` — RPM `group`; empty publishes to the owner-wide repository
- `--kind` — Registry to use: {deb|rpm|generic} (guessed from the extension)
- `--name` — Generic package `name`
- `--owner` — Publish under this `owner` instead of the authenticated user
- `--version` — Generic package `version`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv package push dist/gv_0.2.0-1_amd64.deb
  $ gv package push dist/*.rpm --group gv
  $ gv package push notes.txt --kind generic --name gv --version 0.2.0
```

## gv package versions

List the versions of a package

List the published versions of one package.

For container images the version name is the tag. Pass --org when the package
belongs to an organization: users and organizations live under different API
paths and gv cannot tell them apart from the name alone.

```
gv package versions [<owner>/]<package> [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the versions as JSON
- `-L, --limit` — Maximum number of versions to list
- `--org` — The owner is an organization
- `-t, --template` — Format the JSON output with a Go `template`
- `--type` — Package `type`: {container|generic|debian|rpm|maven|npm|pypi|helm|nuget|go}

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

Examples:

```
$ gv package versions gv
  $ gv package versions veryviolet/gv
  $ gv package versions myorg/service --org
```

## gv pr

Work with pull requests

List, inspect and open pull requests.

Commands that take a pull request accept its number; inside a git checkout the
pull request for the current branch is found automatically.

Note: the GitVerse API exposes no endpoint for merging a pull request, so gv
has no "pr merge" command. Merge from the web interface. Reviews are
"pr review"; marking a draft ready is also missing from the API, which has
no field for it on update.

```
gv pr <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv pr checkout

Check out a pull request locally

Fetch the head of a pull request and switch to it.

gv first tries the server-side ref "pull/<number>/head". Not every GitVerse
deployment publishes those refs, so it falls back to fetching the head branch
directly from the fork it lives in.

```
gv pr checkout <number> [flags]
```

Flags:

- `-b, --branch` — Local branch `name` to create

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr checkout 42
  $ gv pr checkout 42 --branch review-42
```

## gv pr checks

Show CI runs for a pull request

```
gv pr checks [<number>] [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv pr close

Close a pull request

```
gv pr close [<number>] [flags]
```

Flags:

- `-c, --comment` — Leave a closing `comment`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr close 42 --comment "Superseded by #45"
```

## gv pr comment

Add a comment to a pull request

```
gv pr comment [<number>] [flags]
```

Flags:

- `-b, --body` — Comment body
- `-F, --body-file` — Read the body from `file` (use "-" for stdin)

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr comment --body "LGTM"
  $ gv pr comment 12 --body-file notes.md
```

## gv pr commits

List the commits of a pull request

```
gv pr commits [<number>] [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the commits as JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr commits 42
```

## gv pr create

Open a pull request

Create a pull request.

The head branch defaults to the current git branch and the base branch to the
repository's default branch. A title is required; gv does not open an editor.

```
gv pr create [flags]
```

Flags:

- `-a, --assignee` — Assign `people` to the pull request
- `-B, --base` — The `branch` to merge into
- `-b, --body` — Body of the pull request
- `-F, --body-file` — Read the body from `file` (use "-" for stdin)
- `-d, --draft` — Open the pull request as a draft
- `-H, --head` — The `branch` that contains the commits
- `-l, --label-id` — Add labels by numeric `id`
- `--push` — Push the head branch to the remote first
- `-t, --title` — Title of the pull request
- `-w, --web` — Open the compare page in a browser instead

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr create --title "Fix pagination" --body "Closes #12"
  $ gv pr create -t "WIP" --draft --base develop
  $ gv pr create -t "Docs" -F description.md --push
```

## gv pr diff

Show the changes of a pull request

Print the patch of a pull request.

The diff is assembled from the per-file patches the API returns, so it is a
unified diff without the commit headers a "git format-patch" would carry.

```
gv pr diff [<number>] [flags]
```

Flags:

- `--name-only` — Print only the names of the changed files

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr diff
  $ gv pr diff 42 --name-only
```

## gv pr edit

Edit a pull request

Change the title, body or base branch of a pull request.

Only the flags you pass are sent, so unspecified fields keep their values.

```
gv pr edit [<number>] [flags]
```

Flags:

- `-B, --base` — New base `branch`
- `-b, --body` — New body
- `-F, --body-file` — Read the new body from `file` (use "-" for stdin)
- `-t, --title` — New title

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr edit 42 --title "Better title"
  $ gv pr edit 42 --body-file notes.md
  $ gv pr edit 42 --base develop
```

## gv pr files

List the files a pull request changes

```
gv pr files [<number>] [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the files as JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr files 42
```

## gv pr list

List pull requests

```
gv pr list [flags]
```

Flags:

- `-B, --base` — Filter by base `branch`
- `--direction` — Sort `direction`: {asc|desc}
- `-H, --head` — Filter by head branch, as "branch" or "owner:branch"
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the pull requests as JSON
- `-L, --limit` — Maximum number of pull requests to list
- `--sort` — Sort by `field`
- `-s, --state` — Filter by state: {open|closed|merged|all}
- `-t, --template` — Format the JSON output with a Go `template`
- `-w, --web` — List pull requests in a browser

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr list
  $ gv pr list --state all --limit 50
  $ gv pr list --base main --json --jq '.[].title'
```

## gv pr reopen

Reopen a closed pull request

```
gv pr reopen [<number>] [flags]
```

Flags:

- `-c, --comment` — Leave a `comment` when reopening

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr reopen 42
```

## gv pr review

Add a review to a pull request

Add a review to a pull request.

Exactly one of --approve, --comment or --request-changes is required.
Without a number, the pull request for the current branch is reviewed.

```
gv pr review [<number>] [flags]
```

Flags:

- `-a, --approve` — Approve the pull request
- `-b, --body` — Body of the review
- `-F, --body-file` — Read the body from `file` (use "-" for stdin)
- `-c, --comment` — Comment on the pull request
- `-r, --request-changes` — Request changes on the pull request

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr review --approve
  $ gv pr review 123 --request-changes --body "needs a test"
```

## gv pr view

Show a pull request

Display the title, state, body and metadata of a pull request.

Without a number, the pull request for the current branch is used.

```
gv pr view [<number>] [flags]
```

Flags:

- `-c, --comments` — Show the comment thread
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the pull request as JSON
- `-t, --template` — Format the JSON output with a Go `template`
- `-w, --web` — Open the pull request in a browser

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv pr view
  $ gv pr view 42 --comments
  $ gv pr view 42 --web
```

## gv project

Work with repository projects

Work with GitVerse repository projects.

A project is addressed by the id the API returns. That id is what gh would
call the project number.

```
gv project <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv project close

Close a project

```
gv project close <id> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project column

Manage columns of a repository project

```
gv project column <command> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project column create

Add a column to a project

```
gv project column create <project-id> <title> [flags]
```

Flags:

- `--color` — Column color

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv project column create 12 Doing --color "#1D76DB"
```

## gv project column delete

Delete a project column

Delete a project column.

--move-to moves the column's tasks into another column. --remove-tasks
removes them from the project. The API names these task_action and
move_status_id.

```
gv project column delete <project-id> <column-id> [flags]
```

Flags:

- `--move-to` — Move tasks into this column id
- `--remove-tasks` — Remove the column's tasks from the project
- `--yes` — Do not ask for confirmation

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project column edit

Edit a project column

```
gv project column edit <project-id> <column-id> [flags]
```

Flags:

- `--color` — New color
- `--default` — Make this the default column
- `--sorting` — Sort position
- `--title` — New title

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project create

Create a project

```
gv project create <title> [flags]
```

Flags:

- `-d, --description` — Description

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv project create "Roadmap" --description "This quarter"
```

## gv project delete

Delete a project

```
gv project delete <id> [flags]
```

Flags:

- `--yes` — Do not ask for confirmation

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project edit

Edit a project

```
gv project edit <id> [flags]
```

Flags:

- `-d, --description` — New description
- `-t, --title` — New title

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project item-add

Add an issue or pull request to a project

```
gv project item-add <id> [flags]
```

Flags:

- `--issue` — Issue number to add
- `--pr` — Pull request number to add

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv project item-add 3 --issue 12
  $ gv project item-add 3 --pr 4
```

## gv project item-delete

Delete an item from a project

```
gv project item-delete <id> [flags]
```

Flags:

- `--item` — Item id to delete

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv project item-delete 3 --item 18
```

## gv project item-list

List items in a project

```
gv project item-list <id> [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of items to list
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project list

List projects in a repository

```
gv project list [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of projects to list
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv project view

View a project

```
gv project view <id> [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv release

Work with releases

Publish releases and attach build artefacts to them.

A release is identified by its tag; the tag must already exist in the
repository, or be created from --target when the release is published.

```
gv release <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv release create

Publish a release

Create a release for a tag and, optionally, attach files to it.

Files given as positional arguments or with --asset are uploaded once the
release exists.

```
gv release create <tag> [<file>...] [flags]
```

Flags:

- `-a, --asset` — Additional `files` to attach
- `-d, --draft` — Save the release as a draft
- `-n, --notes` — Release notes
- `-F, --notes-file` — Read the release notes from `file` (use "-" for stdin)
- `-p, --prerelease` — Mark the release as a prerelease
- `--target` — Branch or commit the tag should point at
- `-t, --title` — Title of the release

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv release create v0.1.0 --title "gv 0.1.0" --notes-file CHANGELOG.md
  $ gv release create v0.1.0 dist/*.deb dist/*.rpm
  $ gv release create v0.2.0-rc1 --prerelease --target main
```

## gv release delete

Delete a release

Delete a release. The git tag itself is left alone.

```
gv release delete <tag> [flags]
```

Flags:

- `--yes` — Skip the confirmation prompt

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv release delete v0.1.0 --yes
```

## gv release download

Download release assets

Download assets attached to a release.

Without a tag, the latest release is used. --pattern selects assets by glob,
matched against the file name. Repeat the flag to keep more than one pattern.

```
gv release download [<tag>] [flags]
```

Flags:

- `--clobber` — Overwrite existing files
- `-D, --dir` — Directory to write files into
- `-O, --output` — Write the single selected asset to this file
- `-p, --pattern` — Download only assets matching this glob

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv release download v0.3.2 --pattern '*.tar.gz'
  $ gv release download --dir dist
```

## gv release list

List releases

```
gv release list [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the releases as JSON
- `-L, --limit` — Maximum number of releases to list
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv release upload

Attach files to a release

Upload build artefacts to an existing release.

With --clobber an asset of the same name is deleted first; otherwise the API
decides what to do with a duplicate name.

```
gv release upload <tag> <file>... [flags]
```

Flags:

- `--clobber` — Replace assets of the same name

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv release upload v0.1.0 dist/gv_0.1.0_amd64.deb
  $ gv release upload v0.1.0 dist/* --clobber
```

## gv release view

Show a release

Show a release and the files attached to it. Without a tag, the latest release is shown.

```
gv release view [<tag>] [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the release as JSON
- `-t, --template` — Format the JSON output with a Go `template`
- `-w, --web` — Open the release in a browser

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv repo

Work with GitVerse repositories

Create, inspect, clone and fork repositories.

Commands that take a repository accept it as "OWNER/REPO"; run inside a git
repository with a GitVerse remote and the argument can be omitted.

```
gv repo <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv repo clone

Clone a repository locally

Clone a GitVerse repository.

Arguments after "--" are passed straight to git clone. When the repository is
a fork, a remote named "upstream" is added for its parent.

```
gv repo clone <repository> [<directory>] [-- <git-flags>...]
```

Flags:

- `-p, --protocol` — Clone protocol to use: {https|ssh}
- `--upstream-remote-name` — Remote `name` to create for the parent of a fork

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo clone gitverse/rest-api-description
  $ gv repo clone veryviolet/gv gv-cli
  $ gv repo clone veryviolet/gv -- --depth 1
```

## gv repo create

Create a new repository

Create a repository on GitVerse.

Pass "OWNER/NAME" to create it inside an organization you belong to; a bare
name creates it under your own account. New repositories are private unless
--public is given.

```
gv repo create <name> [flags]
```

Flags:

- `--add-readme` — Initialise the repository with a README
- `-c, --clone` — Clone the new repository afterwards
- `-d, --description` — Description of the repository
- `--gitignore` — Gitignore `templates` to apply
- `--private` — Make the repository private (default)
- `--public` — Make the repository public
- `--template` — Mark the repository as a template

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo create my-project --private --add-readme
  $ gv repo create myorg/service --description "Billing service" --public
  $ gv repo create tools --clone
```

## gv repo delete

Delete a repository

Delete a repository on GitVerse. This cannot be undone.

Interactively you are asked to retype the full repository name. In scripts,
pass --yes to skip the prompt.

```
gv repo delete [<repository>] [flags]
```

Flags:

- `--yes` — Skip the confirmation prompt

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo delete veryviolet/scratch
  $ gv repo delete veryviolet/scratch --yes
```

## gv repo fork

Create a fork of a repository

Fork a repository into your account or an organization.

Run inside a clone of the upstream repository and pass --remote to add the new
fork as a git remote.

```
gv repo fork [<repository>] [flags]
```

Flags:

- `--clone` — Clone the fork afterwards
- `--fork-name` — Rename the forked repository
- `--org` — Create the fork in an `organization`
- `--remote` — Add the fork as a git remote in the current repository
- `--remote-name` — Remote `name` to use with --remote

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo fork gitverse/rest-api-description --clone
  $ gv repo fork --org myorg --remote
```

## gv repo group

Show or set the repository group

```
gv repo group [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv repo group get

Show which group this repository belongs to

```
gv repo group get [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv repo group set

Move this repository into a group

```
gv repo group set [<group-id>] [flags]
```

Flags:

- `--root` — Move the repository to the organization root

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv repo list

List repositories

List repositories owned by you, by a user, or by an organization.

The API returns every repository the token can see; the --fork, --source,
--public and --private flags filter that list client-side.

```
gv repo list [<owner>] [flags]
```

Flags:

- `--fork` — Show only forks
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the repositories as JSON
- `-L, --limit` — Maximum number of repositories to list
- `--org` — List repositories of an `organization`
- `--private` — Show only private repositories
- `--public` — Show only public repositories
- `--source` — Show only repositories that are not forks
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo list
  $ gv repo list veryviolet --limit 50
  $ gv repo list --org myorg --source
```

## gv repo migrate

Import a repository from another Git host

```
gv repo migrate <source-url> [flags]
```

Flags:

- `-d, --description` — Description
- `--include-closed-issues` — Also import closed issues
- `--include-closed-pulls` — Also import closed pull requests
- `--issues` — Import issues
- `--labels` — Import labels
- `--milestones` — Import milestones
- `--name` — Name of the new repository
- `--owner` — Owner of the new repository
- `--password` — Password for the source
- `--private` — Make the new repository private
- `--pulls` — Import pull requests
- `--releases` — Import releases
- `--source-type` — Source kind: {git|github|gitea|gitlab}
- `--token` — Token for the source API
- `--username` — Username for the source

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo migrate https://github.com/cli/cli.git --name cli --issues --pulls --source-type github --token "$GH_TOKEN"
```

## gv repo migrate-status

Show the status of a repository import

```
gv repo migrate-status [flags]
```

Flags:

- `--name` — Name of the imported repository
- `--owner` — Owner of the imported repository

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv repo read-file

Read a file from a repository

Print a file from the repository.

By default the file is read from the repository's default branch. --ref names
a branch, tag or commit; --ref-type says which of those it is.

```
gv repo read-file <path> [flags]
```

Flags:

- `--ref` — Branch, tag or commit to read from
- `--ref-type` — What --ref is: {branch|tag|commit}

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo read-file README.md
  $ gv repo read-file README.md --ref v0.3.2 --ref-type tag
```

## gv repo view

Show a repository

Display the description, statistics and README of a repository.

Without an argument the repository of the current directory is used.

```
gv repo view [<repository>] [flags]
```

Flags:

- `-b, --branch` — Read the README from this `branch`
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output the repository as JSON
- `-t, --template` — Format the JSON output with a Go `template`
- `-w, --web` — Open the repository in a browser

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv repo view
  $ gv repo view gitverse/rest-api-description
  $ gv repo view --web
```

## gv run

View and manage workflow runs

```
gv run <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv run cancel

Cancel a workflow run

```
gv run cancel <run-id> [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv run download

Download artifacts from a workflow run

Download artifact archives.

Without a run id, artifacts from the whole repository are considered.
--name selects one artifact. Files are zip archives, written into --dir.

```
gv run download [<run-id>] [flags]
```

Flags:

- `--clobber` — Overwrite existing files
- `-D, --dir` — Directory to write files into
- `-n, --name` — Download only the artifact with this name

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv run list

List recent workflow runs

```
gv run list [flags]
```

Flags:

- `-b, --branch` — Filter by branch
- `-e, --event` — Filter by triggering event
- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of runs to list
- `-s, --status` — Filter by status
- `-t, --template` — Format the JSON output with a Go `template`
- `-u, --user` — Filter by user who triggered the run

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv run list --branch main --status failure
```

## gv run rerun

Rerun a workflow run

```
gv run rerun <run-id> [flags]
```

Flags:

- `--job` — Rerun only this job id

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv run rerun 2342661
  $ gv run rerun 2342661 --job 4593881
```

## gv run view

View a workflow run

```
gv run view <run-id> [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv run watch

Watch a run until it finishes

```
gv run watch <run-id> [flags]
```

Flags:

- `--interval` — How often to poll

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv secret

Manage Actions secrets

Manage Actions secrets on a repository, or on an organization with --org.

The API returns names only. Values cannot be read back.

```
gv secret <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv secret delete

Delete a secret

```
gv secret delete <name> [flags]
```

Flags:

- `-o, --org` — Delete an organization secret

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv secret list

List secrets

```
gv secret list [flags]
```

Flags:

- `-L, --limit` — Maximum number of secrets to list
- `-o, --org` — List secrets of this organization

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv secret set

Set a secret

Create or update a secret.

The value is --body, or standard input when --body is omitted. The API takes
the value as a query parameter.

```
gv secret set <name> [flags]
```

Flags:

- `-b, --body` — Value of the secret
- `-o, --org` — Set an organization secret

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv secret set TOKEN --body "$TOKEN"
```

## gv variable

Manage Actions variables

Manage Actions variables on a repository, or on an organization with --org.

The organization flag is on each subcommand, as it is on gh.

```
gv variable <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv variable delete

Delete a variable

```
gv variable delete <name> [flags]
```

Flags:

- `-o, --org` — Delete an organization variable

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv variable get

Get a variable value

```
gv variable get <name> [flags]
```

Flags:

- `-o, --org` — Organization to read from

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv variable list

List variables

```
gv variable list [flags]
```

Flags:

- `-L, --limit` — Maximum number of variables to list
- `-o, --org` — List variables of this organization

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv variable set

Set a variable

Create or update a variable.

The value is --body, or standard input when --body is omitted. This matches
gh variable set.

```
gv variable set <name> [flags]
```

Flags:

- `-b, --body` — Value of the variable
- `-o, --org` — Set an organization variable

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv variable set MYVARIABLE --body "$ENV_VALUE"
```

## gv version

Print the version of gv

```
gv version [flags]
```

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv workflow

View and run workflows

```
gv workflow <command> [flags]
```

Flags:

- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Inherited flags:

- `--hostname` — GitVerse hostname to operate against

## gv workflow list

List workflows

```
gv workflow list [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-L, --limit` — Maximum number of workflows to list
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

## gv workflow run

Run a workflow via workflow_dispatch

Trigger a workflow that declares a workflow_dispatch event.

Inputs are -f key=value pairs. --ref selects the branch; --tag selects a tag
instead. The API has those as two different query parameters.

```
gv workflow run <workflow> [flags]
```

Flags:

- `-f, --raw-field` — Add an input as `key=value`
- `-r, --ref` — Branch to run, or a tag when --tag is set
- `--tag` — Treat --ref as a tag

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

Examples:

```
$ gv workflow run ci.yaml --ref main -f name=scully
```

## gv workflow view

View a workflow

```
gv workflow view <workflow> [flags]
```

Flags:

- `-q, --jq` — Filter the JSON output with a jq `expression`
- `--json` — Output JSON
- `-t, --template` — Format the JSON output with a Go `template`

Inherited flags:

- `--hostname` — GitVerse hostname to operate against
- `-R, --repo` — Select a repository using the `OWNER/REPO` format

