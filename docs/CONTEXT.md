# CONTEXT: anytext-explorer

The state of the project and the decisions behind it. Newest on top; history is appended, not
rewritten.

## 25.11.2026 — the module, and the end of the terminal version

**The decision.** The explorer is a module with a browser screen. The terminal version was dropped the
same day it was first used, for three reasons, in the order they weighed:

1. A terminal cannot show a picture, and a file manager is mostly pictures. Kirill, after an hour:
   "TUI всё же не красивый и неудобный".
2. The frames froze at random, and the fault was never in the explorer: the trace proved a frame drawn
   by the program and never delivered by the terminal's transport. A file manager must not depend on a
   transport being fixed first.
3. A program in `PATH` is not a product: a module is installed by the installation's own registry,
   shown under the puzzle button and reached through the relay like any other screen.

**What was built.** `anytext-explorer` 0.2.0, module id `explorer`, port 7870: one binary, one
self-contained page, no Go dependencies. Left — collections, the filter by state with counts, folders,
search; middle — the files in a list or a grid with thumbnails; right — the preview with the picture,
the text the index holds, and the actions (open, download, exclude/restore, describe).

**What it is built on.** The gallery's two lessons: the page is one document served inline (a `<link>`
in a relayed frame carries no token), and pictures come from the installation's `/api/thumb` and
`/api/file` with a media permit in the address, because a browser cannot put a header on an `<img src>`.
The permit is asked once and kept for ten minutes; a picture that comes back 401 asks for a new one.

**What the module insists on.** It has no files of its own: every listing, every text and every action
goes through `/api/command` with the person's account token, so the installation decides what that
person may do. The screen hides the buttons a reader would be refused, and the refusal itself comes
from the same place (test: `TestAReaderMayNotChangeAndIsToldSo`).

**Checked on the live installation** (25.11.2026): 7 collections, `todo` with 41 files and its counts;
the preview of a picture with the OCR text the index holds; the same page at `/api/module/explorer/ui/`
through the installation's proxy; screenshots of both themes and both views.

## 25.11.2026 — group actions and adding files

Kirill after the first look: "доделать недостающие функции и будет отлично! не хватает групповых
действий".

- **Selection**: a checkbox in every row of the list and of the grid, Shift for a range, and a checkbox
  in the toolbar that takes everything in the current filter (with the "some are chosen" state).
- **One request per action, not one per file**: `POST /api/bulk` runs exclude, restore or describe over
  the whole selection and answers `{done, failed[]}` — one unreadable file must not stop the other
  thirty-nine, and a browser must not send forty requests.
- **`POST /api/zip`**: the chosen files as one archive, streamed. Twenty separate "save as" dialogs is
  not a download. A name clash becomes `note (2).md`, an unreadable file becomes `name.error.txt` in the
  archive rather than a lost archive.
- **Adding files**: a button and drag-and-drop; the module streams the multipart body to the
  installation's `/api/upload` and asks for an incremental scan — it still has no files of its own.
- Checked on the live collection: a zip of three keys (with a duplicate) came back as three entries,
  `note.md` and `Account 0.txt` were excluded and restored (`excluded: 2 → 0`, `indexed: 40 → 40`).
  Tests: bulk, the refusal to a reader, the zip and its name clash, the upload through the installation.

## 25.11.2026 — удалить, переместить, править

"Такая простая функция — удалить, переместить, редактировать (как в /docs)".

Двух вещей в установке не было, и одна нашлась готовой:

- **удаление** уже было: `doc.delete` с `delete_file` (кнопка «Удалить файл» в окне документа);
- **правка** тоже: `doc.save_text` правит слова, которые находит поиск (текст, описание, расшифровку),
  а `doc.save_raw` пишет сам текстовый файл. Модуль показывает обе: «править» у каждого раздела текста
  и «Править файл» для `kind: text`;
- **перемещения не было** — добавлено в ядро: `file.move {bucket, doc, folder, name}`, коммит
  `c73e211` в anytext-gui. Целится оно только внутрь папок коллекции, отказывает раньше первого байта
  (вне коллекции, путь в имени, занятое имя, нет папки) и убирает старый адрес из индекса, чтобы скан
  нашёл файл на новом месте.

Экран: у каждого файла в просмотре — «Переименовать» (одно поле), «Переместить» (папка из списка
коллекции плюс имя), «Удалить» (подтверждение словами: файл уходит с диска, это не отмена). После
перемещения и сохранения файла модуль сам просит инкрементальный скан — человек уже сказал, чего хочет.

