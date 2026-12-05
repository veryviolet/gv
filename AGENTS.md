# gv

gv is the GitVerse command-line client. Help printed by the binary is English.

Public copies, for an agent that has not cloned the repo:

- <https://veryviolet.gitverse.site/gv/llms.html>
- English reference: <https://veryviolet.gitverse.site/gv/commands.html>
- Russian reference: <https://veryviolet.gitverse.site/gv/commands.ru.html>

In this checkout, the same text is:

- English, same as `gv <command> --help`: [docs/commands.md](docs/commands.md)
- Russian: [docs/commands.ru.md](docs/commands.ru.md)

Live help, when a checkout can run the binary:

```
gv help
gv <command> --help
```

Repository commands take `-R OWNER/REPO`. Without it, gv uses the git remote of the current directory, in the order upstream, gitverse, origin.
