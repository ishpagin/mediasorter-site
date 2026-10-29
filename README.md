# mediasorter-site

Сайт [Mediasorter](https://github.com/ishpagin/mediasorter): https://mediasorter.shpagin.dev

Страницу рендерит Go (`page.html`), поэтому без JS она читается целиком. Vue из `web/` добавляет три вещи:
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

Мерж в `master` на Forgejo. Дальше push-mirror сам отправляет код в Amvera, и она собирает `Dockerfile`
по `amvera.yml`. Домен `mediasorter.shpagin.dev` привязан в настройках проекта в Amvera.
