package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// writeReference writes the full command reference in both languages.
// Agents read the English file, or run `gv <command> --help`, which prints
// the same English text. The Russian file is the same reference for people.
func writeReference(root *cobra.Command, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	cmds := commandTree(root)
	en, err := renderReference(cmds, "en")
	if err != nil {
		return err
	}
	ru, err := renderReference(cmds, "ru")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "commands.md"), []byte(en), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "commands.ru.md"), []byte(ru), 0o644)
}

func commandTree(root *cobra.Command) []*cobra.Command {
	var cmds []*cobra.Command
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Name() == "help" || c.Name() == "completion" {
			return
		}
		cmds = append(cmds, c)
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
	return cmds
}

func renderReference(cmds []*cobra.Command, lang string) (string, error) {
	var b strings.Builder
	if lang == "ru" {
		b.WriteString("# Справочник команд gv\n\n")
		b.WriteString("Полное описание каждой команды, флагов и примеров. ")
		b.WriteString("Тот же текст на английском — в [commands.md](commands.md). ")
		b.WriteString("В терминале справка на английском: `gv <команда> --help`.\n\n")
	} else {
		b.WriteString("# gv command reference\n\n")
		b.WriteString("Full description of every command, flag and example. ")
		b.WriteString("This is the same text `gv <command> --help` prints. ")
		b.WriteString("Russian: [commands.ru.md](commands.ru.md).\n\n")
	}
	b.WriteString("## Contents\n\n")
	for _, c := range cmds {
		if c.Name() == "gv" && c.CommandPath() == "gv" {
			continue
		}
		path := c.CommandPath()
		fmt.Fprintf(&b, "- [%s](#%s)\n", path, anchor(path))
	}
	b.WriteString("\n")
	var missing []string
	for _, c := range cmds {
		section, miss := commandMarkdown(c, lang)
		missing = append(missing, miss...)
		b.WriteString(section)
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("missing %s help text:\n%s", lang, strings.Join(missing, "\n"))
	}
	return b.String(), nil
}

func commandMarkdown(c *cobra.Command, lang string) (string, []string) {
	path := c.CommandPath()
	var miss []string
	short := c.Short
	long := strings.TrimSpace(c.Long)
	example := strings.TrimSpace(c.Example)
	if lang == "ru" {
		var ok bool
		short, ok = ruShort[path]
		if !ok || short == "" {
			miss = append(miss, path+" short")
		}
		if strings.TrimSpace(c.Long) != "" {
			long, ok = ruLong[path]
			if !ok || strings.TrimSpace(long) == "" {
				miss = append(miss, path+" long")
			}
		}
		if strings.TrimSpace(c.Example) != "" {
			example, ok = ruExample[path]
			if !ok || strings.TrimSpace(example) == "" {
				miss = append(miss, path+" example")
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", path)
	if c.Hidden {
		if lang == "ru" {
			b.WriteString("Скрытая команда: в общем списке `gv` её нет.\n\n")
		} else {
			b.WriteString("Hidden command: `gv` does not list it.\n\n")
		}
	}
	if short != "" {
		fmt.Fprintf(&b, "%s\n\n", short)
	}
	if long != "" && long != short {
		b.WriteString(long)
		b.WriteString("\n\n")
	}
	fmt.Fprintf(&b, "```\n%s\n```\n\n", c.UseLine())
	if rows, m := flagMarkdown(c, lang, false); rows != "" {
		if lang == "ru" {
			b.WriteString("Флаги:\n\n")
		} else {
			b.WriteString("Flags:\n\n")
		}
		b.WriteString(rows)
		miss = append(miss, m...)
	}
	if rows, m := flagMarkdown(c, lang, true); rows != "" {
		if lang == "ru" {
			b.WriteString("Общие флаги:\n\n")
		} else {
			b.WriteString("Inherited flags:\n\n")
		}
		b.WriteString(rows)
		miss = append(miss, m...)
	}
	if example != "" {
		if lang == "ru" {
			b.WriteString("Примеры:\n\n```\n")
		} else {
			b.WriteString("Examples:\n\n```\n")
		}
		b.WriteString(example)
		b.WriteString("\n```\n\n")
	}
	return b.String(), miss
}

func flagMarkdown(c *cobra.Command, lang string, inherited bool) (string, []string) {
	var fs *pflag.FlagSet
	if inherited {
		fs = c.InheritedFlags()
	} else {
		fs = c.NonInheritedFlags()
	}
	var b strings.Builder
	var miss []string
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		name := "--" + f.Name
		if f.Shorthand != "" {
			name = "-" + f.Shorthand + ", " + name
		}
		usage := f.Usage
		if lang == "ru" {
			tr, ok := ruFlag[f.Usage]
			if !ok {
				miss = append(miss, c.CommandPath()+" flag "+f.Name+": "+f.Usage)
			} else {
				usage = tr
			}
		}
		fmt.Fprintf(&b, "- `%s` — %s\n", name, usage)
	})
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	return b.String(), miss
}
