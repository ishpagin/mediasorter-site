# mediasorter-site

Сайт [Mediasorter](https://github.com/ishpagin/mediasorter): https://mediasorter.shpagin.dev

Страницу рендерит Go, поэтому без JS она читается целиком. Английская версия лежит на `/`, русская на `/ru/`:
текст каждой в `i18n/page.<язык>.html`, общая шапка для поиска и переключатель языка в `i18n/shared.html`.
Правишь текст, правь обе страницы. Английский для того, что написано в Go и на рисунках комиксов, лежит в
`i18n/strings.en.json`, в Vue-островах в `web/src/i18n.ts`.

Для поисковиков и LLM сайт отдаёт `sitemap.xml`, `robots.txt`, `llms.txt` (текст в `i18n/llms.en.md`),
`llms-full.txt` и каждую страницу в markdown (`/index.md`, `/ru/index.md`). Markdown и структурные данные
FAQ читаются с самой отрендеренной страницы, поэтому отдельно их править не нужно. Картинки для
превью ссылок (`web/public/og-*.png`) это скриншоты первого экрана 1200×630. Vue из `web/` добавляет три вещи:
кнопку скачивания под систему посетителя, переключатель темы (по умолчанию как в системе) и Кадрика,
робота, который ездит за мышкой. Версию и размеры файлов Go раз в час берёт из последнего релиза на GitHub,
ссылки на скачивание работают и без этого.

## Картинки и шрифты

Дизайн "Фотолаборатория" нарисован в FigCraft. Кадры (`web/public/shots`), позы Кадрика (`web/src/kadrik`)
и комиксы (`art/comics.json`) выводит тот же генератор, что рисовал макет: `~/dev/figcraft-work/gen`,
команда `python3 export_site.py <путь к этой репе>`. Чужих фото на сайте нет.

Шрифты Unbounded, Manrope, JetBrains Mono и Caveat лежат на самом сайте, без Google Fonts. Они урезаны
до латиницы и кириллицы, лицензии OFL лежат рядом.

## Локально

```sh
cd web && npm ci && npm run build && cd ..
go run .            # http://localhost:8080, порт меняет PORT
```

`GITHUB_TOKEN` поднимает лимит запросов к GitHub API. Обычно хватает и без него: запрос один раз в час.

## Деплой

Мерж в `master` на Forgejo. Workflow собирает бинарник на раннере pillow и выкатывает его на velox: systemd-юнит
`mediasorter-site` за Caddy, домен `mediasorter.shpagin.dev` смотрит на velox. Откат: Actions, "Run workflow" со старым
коммитом в `ref`. `Dockerfile` и `amvera.yml` остались с времён Amvera и для деплоя не нужны.