Проверено на живой установке во временной коллекции `explorer-test`: переименование и перенос в
подпапку (`черновик.txt` → `sub/договор.txt`), отказ на папку вне коллекции, правка текста в индексе,
правка самого файла, удаление (файл исчез, документ ушёл из списка), затем коллекция удалена.

## What is next

- **Upload** from the screen: it belongs to the window's "+" for now, and a second way to put a file
  into a collection is a second set of rules about where it lands.
- **Rename, move, delete**: they need commands the installation does not have. The module has no files
  of its own on purpose.
- **`doc.list` scoped to a folder**: the whole collection is read at once today. One command in the
  installation would make this screen, `/docs` and the agent faster together.
- **The registry catalogue** (`docs/MODULES.md`, "How a module is added"): until it exists, installing a
  module is a `modules.install` by hand.

## The terminal version (25.11.2026, dropped)

Kept here because the reasons matter, not the code — the code is in the history.

It was a tcell/tview program run inside the window's terminal: two panes, the state of every file in
the search, a preview of the local file. It worked and was checked against the live installation, and
its test read the drawn screen back as text. Two things ended it: a file manager without pictures, and
a transport whose frozen request took the screen with it.

What the exercise proved and is worth remembering:

- the trace file (`~/.cache/anytext-explorer/trace.log`) answers the question a frozen terminal cannot:
  keys without frames is the program, no keys at all is the transport;
- the terminal's poll had no timeout: a request the relay dropped silently was waited on for minutes,
  and the input queue sent one POST per keystroke, which is a queue of overtaking requests for a person
  holding an arrow key. Both are fixed in `anytext-gui` today and matter for `vim` and `mc` there.

### 25.11.2026, продолжение — что показал экран

- **Карточка без картинки** показывала пустой квадрат: эмодзи 📄 не на всех шрифтах есть, а пустой
  квадрат хуже слова. Теперь в углу карточки расширение: `MD`, `PDF`, `DOCX`, `WEB`.
- **Ссылка на страницу с адресом, кончающимся на `.png`**, считалась картинкой и давала рваную иконку:
  у ссылки нет своих байтов. Теперь `isImage` ссылку не пропускает, а картинка, которая не загрузилась
  и после нового разрешения, заменяется на расширение вместо рваной иконки.

### 25.11.2026 — групповые действия, полный набор

Кирилл: «как удалить выделенные файлы? как переместить выделенные?» — в панели выделения не было
двух самых нужных кнопок. Теперь набор закрыт целиком, чтобы не возвращаться к нему по одной:

`Скачать zip · Описать моделью · Переместить · Удалить · Убрать из поиска · Вернуть в поиск · Снять`

- **Переместить** группу: спрашивает папку (только внутри коллекции), имена сохраняются, после
  переноса — инкрементальный скан.
- **Удалить** группу: подтверждение перечисляет имена (первым двенадцати хватает, дальше «и ещё N»),
  затем `doc.delete` с `delete_file` по каждому.
- **Клавиша Delete**: удаляет выделенное, а если ничего не выделено — файл из просмотра. Модальное
  окно при этом не перехватывает.
- Проверено на живой установке во временной коллекции: три файла → `bulk move` в подпапку (все три
  там, старых адресов нет), затем `bulk delete` (файлов нет, документов нет), коллекция удалена.

### 25.11.2026 — подсветка фильтра и цифры

Кирилл: «нажимаю „пропущено“ — список меняется, а выделяшка остаётся на „все файлы“». Фильтры
рисовались только вместе со списком коллекций, а клик по фильтру перерисовывал один список. Развёл:
`drawFilters()` — своя функция, её вызывают и клик по фильтру, и загрузка коллекции, и обновление
после скана. Второй дефект того же корня ушёл вместе с первым: цифры у состояний не обновлялись после
перезагрузки, то есть показывали позавчерашние.

### 29.11.2026 — раздел «Диски»: Google Диск как место, а не как индекс

Кирилл: «если наш модуль Files сможет показывать Google Drive — это удобнее, чем залезать в
интерфейс Диска; следующим этапом Яндекс.Диск с тем же интерфейсом — все диски в AnyText».

Решение модели, принятое после спора о путанице: **коллекция — это индекс, диск — это место**, и в
одном дереве их не смешивают. В окне два раздела: «Коллекции» (как было) и «Диски». Мост между ними —
явное действие «В коллекцию…»: копия файла скачивается в папку коллекции (`api/upload`) и
подхватывается инкрементальным сканом. Никакого второго представления одного файла не появляется.

Что сделано:

