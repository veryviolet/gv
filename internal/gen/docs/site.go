package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// siteCSS is inlined so the published pages need no extra requests, and so the
// site survives a host that only serves files it recognises by extension.
const siteCSS = `
:root { --fg:#1a1a1a; --muted:#666; --bg:#fff; --code-bg:#f5f5f5; --line:#e3e3e3; --link:#2b5eb8; }
@media (prefers-color-scheme: dark) {
  :root { --fg:#e6e6e6; --muted:#9a9a9a; --bg:#151515; --code-bg:#1f1f1f; --line:#333; --link:#79a9f0; }
}
* { box-sizing: border-box; }
body { margin:0; background:var(--bg); color:var(--fg);
       font:16px/1.65 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif; }
.wrap { max-width:52rem; margin:0 auto; padding:2.5rem 1.2rem 5rem; }
header { border-bottom:1px solid var(--line); margin-bottom:2rem; padding-bottom:1rem; }
header nav a { margin-right:1.2rem; }
h1 { font-size:2rem; margin:.2rem 0 .4rem; }
h2 { font-size:1.35rem; margin-top:2.5rem; padding-top:.4rem; border-top:1px solid var(--line); }
h3 { font-size:1.05rem; margin-top:1.8rem; }
a { color:var(--link); text-decoration:none; }
a:hover { text-decoration:underline; }
code { font-family:ui-monospace,SFMono-Regular,Menlo,monospace; font-size:.92em;
       background:var(--code-bg); padding:.12em .35em; border-radius:4px; }
pre { background:var(--code-bg); padding:.9rem 1.1rem; border-radius:8px; overflow-x:auto; }
pre code { background:none; padding:0; }
table { border-collapse:collapse; width:100%; margin:1rem 0; display:block; overflow-x:auto; }
th,td { text-align:left; padding:.45rem .7rem; border-bottom:1px solid var(--line); vertical-align:top; }
th { font-weight:600; }
.muted { color:var(--muted); }
.cmd { margin-bottom:2.5rem; }
.toc { columns:2; column-gap:2rem; padding-left:1.1rem; }
@media (max-width:40rem) { .toc { columns:1; } }
footer { margin-top:4rem; padding-top:1rem; border-top:1px solid var(--line); color:var(--muted); font-size:.9rem; }
`

// siteBaseURL is where the published documentation lives. Canonical links and
// the sitemap need absolute URLs, and relative ones would be wrong for both.
const siteBaseURL = "https://veryviolet.gitverse.site/gv"

// page describes one generated page.
type page struct {
	file        string
	title       string
	description string
	body        string
	lang        string
	alternates  []alt
	// jsonLD is optional structured data for search engines.
	jsonLD string
}

// alt is an hreflang alternate of the same document.
type alt struct {
	lang string
	file string
}

// writePage wraps body in the shared HTML skeleton.
//
// Nobody searches for "gv" — two letters find nothing — so the title and the
// description carry the phrases people actually type: GitVerse, CLI, аналог gh.
func writePage(outDir string, p page) error {
	canonical := siteBaseURL + "/"
	if p.file != "index.html" {
		canonical += p.file
	}

	lang := p.lang
	if lang == "" {
		lang = "ru"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"%s\">\n<meta charset=\"utf-8\">\n", html.EscapeString(lang))
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(p.title))
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<meta name=\"description\" content=\"%s\">\n", html.EscapeString(p.description))
	b.WriteString("<meta name=\"robots\" content=\"index, follow\">\n")
	fmt.Fprintf(&b, "<link rel=\"canonical\" href=\"%s\">\n", html.EscapeString(canonical))
	for _, a := range p.alternates {
		href := siteBaseURL + "/" + a.file
		fmt.Fprintf(&b, "<link rel=\"alternate\" hreflang=\"%s\" href=\"%s\">\n", html.EscapeString(a.lang), html.EscapeString(href))
	}
	fmt.Fprintf(&b, "<link rel=\"alternate\" type=\"text/plain\" href=\"%s/llms.txt\" title=\"llms.txt\">\n", siteBaseURL)

	// Open Graph, so links shared in chats and posts render with a title and
	// a summary instead of a bare URL.
	fmt.Fprintf(&b, "<meta property=\"og:type\" content=\"website\">\n")
	fmt.Fprintf(&b, "<meta property=\"og:title\" content=\"%s\">\n", html.EscapeString(p.title))
	fmt.Fprintf(&b, "<meta property=\"og:description\" content=\"%s\">\n", html.EscapeString(p.description))
	fmt.Fprintf(&b, "<meta property=\"og:url\" content=\"%s\">\n", html.EscapeString(canonical))
	fmt.Fprintf(&b, "<meta property=\"og:locale\" content=\"ru_RU\">\n")
	fmt.Fprintf(&b, "<meta property=\"og:site_name\" content=\"gv — GitVerse CLI\">\n")
	fmt.Fprintf(&b, "<meta name=\"twitter:card\" content=\"summary\">\n")

	if p.jsonLD != "" {
		fmt.Fprintf(&b, "<script type=\"application/ld+json\">%s</script>\n", p.jsonLD)
	}

	fmt.Fprintf(&b, "<style>%s</style>\n", siteCSS)
	b.WriteString("<body>\n<div class=\"wrap\">\n")
	b.WriteString(`<header><nav><a href="./">gv</a><a href="commands.html">Commands</a>` +
		`<a href="commands.ru.html">Команды</a>` +
		`<a href="https://gitverse.ru/veryviolet/gv">Исходники</a>` +
		`<a href="https://gitverse.ru/veryviolet/gv/releases">Релизы</a></nav></header>` + "\n")
	b.WriteString(p.body)
	b.WriteString("\n<footer>gv — консольный клиент GitVerse. Лицензия MIT.</footer>\n")
	b.WriteString("</div>\n")
	return os.WriteFile(filepath.Join(outDir, p.file), []byte(b.String()), 0o644)
}

