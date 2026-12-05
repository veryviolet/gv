# Справочник команд gv

Полное описание каждой команды, флагов и примеров. Тот же текст на английском — в [commands.md](commands.md). В терминале справка на английском: `gv <команда> --help`.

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

GitVerse из командной строки

Репозитории, запросы на слияние и задачи GitVerse, не выходя из терминала.

```
gv <command> <subcommand> [flags]
```

Флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-v, --version` — Показать версию gv

Примеры:

```
$ gv repo view veryviolet/gv
  $ gv pr list
  $ gv issue create --title "Bug" --body "..."
  $ gv api /user
```

## gv api

Авторизованный запрос к API GitVerse

Авторизованный HTTP-запрос к API GitVerse.

Путь вида "/user" или "repos/{owner}/{repo}/pulls". Полный URL тоже подходит. Подстановки {owner}, {repo} и {hostname} берутся из репозитория в текущем каталоге.

По умолчанию метод GET, а если переданы параметры — POST. Для GET и HEAD параметры идут в query, для остальных методов — JSON-телом.

--paginate забирает все страницы коллекции и склеивает массивы в один JSON-массив.

```
gv api <endpoint> [flags]
```

Флаги:

- `-F, --field` — Типизированный параметр в виде ключ=значение
- `-H, --header` — Заголовок HTTP-запроса в виде ключ:значение
- `-i, --include` — Включить строку статуса HTTP и заголовки ответа
- `--input` — Отправить содержимое файла телом ("-" — стандартный ввод)
- `-q, --jq` — Отфильтровать JSON-ответ выражением jq
- `--limit` — Остановиться после n элементов при пагинации
- `-X, --method` — HTTP-метод запроса
- `--paginate` — Забрать все страницы коллекции
- `-f, --raw-field` — Строковый параметр в виде ключ=значение
- `--silent` — Не печатать тело ответа
- `-t, --template` — Отформатировать JSON-ответ шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
# текущий пользователь
  $ gv api /user

  # запросы на слияние текущего репозитория
  $ gv api repos/{owner}/{repo}/pulls

  # все видимые репозитории, плоским списком имён
  $ gv api /user/repos --paginate --jq '.[].full_name'

  # создать задачу
  $ gv api repos/{owner}/{repo}/issues -f title='Bug' -f body='Steps...'

  # закрыть запрос на слияние
  $ gv api -X PATCH repos/{owner}/{repo}/pulls/12 -f state=closed
```

## gv auth

Вход в GitVerse

Учётные данные, которыми пользуется gv.

Вход через браузер сохраняет access-токен и refresh-токен. Личный токен выпускается в веб-интерфейсе. Файл `$GV_CONFIG_DIR/hosts.yml` хранится с правами 0600. Переменные GV_TOKEN и GITVERSE_TOKEN важнее файла и на диск не записываются.

```
gv auth <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv auth docker-login

Войти в реестр контейнеров GitVerse

Авторизовать docker или podman в реестре контейнеров GitVerse токеном, который уже есть у gv.

Реестр на том же хосте, что и репозитории, поэтому образы называются `<хост>/<владелец>/<образ>`. Токен передаётся движку через стандартный ввод и не попадает ни в список процессов, ни в историю оболочки.

```
gv auth docker-login [flags]
```

Флаги:

- `--engine` — Движок контейнеров: {docker|podman|nerdctl}
- `-h, --hostname` — Хост GitVerse, в чей реестр войти
- `--verify` — Проверить токен в реестре перед входом

Примеры:

```
$ gv auth docker-login
  $ gv auth docker-login --engine podman