- `disks.go` — реестр провайдеров, интерфейс `Provider` (`Account`, `Root`, `List`, `Open`, `Text`),
  хранение OAuth-клиента и токенов в `~/.config/teonet/anytext/disks/` (`oauth.json` — клиент,
  `<id>-token.json` — токен с правами 600);
- `gdrive.go` — Google Диск: один scope `drive.readonly`, REST вручную (три эндпоинта, без
  google.golang.org/api), документы Google не имеют байтов и экспортируются в текст
  (`text/plain`, `text/csv`);
- `disks_api.go` — `/api/disks`, `/api/disks/auth`, `/api/disks/list`, `/api/disks/root`,
  `/api/disks/raw`, `/api/disks/text`, `/api/disks/save`;
- окно: переключатель «Коллекции | Диски», хлебные крошки, список с размерами и датами, просмотр
  (картинка через `/api/disks/raw`, текст документа Google через `/api/disks/text`).

Правило прав: Диск подключён владельцем установки, поэтому раздел видят только те, кому разрешено
писать; остальным сказано «диски подключены владельцем и доступны только ему» — чужой диск не
показывается.

OAuth: приложение для настольного компьютера, адрес возврата — `http://127.0.0.1:<порт>/oauth/callback`,
порт выбирает система, приёмник живёт до получения токена и закрывается (5 минут — предел ожидания).
`client_id` создаётся нами в Google Cloud, пользователь видит только кнопку.

Тесты: конфиг и токены (`oauth.json` нет / есть, права 600), приёмник на петле, разбор ответа
`files.list` (папки первыми, таблица Google → `text/csv`), отказ читателю коллекций.

Проверено: модуль на 127.0.0.1:7871 видит клиента (`configured: true`), адрес согласия собирается с
`scope=drive.readonly` и петлевым `redirect_uri`. Живой Диск — следующий шаг.

### 29.11.2026 — подключение с чужого браузера и установка без портов

Кирилл смотрит окно через релей, поэтому `127.0.0.1:<порт>` у него на машине — не тот адрес:
порт тестовой сборки был виден только через проброс, а это неудобно.

- **Модуль установлен в саму установку** (`modules.install`, версия 0.3.0) и открывается как все
  модули: кнопкой-пазлом в окне или адресом `https://anytext.teonet.app/s/<id>/api/module/explorer/ui/`.
  Проброс портов не нужен; отдельный порт остаётся только для разработки.
- **Подключение Диска переживает разные машины**: браузер с согласием Google может быть на другом
  компьютере, и страница `127.0.0.1:<порт>/oauth/callback` там не откроется. В разделе «Диски»
  появилось поле «вставьте адрес из строки браузера» (`POST /api/disks/code`): модуль берёт из него
  `code` и завершает обмен сам. Адрес возврата, выданный браузеру, помнится в `disks.redirects` —
  `redirect_uri` в запросе токена обязан совпадать с тем, что был в согласии.

### 29.11.2026 — три дефекта раздела «Диски», найденные на живом окне

Кирилл: «нет названий файлов и папок, нет отступа слева, нет прокрутки». Один корень у первых двух:

- **Сетка оболочки осталась двухколоночной.** Панель коллекций пряталась через `hidden`, но
  `grid-template-columns: 250px minmax(0,1fr)` продолжала резервировать первую колонку: содержимое
  сжималось в 250 пикселей, колонка имени в строке (`1fr`) схлопывалась в ноль — имена исчезали, а
  дата вставала сразу после иконки. Лечится классом `no-side` на `.shell`, который меняет шаблон на
  одну колонку (`with-preview` — на две).
- **Отступа слева не было** по той же причине: `.drives` имел `padding: 4px 0 24px`. Теперь `12px 14px`.
- **Прокрутки не было**, потому что у `.drives` не было `flex: 1 1 auto; min-height: 0; overflow: auto`,
  и высокий список вылезал за пределы окна.

Проверено headless-браузером: `chromium --headless --screenshot` на `…/ui/#drives` — имена видны,
даты справа, отступ слева, полоса прокрутки на месте. Раздел теперь открывается и по адресу с
`#drives`, так что ссылку можно послать.

### 01.12.2026 — «Собрать с диска» и «Убрать собранное»: девять исправлений на живом окне

Кирилл зашёл в папку Dustland, нажал «Сохранить», «Собрать с диска» — получил `404 File not found: .`,
а потом «Убрать собранное» — и папка `с диска` осталась в коллекции с 17 документами. Причины:

- **Поле «папка на диске» ждало id, а человек вводит имя.** Drive на имя отвечает 404. Теперь в блоке
  две кнопки — «взять текущую» (папка, в которой вы в дереве) и «весь диск»; выбранная папка
  показывается по имени, сохраняется её id, а имя, попавшее в настройки, один раз ищется на диске
  (`resolveDriveFolder`, `looksLikeID`).
- **`Entry.Native` значит «диск хранит байты»** — Google Doc берёт экспорт, а не загрузку. Решает
  `ExportAs != ""` (`0.4.2`).
- **Папка внутри коллекции создаётся модулем** (`upload.targets` → `folder.mkdir`), иначе установка
  справедливо отказывает: «папка … не входит в коллекцию» (`0.4.3`).
- **Ключ документа — не путь файловой системы.** `/api/upload` отвечает путём
  (`/home/kirill/Documents/todo/с диска/Акт.md`), а `doc.delete` ждёт
  `todo/todo/с диска/Акт.md` (так его строит `server/docinfo.go`, `docPath`: коллекция + имя папки
  коллекции + путь внутри неё). Первая уборка поэтому «удалила» ноль, вторая нашла уже пустой
  манифест. Теперь `Install.DocKey` собирает ключ из папок коллекции (`bucket.list`), а
  `Install.FindDoc` находит документ по имени, если ключа нет (`0.4.5`–`0.4.7`).
- **Уборка идёт по манифесту, а затем по самой папке модуля**: папка, созданная модулем, — его место,
  поэтому всё, что в ней лежит, — его работа, даже если манифест об этом забыл. Записи снимаются
  только за действительно удалённое, а в конце манифест сверяется с коллекцией (`FindDoc`), чтобы блок
  не считал пропавшие документы (`0.4.9`).
- **Пустая папка уходит вместе с документами**: `folder.delete` в установке нет, поэтому модуль
  удаляет её сам через `os.Remove` — и только пустую, так что документ, положенный туда руками,
  оставляет папку живой (`0.4.8`).
- **Блок показывал id файлов вместо имён** — `status()` перебирал ключи карты (id Диска) вместо
  значений (`0.4.9`).

Проверено на живой установке (`127.0.0.1:7787`): сбор Dustland → 17 документов с ключами
`todo/todo/с диска/…`; «Убрать собранное» → `removed 17, failed 0`, манифест пуст, папки нет,
в `todo` снова 45 документов, из них с Диска 0. Повторный сбор после уборки снова создаёт папку и
пишет 17 документов.

### 01.12.2026 — сбор молчал, а собранное не попадало в поиск (0.5.0)

Кирилл: «Нажимаю „Собрать с диска“ и ничего не происходит — вернее происходит, но я об этом не знаю.
Пошёл искать добавленное в коллекцию, нашёл — все не отсканировано. Нажал „Просканировать“ — появилось
в поиске».

- **Загрузка не сканирует намеренно.** `cmd/anytext`, `uploadHandler`: «It does not scan: the client
  asks for the ordinary incremental scan afterwards». Клиентом был человек, и ему приходилось жать
  кнопку. Теперь проход сам просит `bucket.scan` (режим `changed`) после записи и говорит, чем это
  кончилось: `с диска: записано 17, пропущено 0, ошибок 0; в поиске: 17`. «Скан уже идёт» — не
  ошибка, а `индексация уже идёт`; настоящая ошибка попадает в ту же строку.
- **Проход виден на экране.** В состоянии появились `done` и `total`: block показывает
  `идёт сбор: 4 из 17`, а когда все файлы прочитаны — `идёт сбор: 17 из 17 · читаю в поиск`.
  Окно опрашивает статус раз в 1,5 с (`watchSync`), а не раз в 3 с и без перерисовки строки.
  Кнопки блока на время прохода выключены, чтобы два прохода не писали в одну папку.
- **Проход из расписания тоже виден**: `loadSync` видит `running` и подключает тот же `watchSync`.
- Проверено на живой установке: «Убрать собранное» → 17 удалено; «Собрать с диска» → 30 с,
  `done` растёт 2 → 17, затем пауза на индексации, итог `в поиске: 17`; `doc.list` — 17 документов
  с Диска в состоянии `indexed`, `rag.search` по «блокировка сервера Hetzner» находит нужный
  документ, кнопку «Просканировать» никто не нажимал.

### 01.12.2026 — папка, появившаяся во время сбора, видна без клика по коллекции (0.5.1)

Кирилл: «дождался, когда всё просканируется, перешёл в коллекции, но в ПАПКАХ не появилась „с диска 17“;
чтобы появилось, достаточно нажать на название коллекции».