// softwareJSONLD describes the tool for search engines in machine-readable form.
func softwareJSONLD(version string) string {
	return fmt.Sprintf(`{
  "@context": "https://schema.org",
  "@type": "SoftwareApplication",
  "name": "gv — GitVerse CLI",
  "alternateName": ["gitverse-cli", "GitVerse из командной строки"],
  "applicationCategory": "DeveloperApplication",
  "operatingSystem": "Linux, macOS, Windows",
  "softwareVersion": %q,
  "description": "Консольный клиент GitVerse по образцу gh: репозитории, pull request'ы, задачи, релизы, пакеты и контейнеры.",
  "url": %q,
  "codeRepository": "https://gitverse.ru/veryviolet/gv",
  "sameAs": ["https://github.com/veryviolet/gv", "https://gitverse.ru/veryviolet/gv"],
  "programmingLanguage": "Go",
  "license": "https://opensource.org/licenses/MIT",
  "offers": {"@type": "Offer", "price": "0", "priceCurrency": "RUB"}
}`, strings.TrimPrefix(version, "v"), siteBaseURL+"/")
}

// generateSite renders a static documentation site from the command tree.
func generateSite(root *cobra.Command, outDir, version string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	pages := []page{
		{
			file:  "index.html",
			title: "gv — CLI для GitVerse, аналог gh в командной строке",
			description: "gv — консольный клиент GitVerse по образцу gh: репозитории, pull request'ы, " +
				"задачи, релизы, пакеты и контейнеры из терминала. Установка через apt, dnf и go install.",
			body:   landingPage(version),
			jsonLD: softwareJSONLD(version),
		},
		{
			file:        "commands.html",
			title:       "gv command reference — GitVerse CLI",
			description: "Full English command reference for gv: auth, repo, pr, issue, release, package and api.",
			lang:        "en",
			alternates: []alt{
				{lang: "en", file: "commands.html"},
				{lang: "ru", file: "commands.ru.html"},
			},
			body: mustCommandsPage(root, "en"),
		},
		{
			file:        "commands.ru.html",
			title:       "Справочник команд gv — GitVerse CLI",
			description: "Полный русский справочник команд gv: auth, repo, pr, issue, release, package и api.",
			lang:        "ru",
			alternates: []alt{
				{lang: "ru", file: "commands.ru.html"},
				{lang: "en", file: "commands.html"},
			},
			body: mustCommandsPage(root, "ru"),
		},
	}

	for _, p := range pages {
		if err := writePage(outDir, p); err != nil {
			return err
		}
	}
	if err := writeReference(root, outDir); err != nil {
		return err
	}
	if err := writeLLMsTxt(outDir); err != nil {
		return err
	}
	if err := writeRobots(outDir); err != nil {
		return err
	}
	return writeSitemap(outDir, pages)
}

