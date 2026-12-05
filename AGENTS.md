# gv

gv is the GitVerse command-line client. Help printed by the binary is English.

Read the full reference before guessing a flag or a subcommand:

- English, same text as `gv <command> --help`: [docs/commands.md](docs/commands.md)
- Russian: [docs/commands.ru.md](docs/commands.ru.md)

Live help, when a checkout can run the binary:

```
gv help
gv <command> --help
```

Repository commands take `-R OWNER/REPO`. Without it, gv uses the git remote of the current directory, in the order upstream, gitverse, origin.