- Левая колонка «Папки» считается по списку документов открытой коллекции (`drawFolders` из
  `state.files`), а этот список читается один раз — при открытии коллекции. Нажатие на название
  коллекции и есть повторное чтение.
- Теперь конец прохода (`watchSync`) и конец уборки читают коллекцию заново (`reload()`), поэтому
  новая папка и её счёт появляются сами.
- Проверено headless-браузером на живой установке (puppeteer-core + chromium, страница модуля
  `http://127.0.0.1:7870/ui/`): открыта коллекция `todo` — в «Папках» `с диска 17`; нажата «Убрать
  собранное» — заметка `убрано с коллекции: 17, ошибок 0, папка «с диска» убрана`, папка исчезла из
  колонки **без** клика; нажата «Собрать с диска» — строка считает `0 из 17 … 17 из 17 · читаю в
  поиск`, итог `в поиске: 17`, в «Папках» снова `с диска 17`, в списке 62 документа — тоже без клика
  по коллекции.

### 01.12.2026 — кнопки шапки на телефоне стали иконками (0.5.2–0.5.3)

Кирилл: «Для мобильной версии в модуле кнопки Добавить, Обновить, Отсканировать нужно сделать иконками,
а то текстом они не помещаются».

- Три подписи в одну строку на телефоне не влезают. Ниже 760 px у кнопок шапки остаётся только
  иконка (SVG, 17 px, `stroke: currentColor`): `+` — добавить файлы, круговая стрелка — обновить,
  рамка сканирования — просканировать. Текст живёт в `title` и `aria-label`, так что подсказка и
  чтение с экрана работают, а перевод (`EN_STATIC`) подхватывает и то и другое.
- Проверено headless-браузером на ширинах 320…900 px: 320–760 — иконки, подписи скрыты, перелива нет;
  800 и 900 — подписи на месте, иконки скрыты. Заодно нашлась и вылечена старая беда: при 320 px
  переключатели «имя/дата/размер/состояние» и «список/плитка» не делили строку и выталкивали страницу
  на 11 px вбок — теперь второй переключатель переносится (`0.5.3`), `scrollWidth` равен ширине окна.

### 01.12.2026 — цвета окна, поля в теме и английский в «Дисках» (0.6.0)

Кирилл: «Перевод на английский в Диски. Поля в Диск как коллекция фон почему-то белый (на чёрной схеме).
Фон у модуля Проводник чёрный а не такой как у всех».

- **Палитра была почти чёрной** (`--bg: #0f1216`), а окно установки — Bootstrap dark: `--bs-body-bg
  #212529`, `--bs-tertiary-bg #2b3035`, `--bs-body-color #dee2e6`. Модуль жил в рамке этого окна и
  читался как дыра. Теперь токены — цвета окна (светлые — тоже цвета окна: `#fff`, `#f8f9fa`,
  `#212529`).
- **Поле без своего цвета браузер рисует белым.** Цвета были заданы только у поиска и у полей
  диалогов; в блоке сбора их не было ни у одного. Добавлено общее правило на все поля модуля
  (кроме checkbox/radio/file) с фокусом по акценту.
- **`.card` использовался блоком сбора и нигде не был определён** — поверхности у блока не было вовсе.
- **Раздел «Диски» говорит по-английски целиком**: вкладки, шапка диска, строки («Google document»,
  «Google spreadsheet»), панель просмотра, диалог «В коллекцию», сообщения, блок сбора и его подсказки.
  Строки, собранные из частей, идут через `t()` с `{подстановками}`; `t()` теперь смотрит в оба
  словаря (`EN` и `EN_STATIC`) — слово, добавленное не в ту половину, молча оставалось русским.
- **Последний проход приходит с сервера числами** (`SyncLast`: kind, written, skipped, failed,
  indexed, index_running, index_error, removed, folder_removed, folder_name), а фразу пишет окно на
  языке читателя. Русская строка для журнала (`SyncHint`) осталась как была.
- Найдено при проверке скриншотом: `t()` возвращал шаблон как есть, если язык русский — в блоке
  стояло `записано {written}, пропущено {skipped}`. Подстановка значений теперь не зависит от языка.
- Проверено headless-браузером на живой установке: тёмная тема — `body` = `rgb(33,37,41)` (как окно),
  поле = `#1c2024`, текст `#dee2e6`; в английском интерфейсе в шапке раздела не осталось ни одного
  русского текстового узла (остались только имена коллекций, файлов и путей — это данные).