// writeLLMsTxt is the plain-text index agents fetch before reading HTML.
// https://llmstxt.org puts it at /llms.txt of the site the project publishes.
func writeLLMsTxt(outDir string) error {
	text := `# gv

> Консольный клиент GitVerse, аналог gh. Справка в программе английская и совпадает с английским справочником.

## Справочники

- [Команды на русском](%[1]s/commands.ru.md): полное описание команд, флагов и примеров
- [Commands in English](%[1]s/commands.md): the same reference ` + "`gv <command> --help`" + ` prints
- [Установка](%[1]s/): apt, dnf, apk и go install

## Репозиторий

- [gitverse.ru/veryviolet/gv](https://gitverse.ru/veryviolet/gv)
- [github.com/veryviolet/gv](https://github.com/veryviolet/gv)
`
	body := fmt.Sprintf(text, siteBaseURL)
	return os.WriteFile(filepath.Join(outDir, "llms.txt"), []byte(body), 0o644)
}

// writeRobots points crawlers that start at this project site at the sitemap.
// A host-wide robots.txt would have to live at veryviolet.gitverse.site/robots.txt,
// which this project site does not own.
func writeRobots(outDir string) error {
	text := "User-agent: *\nAllow: /\n\nSitemap: " + siteBaseURL + "/sitemap.xml\n"
	return os.WriteFile(filepath.Join(outDir, "robots.txt"), []byte(text), 0o644)
}

// writeSitemap lists the pages for search engines. The file can be submitted
// to Яндекс.Вебмастер and Google Search Console by hand; robots.txt would have
// to live at the domain root, which a project site does not own.
func writeSitemap(outDir string, pages []page) error {
	today := time.Now().Format("2006-01-02")

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range pages {
		loc := siteBaseURL + "/"
		if p.file != "index.html" {
			loc += p.file
		}
		priority := "0.8"
		if p.file == "index.html" {
			priority = "1.0"
		}
		fmt.Fprintf(&b, "  <url><loc>%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>%s</priority></url>\n",
			html.EscapeString(loc), today, priority)
	}
	for _, extra := range []string{"commands.md", "commands.ru.md", "llms.txt"} {
		fmt.Fprintf(&b, "  <url><loc>%s/%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>0.6</priority></url>\n",
			siteBaseURL, extra, today)
	}
	b.WriteString("</urlset>\n")

	return os.WriteFile(filepath.Join(outDir, "sitemap.xml"), []byte(b.String()), 0o644)
}