```

## gv auth git-credential

Скрытая команда: в общем списке `gv` её нет.

Протокол credential helper для git

```
gv auth git-credential [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv auth login

Войти через браузер или сохранить личный токен

Вход через браузер или запись личного токена.

Браузерный вход — Authorization Code с PKCE. На странице GitVerse пользователь входит через GigaID. Device flow платформа не даёт. Публичный client id приложения gv вшит в программу. Redirect ровно http://127.0.0.1:53682/callback.

У публичного клиента нет секрета. --client-id и GV_OAUTH_CLIENT_ID подменяют вшитый id. --client-secret нужен только конфиденциальному приложению.

Access-токен живёт час. gv обновляет его сам по refresh-токену. Refresh-токен живёт 30 дней и при каждом обновлении меняется. Повторный вход нужен, только если 30 дней не было ни одной команды gv.

--with-token читает личный токен из стандартного ввода. Это путь для CI. Токен создаётся на https://gitverse.ru/settings/tokens.

```
gv auth login [flags]
```

Флаги:

- `--client-id` — Client id публичного OAuth-приложения вместо вшитого
- `--client-secret` — Секрет OAuth-клиента, только для конфиденциального приложения
- `-p, --git-protocol` — Протокол для git: {https|ssh}
- `-h, --hostname` — Хост GitVerse, на котором войти
- `--scopes` — Области доступа через пробел
- `--skip-verify` — Сохранить токен, не проверяя его через API
- `--with-token` — Прочитать токен из стандартного ввода

Примеры:

```
# открыть браузер и войти через GigaID
  $ gv auth login

  # прочитать личный токен из файла
  $ gv auth login --with-token < token.txt
```

## gv auth logout

Удалить сохранённые учётные данные хоста

Забыть токен, записанный для хоста GitVerse.

Токены из GV_TOKEN и GITVERSE_TOKEN gv не хранит и этой командой не удаляет. Их снимают, убирая переменную окружения.

```
gv auth logout [flags]
```

Флаги:

- `-h, --hostname` — Хост, из которого выйти

## gv auth setup-git

Настроить git на сохранённый токен

Записать gv как credential helper git для хоста GitVerse.

После этого `git clone`, `git fetch` и `git push` по HTTPS берут токен, который хранит gv. Отдельная настройка git не нужна.

```
gv auth setup-git [flags]
```

Флаги:

- `-h, --hostname` — Хост, который настроить

## gv auth status

Показать состояние входа

Для каких хостов есть учётные данные, откуда они взяты и принимает ли их ещё API.

```
gv auth status [flags]
```

Флаги:

- `-h, --hostname` — Проверить один хост
- `-t, --show-token` — Показать токен в выводе
- `--skip-verify` — Не обращаться к API

## gv auth token

Напечатать токен, которым воспользуется gv

Напечатать токен, который gv выберет для хоста.

Удобно передавать другим программам, например `curl -H "Authorization: Bearer $(gv auth token)"`.

```
gv auth token [flags]
```

Флаги:

- `-h, --hostname` — Хост, чей токен показать

## gv group

Группы репозиториев организации

Группы репозиториев GitVerse.

Группа принадлежит организации и может содержать репозитории и вложенные группы. Первый аргумент каждой команды — логин организации.

```
gv group <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group create

Создать группу репозиториев

```
gv group create <org> <name> [flags]
```

Флаги:

- `-d, --description` — Описание
- `--display-name` — Имя, которое видно в интерфейсе
- `--parent` — Id родительской группы
- `--private` — Сделать группу приватной

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv group create acme platform --display-name "Platform"
  $ gv group create acme api --parent 12 --private
```

## gv group delete

Удалить группу репозиториев

```
gv group delete <org> <id> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group edit

Изменить группу репозиториев

```
gv group edit <org> <id> [flags]
```

Флаги:

- `-d, --description` — Новое описание
- `--display-name` — Новое отображаемое имя
- `--name` — Новое имя в адресе
- `--parent` — Новый id родительской группы
- `--private` — Видимость; --private=false делает группу публичной

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group grant

Кто имеет доступ к группе репозиториев

```
gv group grant <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group grant add

Выдать пользователю или команде доступ к группе

```
gv group grant add <org> <group-id> [flags]
```

Флаги:

- `--access` — Режим доступа: {read|write|admin}
- `--subject-id` — Числовой id пользователя или команды
- `--subject-type` — user или team

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv group grant add acme 12 --subject-type user --subject-id 34 --access write
```

## gv group grant delete

Снять доступ

```
gv group grant delete <org> <group-id> <grant-id> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group grant list

Список доступов группы

```
gv group grant list <org> <group-id> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group invitation

Приглашения в группы репозиториев

Приглашения в группы репозиториев.

list без --group показывает приглашения, адресованные вам. list --group показывает приглашения, которые отправила группа. accept и decline отвечают на приглашение, адресованное вам. cancel отзывает приглашение, которое отправила группа.

```
gv group invitation <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group invitation accept

Принять приглашение в группу

```
gv group invitation accept <org> <invitation-id> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group invitation cancel

Отозвать отправленное приглашение

```
gv group invitation cancel <org> <group-id> <invitation-id> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group invitation decline

Отклонить приглашение в группу

```
gv group invitation decline <org> <invitation-id> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group invitation list

Список приглашений в группы

```
gv group invitation list <org> [flags]
```

Флаги:

- `--group` — Исходящие приглашения группы с этим id

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group tree

Один уровень дерева групп репозиториев

```
gv group tree <org> [flags]
```

Флаги:

- `--parent` — Дочерние группы этого id

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv group view

Показать группу репозиториев

```
gv group view <org> [<id>] [flags]
```

Флаги:

- `--path` — Путь группы, например platform/api

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv issue

Задачи

Список, просмотр, создание и закрытие задач.

GitVerse отдаёт задачи и запросы на слияние одним эндпоинтом. gv убирает запросы на слияние из списка задач, пока не передан --include-prs.

```
gv issue <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv issue attach

Прикрепить файлы к задаче

```
gv issue attach <number> [<file>...] [flags]
```

Флаги:

- `--delete` — Удалить вложение с этим id

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue attach 12 screenshot.png
  $ gv issue attach 12 --delete 34
```

## gv issue close

Закрыть задачу

```
gv issue close <number> [flags]
```

Флаги:

- `-c, --comment` — Комментарий при закрытии

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue close 12 --comment "Fixed in 1.4.1"
```

## gv issue comment

Комментарий к задаче или запросу на слияние

Добавить комментарий.

Один и тот же эндпоинт обслуживает задачи и запросы на слияние, поэтому команда годится для обоих.

```
gv issue comment <number> [flags]
```

Флаги:

- `-b, --body` — Текст комментария
- `-F, --body-file` — Прочитать комментарий из файла ("-" — стандартный ввод)

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue comment 12 --body "Reproduced on 1.4.0"
  $ git log -1 | gv issue comment 12 --body-file -
```

## gv issue create

Открыть задачу

Создать задачу.

Заголовок обязателен, редактор gv не открывает. Длинный текст читается через --body-file - из стандартного ввода.

```
gv issue create [flags]
```

Флаги:

- `-a, --assignee` — Назначить исполнителей задачи
- `-b, --body` — Текст задачи
- `-F, --body-file` — Прочитать текст из файла ("-" — стандартный ввод)
- `--due-date` — Срок в формате YYYY-MM-DD
- `-l, --label` — Добавить задаче метки
- `-m, --milestone` — Название этапа
- `-t, --title` — Заголовок задачи
- `--type` — Код типа задачи из gv issue types
- `-w, --web` — Открыть форму новой задачи в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue create --title "Crash on startup" --body "Steps: ..."
  $ gv issue create -t "Docs" -F notes.md --label docs --assignee veryviolet
```

## gv issue delete

Удалить задачу

Удалить задачу. Это нельзя отменить.

В интерактиве нужно заново ввести номер задачи. В скриптах подтверждение снимает --yes.

```
gv issue delete <number> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue delete 12 --yes
```

## gv issue develop

Ветки и запросы на слияние, связанные с задачей

```
gv issue develop <number> [flags]
```

Флаги:

- `-b, --branch` — Привязать эту ветку
- `-l, --list` — Показать связанные ветки и запросы на слияние
- `--pull` — Привязать запрос на слияние с этим номером
- `--remove-branch` — Отвязать эту ветку
- `--remove-pull` — Отвязать запрос на слияние с этим номером

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue develop 12 --list
  $ gv issue develop 12 --branch feature
  $ gv issue develop 12 --pull 4
  $ gv issue develop 12 --remove-branch feature
```

## gv issue edit

Изменить задачу

Изменить заголовок, текст, метки или исполнителей задачи.

Уходят только переданные флаги. --label и --assignee заменяют списки целиком, а не дополняют их: API принимает списки, а не дельты.

```
gv issue edit <number> [flags]
```

Флаги:

- `-a, --assignee` — Заменить исполнителей этими логинами
- `-b, --body` — Новый текст
- `-F, --body-file` — Прочитать новый текст из файла ("-" — стандартный ввод)
- `--due-date` — Новый срок в формате YYYY-MM-DD
- `-l, --label` — Заменить метки этими именами
- `-m, --milestone` — Название этапа
- `-t, --title` — Новый заголовок

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue edit 12 --title "Clearer title"
  $ gv issue edit 12 --label bug --label regression
```

## gv issue list

Список задач

```
gv issue list [flags]
```

Флаги:

- `-a, --assignee` — Фильтр по логину исполнителя
- `--author` — Фильтр по логину автора
- `--include-prs` — Включить в список запросы на слияние
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести задачи как JSON
- `-l, --label` — Фильтр по меткам
- `-L, --limit` — Сколько задач показать
- `--mention` — Фильтр по упомянутому логину
- `--milestone` — Фильтр по этапу
- `-S, --search` — Искать задачи запросом
- `-s, --state` — Фильтр по состоянию: {open|closed|all}
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-w, --web` — Открыть список задач в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue list
  $ gv issue list --state all --label bug --limit 100
  $ gv issue list --assignee veryviolet --json --jq '.[].title'
```

## gv issue reopen

Открыть закрытую задачу снова

```
gv issue reopen <number> [flags]
```

Флаги:

- `-c, --comment` — Комментарий при повторном открытии

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue reopen 12
```

## gv issue sub

Подзадачи

```
gv issue sub <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv issue sub add

Привязать подзадачу

```
gv issue sub add <parent> <child> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv issue sub list

Список подзадач

```
gv issue sub list <number> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv issue sub remove

Отвязать подзадачу

```
gv issue sub remove <parent> <child> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv issue types

Типы задач организации

```
gv issue types <org> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv issue view

Показать задачу

```
gv issue view <number> [flags]
```

Флаги:

- `-c, --comments` — Показать комментарии
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести задачу как JSON
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-w, --web` — Открыть задачу в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv issue view 12
  $ gv issue view 12 --comments
```

## gv label

Метки

Список, создание и правка меток репозитория.

В API GitVerse нет удаления метки, поэтому команды label delete нет.

```
gv label <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv label create

Создать метку

Создать метку.

Цвет — шесть шестнадцатеричных цифр. Если цвет не задан, он берётся из фиксированной палитры, как в gh. --force обновляет цвет и описание уже существующей метки.

```
gv label create <name> [flags]
```

Флаги:

- `-c, --color` — Цвет метки, шестнадцатеричный
- `-d, --description` — Описание метки
- `--exclusive` — Эксклюзивная метка; имя должно быть область/значение
- `-f, --force` — Обновить метку, если она уже есть

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv label create bug --description "Something isn't working" --color E99695
  $ gv label create bug --force --color B60205
```

## gv label edit

Изменить метку

```
gv label edit <name> [flags]
```

Флаги:

- `-c, --color` — Новый цвет, шестнадцатеричный
- `-d, --description` — Новое описание
- `--exclusive` — Эксклюзивная ли метка (область/значение)
- `-n, --name` — Новое имя

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv label edit bug --color B60205
  $ gv label edit bug --name defect
```

## gv label list

Список меток репозитория

```
gv label list [flags]
```

Флаги:

- `--archived` — Включить архивные метки
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько меток показать
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv milestone

Этапы

```
gv milestone <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv milestone close

Закрыть этап

```
gv milestone close <title> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv milestone create

Создать этап

```
gv milestone create <title> [flags]
```

Флаги:

- `-d, --description` — Описание
- `--due` — Срок в том виде, как его понимает API

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv milestone create "v0.4" --description "Next release" --due 2026-12-31
```

## gv milestone delete

Удалить этап

```
gv milestone delete <title> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение в скриптах

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv milestone edit

Изменить этап

```
gv milestone edit <title> [flags]
```

Флаги:

- `-d, --description` — Новое описание
- `--due` — Новый срок
- `-t, --title` — Новый заголовок

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv milestone list

Список этапов

```
gv milestone list [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько этапов показать
- `-s, --state` — Фильтр по состоянию: {open|closed|all}
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv milestone view

Показать этап

```
gv milestone view <title> [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv org

Организации

```
gv org <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv org list

Организации текущего пользователя

```
gv org list [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько организаций показать
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv org list
```

## gv package

Пакеты и образы контейнеров

Пакеты, опубликованные на GitVerse.

Образы контейнеров лежат в реестре на том же хосте, что и репозитории: образ называется `gitverse.ru/<владелец>/<образ>`, а `docker login gitverse.ru` берёт тот же токен, что и gv. См. `gv auth docker-login`.

REST API умеет обращаться только к пакету с уже известным именем, поэтому `gv package list` читает каталог реестра.

```
gv package <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv package delete

Удалить пакет или одну его версию

Удалить пакет целиком или одну версию через --version.

Это нельзя отменить: образ, удалённый из реестра, пропадает, и pull этого тега начнёт завершаться ошибкой.

```
gv package delete [<owner>/]<package> [flags]
```

Флаги:

- `--org` — Владелец — организация
- `--type` — Тип пакета: {container|generic|debian|rpm|maven|npm|pypi|helm|nuget|go}
- `--version` — Удалить только версию с этим id
- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv package delete gv --version 42
  $ gv package delete veryviolet/gv --yes
```

## gv package list

Образы контейнеров владельца

Репозитории реестра, принадлежащие владельцу.

REST API не умеет перечислять пакеты, поэтому команда читает каталог реестра. Каталог общий для платформы и отсортирован по имени: gv начинает с префикса владельца, а не с начала каталога.

```
gv package list [<owner>] [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести пакеты как JSON
- `-L, --limit` — Сколько пакетов показать
- `--tags` — Также запросить теги каждого образа
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv package list
  $ gv package list veryviolet --tags
```

## gv package push

Опубликовать пакеты в реестры GitVerse

Загрузить .deb, .rpm или произвольный файл в реестры пакетов.

Метаданные репозитория подписывает сам реестр, поэтому клиенты проверяют пакеты опубликованным ключом. Тип угадывается по расширению и задаётся явно через --kind.

Файлы неизменяемы: повторная публикация того же имени, версии и архитектуры не проходит, пока существующую версию не удалят.

```
gv package push <file>... [flags]
```

Флаги:

- `--component` — Компонент Debian
- `--distribution` — Дистрибутив Debian
- `--group` — Группа RPM; пустое значение публикует в общий репозиторий владельца
- `--kind` — Реестр: {deb|rpm|generic} (если не задан, угадывается по расширению)
- `--name` — Имя универсального пакета
- `--owner` — Публиковать от имени этого владельца, а не текущего пользователя
- `--version` — Версия универсального пакета

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv package push dist/gv_0.2.0-1_amd64.deb
  $ gv package push dist/*.rpm --group gv
  $ gv package push notes.txt --kind generic --name gv --version 0.2.0
```

## gv package versions

Версии пакета

Опубликованные версии одного пакета.

У образа контейнера имя версии — это тег. --org нужен, когда пакет принадлежит организации: у пользователей и организаций разные пути API, и по одному имени gv их не различает.

```
gv package versions [<owner>/]<package> [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести версии как JSON
- `-L, --limit` — Сколько версий показать
- `--org` — Владелец — организация
- `-t, --template` — Отформатировать JSON шаблоном Go
- `--type` — Тип пакета: {container|generic|debian|rpm|maven|npm|pypi|helm|nuget|go}

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

Примеры:

```
$ gv package versions gv
  $ gv package versions veryviolet/gv
  $ gv package versions myorg/service --org
```

## gv pr

Запросы на слияние

Список, просмотр и создание запросов на слияние.

Команды принимают номер запроса. Внутри git-каталога запрос для текущей ветки находится сам.

В API GitVerse нет слияния запроса, поэтому команды pr merge нет. Слияние делается в веб-интерфейсе. Ревью — это pr review. Перевести черновик в готовый запрос API тоже не умеет: в обновлении нет такого поля.

```
gv pr <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv pr checkout

Перейти на ветку запроса на слияние

Забрать голову запроса на слияние и переключиться на неё.

Сначала gv пробует серверный ref pull/<номер>/head. Не всякая установка GitVerse публикует такие ref, тогда голова забирается прямо из форка.

```
gv pr checkout <number> [flags]
```

Флаги:

- `-b, --branch` — Имя локальной ветки

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr checkout 42
  $ gv pr checkout 42 --branch review-42
```

## gv pr checks

Проверки CI запроса на слияние

```
gv pr checks [<number>] [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv pr close

Закрыть запрос на слияние

```
gv pr close [<number>] [flags]
```

Флаги:

- `-c, --comment` — Комментарий при закрытии

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr close 42 --comment "Superseded by #45"
```

## gv pr comment

Комментарий к запросу на слияние

```
gv pr comment [<number>] [flags]
```

Флаги:

- `-b, --body` — Текст комментария
- `-F, --body-file` — Прочитать текст из файла ("-" — стандартный ввод)

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr comment --body "LGTM"
  $ gv pr comment 12 --body-file notes.md
```

## gv pr commits

Коммиты запроса на слияние

```
gv pr commits [<number>] [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести коммиты как JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr commits 42
```

## gv pr create

Открыть запрос на слияние

Создать запрос на слияние.

Голова по умолчанию — текущая ветка git, база — ветка по умолчанию репозитория. Заголовок обязателен, редактор gv не открывает.

```
gv pr create [flags]
```

Флаги:

- `-a, --assignee` — Назначить исполнителей запроса на слияние
- `-B, --base` — Ветка, в которую сливать
- `-b, --body` — Текст запроса на слияние
- `-F, --body-file` — Прочитать текст из файла ("-" — стандартный ввод)
- `-d, --draft` — Открыть запрос на слияние как черновик
- `-H, --head` — Ветка, в которой лежат коммиты
- `-l, --label-id` — Добавить метки по числовому id
- `--push` — Сначала отправить голову ветки на remote
- `-t, --title` — Заголовок запроса на слияние
- `-w, --web` — Открыть страницу сравнения в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr create --title "Fix pagination" --body "Closes #12"
  $ gv pr create -t "WIP" --draft --base develop
  $ gv pr create -t "Docs" -F description.md --push
```

## gv pr diff

Изменения запроса на слияние

Напечатать патч запроса на слияние.

Патч собирается из пофайловых патчей, которые отдаёт API. Это unified diff без заголовков коммитов, какие были бы у git format-patch.

```
gv pr diff [<number>] [flags]
```

Флаги:

- `--name-only` — Печатать только имена изменённых файлов

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr diff
  $ gv pr diff 42 --name-only
```

## gv pr edit

Изменить запрос на слияние

Изменить заголовок, текст или базовую ветку запроса на слияние.

Уходят только переданные флаги, остальные поля остаются как были.

```
gv pr edit [<number>] [flags]
```

Флаги:

- `-B, --base` — Новая базовая ветка
- `-b, --body` — Новый текст
- `-F, --body-file` — Прочитать новый текст из файла ("-" — стандартный ввод)
- `-t, --title` — Новый заголовок

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr edit 42 --title "Better title"
  $ gv pr edit 42 --body-file notes.md
  $ gv pr edit 42 --base develop
```

## gv pr files

Файлы, которые меняет запрос на слияние

```
gv pr files [<number>] [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести файлы как JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr files 42
```

## gv pr list

Список запросов на слияние

```
gv pr list [flags]
```

Флаги:

- `-B, --base` — Фильтр по базовой ветке
- `--direction` — Направление сортировки: {asc|desc}
- `-H, --head` — Фильтр по голове: ветка или владелец:ветка
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести запросы на слияние как JSON
- `-L, --limit` — Сколько запросов на слияние показать
- `--sort` — Сортировать по полю
- `-s, --state` — Фильтр по состоянию: {open|closed|merged|all}
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-w, --web` — Открыть список запросов на слияние в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr list
  $ gv pr list --state all --limit 50
  $ gv pr list --base main --json --jq '.[].title'
```

## gv pr reopen

Открыть закрытый запрос на слияние снова

```
gv pr reopen [<number>] [flags]
```

Флаги:

- `-c, --comment` — Комментарий при повторном открытии

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr reopen 42
```

## gv pr review

Ревью запроса на слияние

Добавить ревью к запросу на слияние.

Нужен ровно один из флагов --approve, --comment или --request-changes. Без номера ревьюируется запрос текущей ветки.

```
gv pr review [<number>] [flags]
```

Флаги:

- `-a, --approve` — Одобрить запрос на слияние
- `-b, --body` — Текст ревью
- `-F, --body-file` — Прочитать текст из файла ("-" — стандартный ввод)
- `-c, --comment` — Комментарий к запросу на слияние
- `-r, --request-changes` — Запросить правки в запросе на слияние

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr review --approve
  $ gv pr review 123 --request-changes --body "needs a test"
```

## gv pr view

Показать запрос на слияние

Заголовок, состояние, текст и поля запроса на слияние.

Без номера берётся запрос текущей ветки.

```
gv pr view [<number>] [flags]
```

Флаги:

- `-c, --comments` — Показать комментарии
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести запрос на слияние как JSON
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-w, --web` — Открыть запрос на слияние в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv pr view
  $ gv pr view 42 --comments
  $ gv pr view 42 --web
```

## gv project

Проекты репозитория

Проекты репозитория GitVerse.

Проект адресуется id, который возвращает API. У gh этот id назывался бы номером проекта.

```
gv project <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv project close

Закрыть проект

```
gv project close <id> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project column

Колонки проекта

```
gv project column <command> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project column create

Добавить колонку в проект

```
gv project column create <project-id> <title> [flags]
```

Флаги:

- `--color` — Цвет колонки

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv project column create 12 Doing --color "#1D76DB"
```

## gv project column delete

Удалить колонку проекта

Удалить колонку проекта.

--move-to переносит задачи колонки в другую колонку. --remove-tasks убирает их из проекта. В API это task_action и move_status_id.

```
gv project column delete <project-id> <column-id> [flags]
```

Флаги:

- `--move-to` — Перенести задачи в колонку с этим id
- `--remove-tasks` — Убрать задачи колонки из проекта
- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project column edit

Изменить колонку проекта

```
gv project column edit <project-id> <column-id> [flags]
```

Флаги:

- `--color` — Новый цвет
- `--default` — Сделать колонку колонкой по умолчанию
- `--sorting` — Позиция сортировки
- `--title` — Новый заголовок

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project create

Создать проект

```
gv project create <title> [flags]
```

Флаги:

- `-d, --description` — Описание

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv project create "Roadmap" --description "This quarter"
```

## gv project delete

Удалить проект

```
gv project delete <id> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project edit

Изменить проект

```
gv project edit <id> [flags]
```

Флаги:

- `-d, --description` — Новое описание
- `-t, --title` — Новый заголовок

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project item-add

Добавить задачу или запрос на слияние в проект

```
gv project item-add <id> [flags]
```

Флаги:

- `--issue` — Номер задачи, которую добавить
- `--pr` — Номер запроса на слияние, который добавить

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv project item-add 3 --issue 12
  $ gv project item-add 3 --pr 4
```

## gv project item-delete

Удалить элемент из проекта

```
gv project item-delete <id> [flags]
```

Флаги:

- `--item` — Id элемента, который удалить

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv project item-delete 3 --item 18
```

## gv project item-list

Элементы проекта

```
gv project item-list <id> [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько элементов показать
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project list

Проекты репозитория

```
gv project list [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько проектов показать
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv project view

Показать проект

```
gv project view <id> [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv release

Релизы

Публикация релизов и вложений.

Релиз опознаётся по тегу. Тег уже должен быть в репозитории либо создаётся из --target в момент публикации.

```
gv release <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv release create

Опубликовать релиз

Создать релиз для тега и при желании прикрепить файлы.

Файлы из аргументов и из --asset загружаются, когда релиз уже создан.

```
gv release create <tag> [<file>...] [flags]
```

Флаги:

- `-a, --asset` — Дополнительные файлы, которые прикрепить
- `-d, --draft` — Сохранить релиз как черновик
- `-n, --notes` — Заметки релиза
- `-F, --notes-file` — Прочитать заметки релиза из файла ("-" — стандартный ввод)
- `-p, --prerelease` — Пометить релиз как предварительный
- `--target` — Ветка или коммит, на которые должен указывать тег
- `-t, --title` — Заголовок релиза

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv release create v0.1.0 --title "gv 0.1.0" --notes-file CHANGELOG.md
  $ gv release create v0.1.0 dist/*.deb dist/*.rpm
  $ gv release create v0.2.0-rc1 --prerelease --target main
```

## gv release delete

Удалить релиз

Удалить релиз. Git-тег при этом остаётся.

```
gv release delete <tag> [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv release delete v0.1.0 --yes
```

## gv release download

Скачать файлы релиза

Скачать файлы, прикреплённые к релизу.

Без тега берётся последний релиз. --pattern выбирает файлы по glob имени. Флаг можно повторить.

```
gv release download [<tag>] [flags]
```

Флаги:

- `--clobber` — Перезаписывать существующие файлы
- `-D, --dir` — Каталог, куда писать файлы
- `-O, --output` — Записать единственный выбранный файл сюда
- `-p, --pattern` — Скачать только файлы, подходящие под этот glob

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv release download v0.3.2 --pattern '*.tar.gz'
  $ gv release download --dir dist
```

## gv release list

Список релизов

```
gv release list [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести релизы как JSON
- `-L, --limit` — Сколько релизов показать
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv release upload

Прикрепить файлы к релизу

Загрузить файлы в уже существующий релиз.

С --clobber файл с тем же именем сначала удаляется. Без флага решение о дубликате принимает API.

```
gv release upload <tag> <file>... [flags]
```

Флаги:

- `--clobber` — Заменить файлы с тем же именем

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv release upload v0.1.0 dist/gv_0.1.0_amd64.deb
  $ gv release upload v0.1.0 dist/* --clobber
```

## gv release view

Показать релиз

Показать релиз и прикреплённые файлы. Без тега показывается последний релиз.

```
gv release view [<tag>] [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести релиз как JSON
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-w, --web` — Открыть релиз в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv repo

Репозитории GitVerse

Создание, просмотр, клонирование и форк репозиториев.

Репозиторий задаётся как ВЛАДЕЛЕЦ/ИМЯ. Внутри git-каталога с remote на GitVerse аргумент можно не писать.

```
gv repo <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv repo clone

Клонировать репозиторий

Клонировать репозиторий GitVerse.

Аргументы после -- передаются git clone как есть. Если репозиторий — форк, для родителя добавляется remote upstream.

```
gv repo clone <repository> [<directory>] [-- <git-flags>...]
```

Флаги:

- `-p, --protocol` — Протокол клонирования: {https|ssh}
- `--upstream-remote-name` — Имя remote для родителя форка

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo clone gitverse/rest-api-description
  $ gv repo clone veryviolet/gv gv-cli
  $ gv repo clone veryviolet/gv -- --depth 1
```

## gv repo create

Создать репозиторий

Создать репозиторий на GitVerse.

ВЛАДЕЛЕЦ/ИМЯ создаёт репозиторий в организации, где вы состоите. Одно имя создаёт его в вашем аккаунте. Новый репозиторий приватный, пока не передан --public.

```
gv repo create <name> [flags]
```

Флаги:

- `--add-readme` — Создать репозиторий с README
- `-c, --clone` — После создания склонировать репозиторий
- `-d, --description` — Описание репозитория
- `--gitignore` — Шаблоны gitignore
- `--private` — Сделать репозиторий приватным (так и есть по умолчанию)
- `--public` — Сделать репозиторий публичным
- `--template` — Пометить репозиторий как шаблон

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo create my-project --private --add-readme
  $ gv repo create myorg/service --description "Billing service" --public
  $ gv repo create tools --clone
```

## gv repo delete

Удалить репозиторий

Удалить репозиторий на GitVerse. Это нельзя отменить.

В интерактиве нужно заново ввести полное имя. В скриптах подтверждение снимает --yes.

```
gv repo delete [<repository>] [flags]
```

Флаги:

- `--yes` — Не спрашивать подтверждение

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo delete veryviolet/scratch
  $ gv repo delete veryviolet/scratch --yes
```

## gv repo fork

Сделать форк репозитория

Сделать форк в свой аккаунт или в организацию.

Внутри клона исходного репозитория --remote добавляет новый форк как git remote.

```
gv repo fork [<repository>] [flags]
```

Флаги:

- `--clone` — После создания склонировать форк
- `--fork-name` — Переименовать форк
- `--org` — Создать форк в организации
- `--remote` — Добавить форк как git remote в текущем репозитории
- `--remote-name` — Имя remote для --remote

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo fork gitverse/rest-api-description --clone
  $ gv repo fork --org myorg --remote
```

## gv repo group

Группа, в которой лежит репозиторий

```
gv repo group [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv repo group get

Показать группу репозитория

```
gv repo group get [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv repo group set

Перенести репозиторий в группу

```
gv repo group set [<group-id>] [flags]
```

Флаги:

- `--root` — Перенести репозиторий в корень организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv repo list

Список репозиториев

Репозитории ваши, другого пользователя или организации.

API возвращает все репозитории, которые видит токен. --fork, --source, --public и --private фильтруют этот список на клиенте.

```
gv repo list [<owner>] [flags]
```

Флаги:

- `--fork` — Только форки
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести репозитории как JSON
- `-L, --limit` — Сколько репозиториев показать
- `--org` — Репозитории организации
- `--private` — Только приватные репозитории
- `--public` — Только публичные репозитории
- `--source` — Только репозитории, которые не форки
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo list
  $ gv repo list veryviolet --limit 50
  $ gv repo list --org myorg --source
```

## gv repo migrate

Импортировать репозиторий с другого Git-хоста

```
gv repo migrate <source-url> [flags]
```

Флаги:

- `-d, --description` — Описание
- `--include-closed-issues` — Импортировать и закрытые задачи
- `--include-closed-pulls` — Импортировать и закрытые запросы на слияние
- `--issues` — Импортировать задачи
- `--labels` — Импортировать метки
- `--milestones` — Импортировать этапы
- `--name` — Имя нового репозитория
- `--owner` — Владелец нового репозитория
- `--password` — Пароль источника
- `--private` — Сделать новый репозиторий приватным
- `--pulls` — Импортировать запросы на слияние
- `--releases` — Импортировать релизы
- `--source-type` — Тип источника: {git|github|gitea|gitlab}
- `--token` — Токен API источника
- `--username` — Имя пользователя источника

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo migrate https://github.com/cli/cli.git --name cli --issues --pulls --source-type github --token "$GH_TOKEN"
```

## gv repo migrate-status

Статус импорта репозитория

```
gv repo migrate-status [flags]
```

Флаги:

- `--name` — Имя импортированного репозитория
- `--owner` — Владелец импортированного репозитория

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv repo read-file

Прочитать файл из репозитория

Напечатать файл из репозитория.

По умолчанию файл читается из ветки по умолчанию. --ref задаёт ветку, тег или коммит, --ref-type говорит, что именно это.

```
gv repo read-file <path> [flags]
```

Флаги:

- `--ref` — Ветка, тег или коммит, откуда читать
- `--ref-type` — Чем является --ref: {branch|tag|commit}

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo read-file README.md
  $ gv repo read-file README.md --ref v0.3.2 --ref-type tag
```

## gv repo view

Показать репозиторий

Описание, статистика и README репозитория.

Без аргумента берётся репозиторий текущего каталога.

```
gv repo view [<repository>] [flags]
```

Флаги:

- `-b, --branch` — Читать README из этой ветки
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести репозиторий как JSON
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-w, --web` — Открыть репозиторий в браузере

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv repo view
  $ gv repo view gitverse/rest-api-description
  $ gv repo view --web
```

## gv run

Запуски workflow

```
gv run <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv run cancel

Отменить запуск

```
gv run cancel <run-id> [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv run download

Скачать артефакты запуска

Скачать архивы артефактов.

Без id запуска рассматриваются артефакты всего репозитория. --name выбирает один артефакт. Файлы — zip, они пишутся в --dir.

```
gv run download [<run-id>] [flags]
```

Флаги:

- `--clobber` — Перезаписывать существующие файлы
- `-D, --dir` — Каталог, куда писать файлы
- `-n, --name` — Скачать только артефакт с этим именем

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv run list

Недавние запуски workflow

```
gv run list [flags]
```

Флаги:

- `-b, --branch` — Фильтр по ветке
- `-e, --event` — Фильтр по событию, которое запустило workflow
- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько запусков показать
- `-s, --status` — Фильтр по статусу
- `-t, --template` — Отформатировать JSON шаблоном Go
- `-u, --user` — Фильтр по пользователю, который запустил

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv run list --branch main --status failure
```

## gv run rerun

Запустить запуск ещё раз

```
gv run rerun <run-id> [flags]
```

Флаги:

- `--job` — Повторить только задание с этим id

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv run rerun 2342661
  $ gv run rerun 2342661 --job 4593881
```

## gv run view

Показать запуск

```
gv run view <run-id> [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv run watch

Следить за запуском до конца

```
gv run watch <run-id> [flags]
```

Флаги:

- `--interval` — Как часто опрашивать

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv secret

Секреты Actions

Секреты Actions репозитория или, с --org, организации.

API возвращает только имена. Значение прочитать обратно нельзя.

```
gv secret <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv secret delete

Удалить секрет

```
gv secret delete <name> [flags]
```

Флаги:

- `-o, --org` — Удалить секрет организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv secret list

Список секретов

```
gv secret list [flags]
```

Флаги:

- `-L, --limit` — Сколько секретов показать
- `-o, --org` — Секреты этой организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv secret set

Записать секрет

Создать или обновить секрет.

Значение берётся из --body, а если флага нет — из стандартного ввода. API принимает значение параметром запроса.

```
gv secret set <name> [flags]
```

Флаги:

- `-b, --body` — Значение секрета
- `-o, --org` — Записать секрет организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv secret set TOKEN --body "$TOKEN"
```

## gv variable

Переменные Actions

Переменные Actions репозитория или, с --org, организации.

Флаг организации стоит на каждой подкоманде, как у gh.

```
gv variable <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv variable delete

Удалить переменную

```
gv variable delete <name> [flags]
```

Флаги:

- `-o, --org` — Удалить переменную организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv variable get

Прочитать значение переменной

```
gv variable get <name> [flags]
```

Флаги:

- `-o, --org` — Организация, из которой читать

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv variable list

Список переменных

```
gv variable list [flags]
```

Флаги:

- `-L, --limit` — Сколько переменных показать
- `-o, --org` — Переменные этой организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv variable set

Записать переменную

Создать или обновить переменную.

Значение берётся из --body, а если флага нет — из стандартного ввода. Так же устроен gh variable set.

```
gv variable set <name> [flags]
```

Флаги:

- `-b, --body` — Значение переменной
- `-o, --org` — Записать переменную организации

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv variable set MYVARIABLE --body "$ENV_VALUE"
```

## gv version

Напечатать версию gv

```
gv version [flags]
```

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv workflow

Workflow

```
gv workflow <command> [flags]
```

Флаги:

- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать

## gv workflow list

Список workflow

```
gv workflow list [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-L, --limit` — Сколько workflow показать
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

## gv workflow run

Запустить workflow через workflow_dispatch

Запустить workflow, у которого объявлен workflow_dispatch.

Входы передаются парами -f ключ=значение. --ref выбирает ветку, --tag — тег. В API это два разных параметра.

```
gv workflow run <workflow> [flags]
```

Флаги:

- `-f, --raw-field` — Вход workflow в виде ключ=значение
- `-r, --ref` — Ветка запуска, либо тег, если задан --tag
- `--tag` — Считать --ref тегом

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

Примеры:

```
$ gv workflow run ci.yaml --ref main -f name=scully
```

## gv workflow view

Показать workflow

```
gv workflow view <workflow> [flags]
```

Флаги:

- `-q, --jq` — Отфильтровать JSON выражением jq
- `--json` — Вывести JSON
- `-t, --template` — Отформатировать JSON шаблоном Go

Общие флаги:

- `--hostname` — Хост GitVerse, с которым работать
- `-R, --repo` — Репозиторий в виде ВЛАДЕЛЕЦ/ИМЯ

