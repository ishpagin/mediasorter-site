# mediasorter-site

Сайт [Mediasorter](https://github.com/ishpagin/mediasorter): https://mediasorter.shpagin.dev

Страницу целиком рендерит Go (`page.html`), так что без JS всё читается. Vue из `web/` оживляет два места:
стол со снимками, которые сами раскладываются по стопкам, и кнопку скачивания под систему посетителя.
Версию и размеры файлов Go раз в час берёт из последнего релиза на GitHub. Ссылки на скачивание работают и без этого.

## Локально

```sh
cd web && npm ci && npm run build && cd ..
go run .            # http://localhost:8080, PORT меняет порт
```

`GITHUB_TOKEN` поднимает лимит запросов к GitHub API, но обычно хватает и без него (один запрос в час).

## Деплой

Мерж в `master` на Forgejo, дальше push-mirror сам отправляет код в Amvera, а она собирает `Dockerfile`
по `amvera.yml`. Домен `mediasorter.shpagin.dev` привязан в настройках проекта в Amvera.