func landingPage(version string) string {
	// The install examples name concrete files, so they follow the version
	// the documentation is built for rather than being frozen in the source.
	pkgVersion := strings.TrimPrefix(version, "v")
	if pkgVersion == "" || pkgVersion == "dev" {
		pkgVersion = "0.1.0"
	}

	var b strings.Builder
	b.WriteString(`<h1>gv</h1>
<p class="muted">Консольный клиент <a href="https://gitverse.ru">GitVerse</a>, устроенный по образцу
<a href="https://cli.github.com"><code>gh</code></a>. Репозитории, pull request'ы, задачи и релизы
без ухода из терминала.</p>

<pre><code>gv repo view
gv pr list --state all
gv issue create --title "Падает на старте" --body-file notes.md
gv api /user --jq .login</code></pre>
<p>Полный справочник: <a href="commands.ru.html">на русском</a> и <a href="commands.html">на английском</a>.
В терминале <code>gv &lt;команда&gt; --help</code> печатает английский текст — тот же, что в английском справочнике.</p>

<h2>Установка</h2>

<h3>Через Go</h3>
<p>Работает без токена и без дополнительных настроек:</p>
<pre><code>go install gitverse.ru/veryviolet/gv/cmd/gv@latest</code></pre>

<h3>apt</h3>
<p>GitVerse держит родной реестр deb-пакетов и <strong>сам подписывает метаданные</strong>,
поэтому <code>apt</code> проверяет подпись обычным образом, без <code>trusted=yes</code>.
Ключ отдаётся анонимно.</p>
<pre><code>sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://gitverse.ru/api/packages/veryviolet/debian/repository.key -o /etc/apt/keyrings/gitverse-veryviolet.asc
echo 'deb [signed-by=/etc/apt/keyrings/gitverse-veryviolet.asc] https://gitverse.ru/api/packages/veryviolet/debian stable main' | sudo tee /etc/apt/sources.list.d/gitverse-veryviolet.list
sudo apt update &amp;&amp; sudo apt install gitverse-cli</code></pre>

<h3>dnf</h3>
<p>Файл <code>.repo</code> генерирует сам сервер, <code>gpgcheck</code> в нём включён.</p>
<pre><code>sudo dnf config-manager --add-repo https://gitverse.ru/api/packages/veryviolet/rpm/gv.repo
sudo dnf install gitverse-cli</code></pre>

<p class="muted"><strong>Пакет называется <code>gitverse-cli</code>, команда — <code>gv</code>.</strong>
Имя <code>gv</code> в Debian и Ubuntu занято просмотрщиком PostScript (GNU gv), причём с
epoch <code>1:</code>, из-за которого его версия всегда старше нашей. Оба пакета владеют
<code>/usr/bin/gv</code>, поэтому у нашего объявлен <code>Conflicts: gv</code>.</p>

<h3>Пакеты файлом</h3>
<p>Готовые <code>deb</code>, <code>rpm</code> и <code>apk</code> под amd64 и arm64 лежат в
<a href="https://gitverse.ru/veryviolet/gv/releases">релизах</a>. В пакет входят бинарник,
man-страницы и автодополнения для bash, zsh и fish.</p>
`)
	fmt.Fprintf(&b, `<pre><code># Debian, Ubuntu, Astra
gunzip -c gitverse-cli_%[1]s-1_amd64.deb.gz &gt; gv.deb &amp;&amp; sudo dpkg -i gv.deb

# Fedora, RHEL, Alma, Rocky, РЕД ОС
gunzip -c gitverse-cli-%[1]s-1.x86_64.rpm.gz &gt; gv.rpm &amp;&amp; sudo rpm -i gv.rpm

# Alpine
sudo apk add --allow-untrusted gitverse-cli_%[1]s-r1_x86_64.apk</code></pre>
`, html.EscapeString(pkgVersion))
	b.WriteString(`

<h2>Авторизация</h2>
<p><code>gv auth login</code> открывает браузер. На странице входа GitVerse используется GigaID.
Device flow платформа не даёт, поэтому это Authorization Code с PKCE.
Публичный client id приложения <code>gv</code> вшит в программу, секрет клиента не передаётся.
Redirect приложения ровно <code>http://127.0.0.1:53682/callback</code>.</p>
<pre><code>gv auth login</code></pre>
<p>В CI токен читается из файла: <code>gv auth login --with-token &lt; token.txt</code>.
Создать его можно на странице <a href="https://gitverse.ru/settings/tokens">настроек</a>.</p>
<p>Токен хранится в <code>~/.config/gv/hosts.yml</code> с правами <code>0600</code>. Переменные
<code>GV_TOKEN</code> и <code>GITVERSE_TOKEN</code> имеют приоритет над файлом и на диск не пишутся.
Чтобы <code>git</code> ходил по HTTPS с тем же токеном — <code>gv auth setup-git</code>.</p>
<p class="muted">API GitVerse требует токен для всех эндпоинтов, включая чтение публичных
репозиториев: анонимных запросов не бывает.</p>

<h2>Машинный вывод</h2>
<p>У всех списковых команд есть <code>--json</code>, <code>--jq</code> и <code>--template</code>.
В терминале вывод табличный и цветной, в пайпе — TSV без цветов.</p>
<pre><code>gv pr list --json --jq '.[] | "\(.number) \(.title)"'
gv repo list --template '{{range .}}{{tablerow .full_name .visibility}}{{end}}{{tablerender}}'</code></pre>

<h2>Чего нет</h2>
<p>Это ограничения API платформы, а не пробелы клиента:</p>
<table>
<tr><th>Аналог в <code>gh</code></th><th>Почему нет</th></tr>
<tr><td><code>gh pr merge</code></td><td>В API есть только проверка «смержен ли»; эндпоинта на слияние нет</td></tr>
<tr><td><code>gh pr ready</code></td><td>У обновления pull request нет поля «черновик»</td></tr>
<tr><td><code>gh label delete</code></td><td>Метку можно создать и изменить, удалить нельзя</td></tr>
<tr><td><code>gh search repos</code></td><td>Из поиска доступен только поиск пользователей</td></tr>
</table>
`)
	if version != "" && version != "dev" {
		fmt.Fprintf(&b, "\n<p class=\"muted\">Документация собрана для версии <code>%s</code>.</p>\n",
			html.EscapeString(version))
	}
	return b.String()
}

// commandsPage renders the whole command tree: usage, flags and examples.
func mustCommandsPage(root *cobra.Command, lang string) string {
	page, err := commandsPage(root, lang)
	if err != nil {
		panic(err)
	}
	return page
}

func commandsPage(root *cobra.Command, lang string) (string, error) {
	var cmds []*cobra.Command
	var collect func(*cobra.Command)
	collect = func(c *cobra.Command) {
		if c.Hidden || c.Name() == "help" || c.Name() == "completion" {
			return
		}
		cmds = append(cmds, c)
		for _, sub := range c.Commands() {
			collect(sub)
		}
	}
	collect(root)

	var b strings.Builder
	if lang == "ru" {
		b.WriteString("<h1>Справочник команд</h1>\n")
		b.WriteString("<p>Тот же справочник на английском — <a href=\"commands.html\">Commands</a>. В терминале <code>gv &lt;команда&gt; --help</code> печатает английский текст.</p>\n")
	} else {
		b.WriteString("<h1>Command reference</h1>\n")
		b.WriteString("<p>The same reference in Russian is <a href=\"commands.ru.html\">Команды</a>. <code>gv &lt;command&gt; --help</code> prints this English text.</p>\n")
	}
	b.WriteString("<ul class=\"toc\">\n")
	for _, c := range cmds[1:] {
		path := c.CommandPath()
		fmt.Fprintf(&b, "<li><a href=\"#%s\"><code>%s</code></a></li>\n", anchor(path), html.EscapeString(path))
	}
	b.WriteString("</ul>\n")

	var missing []string
	for _, c := range cmds {
		section, miss := commandSection(c, lang)
		missing = append(missing, miss...)
		b.WriteString(section)
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("missing %s help text:\n%s", lang, strings.Join(missing, "\n"))
	}
	return b.String(), nil
}

func commandSection(c *cobra.Command, lang string) (string, []string) {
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
	fmt.Fprintf(&b, "\n<div class=\"cmd\" id=\"%s\">\n", anchor(path))
	fmt.Fprintf(&b, "<h2><code>%s</code></h2>\n", html.EscapeString(path))
	if short != "" {
		fmt.Fprintf(&b, "<p>%s</p>\n", html.EscapeString(short))
	}
	if long != "" && long != short {
		fmt.Fprintf(&b, "<p>%s</p>\n", paragraphs(long))
	}
	fmt.Fprintf(&b, "<pre><code>%s</code></pre>\n", html.EscapeString(c.UseLine()))

	flags, m := flagRows(c.NonInheritedFlags(), lang, path)
	miss = append(miss, m...)
	if flags != "" {
		if lang == "ru" {
			b.WriteString("<h3>Флаги</h3>\n<table>\n<tr><th>Флаг</th><th>Описание</th></tr>\n")
		} else {
			b.WriteString("<h3>Flags</h3>\n<table>\n<tr><th>Flag</th><th>Description</th></tr>\n")
		}
		b.WriteString(flags)
		b.WriteString("</table>\n")
	}
	if example != "" {
		if lang == "ru" {
			b.WriteString("<h3>Примеры</h3>\n")
		} else {
			b.WriteString("<h3>Examples</h3>\n")
		}
		fmt.Fprintf(&b, "<pre><code>%s</code></pre>\n", html.EscapeString(example))
	}
	b.WriteString("</div>\n")
	return b.String(), miss
}

func flagRows(fs *pflag.FlagSet, lang, path string) (string, []string) {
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
		if varname, _ := pflag.UnquoteUsage(f); varname != "" && f.Value.Type() != "bool" {
			name += " &lt;" + html.EscapeString(varname) + "&gt;"
		}
		usage := f.Usage
		if lang == "ru" {
			tr, ok := ruFlag[f.Usage]
			if !ok {
				miss = append(miss, path+" flag "+f.Name+": "+f.Usage)
			} else {
				usage = tr
			}
		} else {
			_, usage = pflag.UnquoteUsage(f)
		}
		fmt.Fprintf(&b, "<tr><td><code>%s</code></td><td>%s</td></tr>\n", name, html.EscapeString(usage))
	})
	return b.String(), miss
}

// paragraphs turns blank-line-separated text into HTML paragraphs.
func paragraphs(s string) string {
	blocks := strings.Split(s, "\n\n")
	for i, block := range blocks {
		blocks[i] = html.EscapeString(strings.TrimSpace(block))
	}
	return strings.Join(blocks, "</p>\n<p>")
}

func anchor(commandPath string) string {
	return strings.ReplaceAll(commandPath, " ", "-")
}
