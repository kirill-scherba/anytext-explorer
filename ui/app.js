/* i18n:start — the module speaks the installation's language.

   The screen is translated by its Russian text: a key is what a person would read in Russian, so a
   missing translation shows the original instead of an empty line, and the code around it does not
   change at all. The installation keeps its language in anytext.lang (the same switch the application
   uses), and the system language is the fallback. */
const LANGS = ['ru', 'en'];

function storedLang() {
  try {
    const value = localStorage.getItem('anytext.lang');
    if (LANGS.includes(value)) return value;
  } catch (e) { /* private mode: the system language is enough */ }
  return (navigator.language || '').toLowerCase().startsWith('ru') ? 'ru' : 'en';
}

const lang = storedLang();

const EN = {
 " и переиндексируется.</p>": " and reindexing.</p>",
 " файлов": " files",
 " файлов…": " files…",
 " — индексирую…": " — indexing…",
 ", ошибок ": ", errors ",
 ": сохранено": ": saved",
 ": удалён": ": deleted",
 ": файл сохранён": ": the file is saved",
 "<br />… и ещё ": "<br />… and ",
 "<div class=\"empty\">коллекций нет</div>": "<div class=\"empty\">no collections</div>",
 "<p>Куда положить выбранные файлы. Имена останутся прежними.</p>": "<p>Where to put the selected files. Their names stay as they are.</p>",
 "<p>Сохраняется в файл ": "<p>Saved to the file ",
 "<p>Файл будет удалён с диска, а документ — из поиска. Это не отмена.</p>": "<p>The file will be deleted from the disk and the document from the search. This is not an undo.</p>",
 "<p>Файлы будут удалены с диска, документы — из поиска. Это не отмена.</p>": "<p>The files will be deleted from the disk and the documents from the search. This is not an undo.</p>",
 "<p>Эти слова будет находить поиск. Сам файл не меняется.</p>": "<p>The search will find these words. The file itself does not change.</p>",
 "Описание": "Description",
 "Отмена": "Cancel",
 "Переместить": "Move",
 "Переместить ": "Move ",
 "Править файл: ": "Edit the file: ",
 "Править: ": "Edit: ",
 "Расшифровка": "Transcription",
 "Сохранить": "Save",
 "Текст в поиске": "Text in the search",
 "Удалить": "Delete",
 "Удалить ": "Delete ",
 "Удалить файл": "Delete the file",
 "архив готов": "the archive is ready",
 "в поиске": "in the search",
 "в этой установке нет коллекций": "this installation has no collections",
 "возвращено в поиск": "restored to the search",
 "выбрано ": "selected ",
 "выполняю: ": "running: ",
 "добавлено ": "added ",
 "добавляю файлов: ": "adding files: ",
 "запись: текст добавляет расшифровка": "a recording: the transcription adds the text",
 "имя не изменилось": "the name did not change",
 "исключён вами": "excluded by you",
 "не изменился": "unchanged",
 "не сканировано": "not scanned",
 "не удалось добавить: ": "could not add: ",
 "не удалось прочитать коллекцию: ": "could not read the collection: ",
 "описано моделью": "described by a model",
 "перемещено": "moved",
 "перемещён": "moved",
 "пропущено": "skipped",
 "собираю архив из ": "building an archive from ",
 "текста не найдено": "no text found",
 "убрано": "removed",
 "убрано из поиска": "removed from the search",
 "удалено с диска": "deleted from the disk",
 "установка не отвечает": "the installation is not answering",
 "установка не отвечает: ": "the installation is not answering: ",
 "формат не поддерживается": "the format is not supported",
 "файл": "file",
 "Б": "B",
 "КБ": "KB",
 "МБ": "MB",
 "ГБ": "GB",
 "ТБ": "TB"
};
const EN_STATIC = {
 "Коллекции и папки": "Collections and folders",
 "Добавить файлы в коллекцию": "Add files to the collection",
 "Добавить": "Add",
 " файлы": " files",
 "Перечитать коллекцию": "Reload the collection",
 "Обновить": "Refresh",
 "Проиндексировать новое и изменённое": "Index what is new or changed",
 "Просканировать": "Scan",
 "Имя файла… ( / )": "File name… ( / )",
 "Коллекции": "Collections",
 "Состояние": "State",
 "Папки": "Folders",
 "Выбрать все в текущем фильтре": "Select all in the current filter",
 "Сортировка": "Sorting",
 "имя": "name",
 "дата": "date",
 "размер": "size",
 "состояние": "state",
 "По имени": "By name",
 "По дате изменения": "By modification date",
 "По размеру": "By size",
 "По состоянию": "By state",
 "Вид": "View",
 "список": "list",
 "плитка": "grid",
 "Списком": "As a list",
 "Плиткой с превью": "As a grid with previews",
 "выбрано 0": "0 selected",
 "Скачать zip": "Download zip",
 "Скачать выбранные одним архивом": "Download the selected as one archive",
 "Описать моделью": "Describe with a model",
 "Описать картинки моделью": "Describe the pictures with a model",
 "Переместить выбранные в другую папку коллекции": "Move the selected into another folder of the collection",
 "Удалить выбранные файлы с диска": "Delete the selected files from the disk",
 "Убрать из поиска": "Remove from the search",
 "Убрать из поиска, файлы останутся": "Remove from the search, the files stay",
 "Вернуть в поиск": "Restore to the search",
 "Снять": "Clear",
 "Снять выделение": "Clear the selection",
 "Подключить {label}": "Connect {label}",
 "сохранено": "saved",
 "убираю…": "removing…",
 ", ошибок: ": ", failed: ",
 "Раздел": "Section",
 "Имя папки, которую модуль создаст в коллекции: туда ляжет текст с диска": "The name of the folder the module creates in the collection: the text from the drive goes there",
 "Взять папку, в которой вы сейчас находитесь": "Take the folder you are in",
 "Собрать со всего диска": "Collect from the whole drive",
 "Удалить из коллекции всё, что модуль собрал с диска, и забыть это": "Remove from the collection everything the module collected from the drive, and forget it",
 "Удалить из коллекции всё, что собрано с диска? Оригиналы на диске останутся, а документы в коллекции — нет.": "Remove from the collection everything collected from the drive? The originals stay on the drive, the documents in the collection do not.",
 "идёт сбор: {done} из {total}": "a pass is running: {done} of {total}",
 "Копия файла «{name}» будет скачана в выбранную коллекцию и проиндексирована. На Диске файл остаётся на месте.": "A copy of the file «{name}» will be downloaded into the chosen collection and indexed. The file stays on the Drive.",
 "в поиске": "in search",
 "пропущено": "skipped",
 "не сканировано": "not scanned",
 "отпустите файлы — они добавятся в коллекцию": "drop the files — they will be added to the collection",
 "Закрыть просмотр": "Close the preview",
 "Закрыть": "Close",
 "файлы": "files",
 "тип": "type",
 "изменён": "modified",
 "папка": "folder",
 "читаю текст из индекса…": "reading the text from the search…",
 "индексирую коллекцию…": "indexing the collection…",
 "описываю картинку моделью…": "describing the picture with a model…",
 "просканировано ": "scanned ",
 "Открыть": "Open",
 "Скачать": "Download",
 "Править файл": "Edit the file",
 "Расшифровать": "Transcribe",
 "Показать в папке": "Show in the folder",
 "Описание модели": "The model's description",
 "Текст": "Text",
 "нет": "none",
 "да": "yes",
 "выбрано": "selected",
 "файлов": "files",
 "ещё": "more",
 "из": "of",
 "Диски": "Drives",
 "Подключённые диски": "Connected drives",
 "Коллекции установки": "Collections of the installation",
 "Коллекции": "Collections",
 "Диск": "Drive",
 "Диск как коллекция": "A drive as a collection",
 "Диск подключается один раз: Google спросит разрешение на чтение файлов, и после этого они появятся здесь. Файл попадает в коллекцию только по вашему действию.": "The drive is connected once: Google asks for permission to read the files, and after that they appear here. A file reaches a collection only when you ask for it.",
 "Если окно AnyText открыто на другом компьютере, страница 127.0.0.1 там не откроется — вставьте адрес из строки браузера целиком, и подключение завершится здесь.": "If the AnyText window is open on another computer, the 127.0.0.1 page will not open there — paste the whole address from the browser's line, and the connection finishes here.",
 "Подключить по адресу": "Connect by the address",
 "диск не настроен": "the drive is not set up",
 "читаю диск…": "reading the drive…",
 "здесь пусто": "empty here",
 "подключено": "connected",
 "подтвердите доступ в браузере…": "confirm the access in the browser…",
 "доступ не подтверждён": "the access was not confirmed",
 "документ Google": "Google document",
 "таблица Google": "Google spreadsheet",
 "тип": "type",
 "размер": "size",
 "изменён": "modified",
 "путь": "path",
 "в AnyText": "in AnyText",
 "текст по запросу": "text on request",
 "копии нет": "no copy",
 "Открыть в Google": "Open in Google",
 "В коллекцию…": "To a collection…",
 "В коллекцию": "To a collection",
 "Скачать": "Download",
 "Скопировать": "Copy",
 "(пусто)": "(empty)",
 "в этой установке нет коллекций": "this installation has no collections",
 "текст не прочитался: ": "the text could not be read: ",
 "На Диске файл остаётся на месте.": "The file stays on the Drive.",
 "Сохранить": "Save",
 "Собрать с диска": "Collect from the drive",
 "Убрать собранное": "Remove what was collected",
 "обновлять само": "refresh by itself",
 "взять текущую": "take the current",
 "весь диск": "the whole drive",
 "коллекция установки": "a collection of the installation",
 "папка внутри коллекции": "a folder inside the collection",
 "Текст документов с диска попадает в коллекцию установки — искать можно по словам, оригиналы остаются на диске. Повторный проход не дублирует то, что не менялось.": "The text of the documents from the drive goes into a collection of the installation — the search finds it by words, and the originals stay on the drive. A second pass does not duplicate what has not changed.",
 "папка взята из дерева — не забудьте Сохранить": "the folder is taken from the tree — do not forget to save",
 "выбран весь диск — не забудьте Сохранить": "the whole drive is chosen — do not forget to save",
 "идёт сбор: ": "a pass is running: ",
 " из ": " of ",
 " · читаю в поиск": " · reading into the search",
 "идёт сбор: читаю список файлов…": "a pass is running: reading the list of files…",
 "текст документов идёт в коллекцию, затем установка читает их в поиск": "the text of the documents goes into the collection, then the installation reads it into the search",
 "последний сбор: ": "last pass: ",
 "ещё не собирали": "no pass yet",
 "не настроено": "not set up",
 " · документов: ": " · documents: ",
 "убрано: ": "removed: ",
 "состояние не прочитано: ": "the state could not be read: ",
 "укажите коллекцию установки": "name a collection of the installation",
 "уже идёт": "already running",
 "с диска: записано {written}, пропущено {skipped}, ошибок {failed}": "from the drive: {written} written, {skipped} skipped, {failed} failed",
 "; в поиске: {indexed}": "; in the search: {indexed}",
 "; индексация уже идёт": "; indexing is already running",
 "; проиндексировать не удалось: {error}": "; indexing failed: {error}",
 "убрано с коллекции: {removed}, ошибок {failed}": "removed from the collection: {removed}, failed: {failed}",
 ", папка «{name}» убрана": ", the folder «{name}» is gone",
 "диск подключён: {account}": "the drive is connected: {account}",
 "сохранено: {n}": "saved: {n}",
 "прервано: ": "interrupted: ",
 "описание": "description",
 "расшифровка": "transcript",
 "текст в поиске": "text in the search",
 "Переместить": "Move",
 "Удалить": "Delete",
 "Скачать zip": "Download the zip",
 "Описать моделью": "Describe with a model",
 "Убрать из поиска": "Remove from the search",
 "Вернуть в поиск": "Back to the search",
 "Убрать из поиска, файлы останутся": "Remove from the search, the files stay",
 "Снять": "Clear",
 "Снять выделение": "Clear the selection",
 "Подключить {label}": "Connect {label}",
 "сохранено": "saved",
 "убираю…": "removing…",
 ", ошибок: ": ", failed: ",
 "Раздел": "Section",
 "Имя папки, которую модуль создаст в коллекции: туда ляжет текст с диска": "The name of the folder the module creates in the collection: the text from the drive goes there",
 "Взять папку, в которой вы сейчас находитесь": "Take the folder you are in",
 "Собрать со всего диска": "Collect from the whole drive",
 "Удалить из коллекции всё, что модуль собрал с диска, и забыть это": "Remove from the collection everything the module collected from the drive, and forget it",
 "Удалить из коллекции всё, что собрано с диска? Оригиналы на диске останутся, а документы в коллекции — нет.": "Remove from the collection everything collected from the drive? The originals stay on the drive, the documents in the collection do not.",
 "идёт сбор: {done} из {total}": "a pass is running: {done} of {total}",
 "Копия файла «{name}» будет скачана в выбранную коллекцию и проиндексирована. На Диске файл остаётся на месте.": "A copy of the file «{name}» will be downloaded into the chosen collection and indexed. The file stays on the Drive.",
 "в поиске": "in search",
 "пропущено": "skipped",
 "не сканировано": "not scanned",
 "все файлы": "all files",
 "убрано вами": "removed by you",
 "описано моделью": "described by a model",
 "архив готов": "the archive is ready",
 "нет текста": "no text",
 "пусто": "empty",
 "Добавить папку «{name}» в коллекцию": "Add the folder «{name}» to a collection",
 "Добавить весь диск в коллекцию": "Add the whole drive to a collection",
 "Папка «{name}» → коллекция «{bucket}»": "Folder «{name}» → collection «{bucket}»",
 "Папка «{name}» → коллекция «{bucket}», папка «{sub}»": "Folder «{name}» → collection «{bucket}», folder «{sub}»",
 "Собирается вместе с «{name}» → коллекция «{bucket}»": "Collected together with «{name}» → collection «{bucket}»",
 "читаю диск… {done} из {total}": "reading the drive… {done} of {total}",
 "обновляется сама": "refreshes by itself",
 "обновляется вручную": "refreshed by hand",
 "документов: {n}": "documents: {n}",
 "последний сбор: {when}": "last pass: {when}",
 "Изменить": "Change",
 "Собрать сейчас": "Collect now",
 "Перечитать": "Read again",
 "Эта папка уже собиралась в «{bucket}» → «{sub}»: документов {matched} из {total}": "This folder was already collected into «{bucket}» → «{sub}»: {matched} of {total} documents",
 "Подключить": "Connect",
 "имя": "name",
 "корень коллекции": "the collection's root",
 "Ссылка переезжает текстом: страница заново не читается.": "A link moves as text: the page is not read again.",
 "Файл переносится вместе с описанием и расшифровкой, если они были.": "The file moves with its description and transcript, when there were any.",
 "подключено: документов {n}": "connected: {n} documents",
 "Папка в коллекции": "A folder in a collection",
 "Добавить папку в коллекцию": "Add a folder to a collection",
 "Текст документов уйдёт в коллекцию установки, оригиналы останутся на Диске. Повторный сбор не читает то, что не менялось.": "The text of the documents goes into a collection of the installation, the originals stay on the Drive. A second pass does not read what has not changed.",
 "папка на Диске": "folder on the Drive",
 "коллекция": "collection",
 "папка в коллекции": "folder in the collection",
 "сюда лягут тексты — папка создастся, если её нет": "the texts land here — the folder is created when it is not there",
 "обновление": "refresh",
 "раз в сутки, само": "once a day, by itself",
 "Убрать из коллекции": "Remove from the collection",
 "Добавить": "Add",
 "добавлено в коллекцию «{bucket}»": "added to the collection «{bucket}»",
 "Убрать «{name}» из коллекции «{bucket}»?\n\nДокументы, собранные из этой папки, будут удалены из коллекции. Оригиналы на Диске останутся.": "Remove «{name}» from the collection «{bucket}»?\n\nThe documents collected from this folder will be deleted from the collection. The originals stay on the Drive.",
 "убрано документов: {n}": "documents removed: {n}",
 ", ошибок: {n}": ", failures: {n}",
};

function t(text, values) {
  // One dictionary for the code and for the markup: EN holds what the script says, EN_STATIC what the
  // page says, and a key may live in either (01.12.2026 - a word added to the wrong half was silently
  // left in Russian).
  let out = text;
  if (lang === 'en') out = EN[text] !== undefined ? EN[text] : (EN_STATIC[text] !== undefined ? EN_STATIC[text] : text);
  // The values are filled in for both languages: a Russian sentence with {written} in it is a sentence
  // nobody can read either (01.12.2026).
  if (values) for (const k of Object.keys(values)) out = out.split('{' + k + '}').join(String(values[k]));
  return out;
}

// translateStatic walks the page: the markup's own words, the hints of its controls, and every piece
// a render adds later. The map is keyed by the Russian text, so an unknown string stays Russian
// instead of turning into a hole.
let translating = false;

function translateStatic(root) {
  if (lang !== 'en' || translating) return;
  translating = true;
  try {
    const walker = document.createTreeWalker(root || document.body, NodeFilter.SHOW_TEXT, {
      acceptNode(node) {
        const tag = node.parentElement ? node.parentElement.tagName : '';
        return (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TEXTAREA') ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT;
      },
    });
    const nodes = [];
    while (walker.nextNode()) nodes.push(walker.currentNode);
    for (const node of nodes) {
      const key = node.nodeValue.trim();
      if (key && EN_STATIC[key] !== undefined) {
        // Only a real change is written: assigning the same text back still counts as a character
        // mutation, and an observer that answers its own writes is an endless loop that pins the
        // tab (29.11.2026 - an identity entry '—' -> '—' did exactly that).
        const next = node.nodeValue.replace(key, EN_STATIC[key]);
        if (next !== node.nodeValue) node.nodeValue = next;
      }
    }
    for (const el of document.querySelectorAll('[title],[placeholder],[aria-label]')) {
      for (const attr of ['title', 'placeholder', 'aria-label']) {
        const value = el.getAttribute(attr);
        if (value && EN_STATIC[value] !== undefined && EN_STATIC[value] !== value) {
          el.setAttribute(attr, EN_STATIC[value]);
        }
      }
    }
    document.documentElement.lang = 'en';
  } finally {
    translating = false;
  }
}

// A render replaces whole blocks of markup; this keeps the words translated after it, without
// touching the code that builds them.
if (lang === 'en' && typeof MutationObserver !== 'undefined') {
  const observer = new MutationObserver(() => translateStatic());
  document.addEventListener('DOMContentLoaded', () => {
    translateStatic();
    observer.observe(document.body, { childList: true, subtree: true, characterData: true });
  });
}
/* i18n:end */

// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by an MIT-style license.
//
// The screen: the collections of the installation, every file of one with the state of the search,
// and a preview that shows a picture, the text the index holds, or the description of a picture.
//
// The files are not served by this module: they come from the installation's own /api/thumb and
// /api/file, which work at the machine and through the relay alike. The module only knows where the
// installation lives and carries the person's token to it (docs/MODULES.md).

const $ = (id) => document.getElementById(id)

const STATE = {
  indexed: { label: t('в поиске'), cls: 'state-indexed', color: 'var(--ok)' },
  skipped: { label: t('пропущено'), cls: 'state-skipped', color: 'var(--warn)' },
  excluded: { label: t('убрано'), cls: 'state-excluded', color: 'var(--bad)' },
  unscanned: { label: t('не сканировано'), cls: 'state-unscanned', color: 'var(--dim)' },
}

const REASON = {
  unsupported: t('формат не поддерживается'),
  audio: t('запись: текст добавляет расшифровка'),
  no_text: t('текста не найдено'),
  unchanged: t('не изменился'),
  excluded: t('исключён вами'),
}

const IMAGE = /\.(png|jpe?g|gif|webp|bmp|tiff?|avif|heic)$/i
const PAGE_LIMIT = 400

const state = {
  collections: [],
  bucket: '',
  files: [],
  counts: {},
  loadedAt: 0,
  filterState: '',
  folder: '',
  q: '',
  sort: 'name',
  view: 'list',
  selected: null,
  preview: null,
  media: { base: '', token: '' },
  person: { email: '', rights: [], may_write: true },
  shown: PAGE_LIMIT,
  loading: false,
  picked: new Set(),
  lastPicked: -1,
}

// ─── small helpers ──────────────────────────────────────────────────────

function esc(text) {
  return String(text == null ? '' : text)
    .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;').replace(/'/g, '&#39;')
}

function humanSize(n) {
  if (!n) return '—'
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ']
  let v = n, i = 0
  while (v >= 1024 && i < units.length - 1) { v /= 1024; i += 1 }
  return (v < 10 && i > 0 ? v.toFixed(1) : Math.round(v)) + ' ' + units[i]
}

function humanDate(iso) {
  if (!iso) return '—'
  const d = new Date(iso)
  if (isNaN(d)) return '—'
  const pad = (x) => String(x).padStart(2, '0')
  return pad(d.getDate()) + '.' + pad(d.getMonth() + 1) + '.' + String(d.getFullYear()).slice(2) +
    ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes())
}

function stateOf(doc) {
  return STATE[doc.state] || { label: doc.state || '—', cls: 'state-unscanned', color: 'var(--dim)' }
}

// kindLabel is the word in the corner of a card without a picture: "pdf", "md", "web".
function kindLabel(doc) {
  if (doc.kind === 'link') return 'web'
  const ext = ((doc.name || doc.path || '').match(/\.([a-z0-9]+)$/i) || [])[1]
  return ext ? ext.toLowerCase() : 'файл'
}

function isImage(doc) {
  // A page from the internet is not a picture, whatever its address ends with: a link has no bytes of
  // its own to show.
  if (doc.kind === 'link') return false
  return doc.kind === 'image' || IMAGE.test(doc.name || doc.path || '')
}

// The installation's own endpoints: a picture is asked of it, not of this module, because the module
// has no files of its own (api.go, media.go of anytext-gallery).
function installBase() {
  const b = new URL(document.baseURI)
  b.pathname = b.pathname.replace(/api\/module\/[^/]+\/?$/, '').replace(/\/+$/, '')
  return (b.origin + b.pathname).replace(/\/+$/, '')
}

function mediaBase() {
  return state.media.base || installBase()
}

function mediaQuery(params) {
  if (state.media.token) params.set('mt', state.media.token)
  return params
}

function thumbURL(doc, max) {
  const q = mediaQuery(new URLSearchParams({ bucket: state.bucket, doc: doc.key, max: String(max || 400) }))
  return mediaBase() + '/api/thumb?' + q.toString()
}

function fileURL(doc, download) {
  const q = mediaQuery(new URLSearchParams({ bucket: state.bucket, doc: doc.key }))
  return mediaBase() + '/api/file?' + q.toString() + (download ? '&download=1' : '')
}

let toastTimer = 0
function toast(text, kind) {
  const el = $('toast')
  el.textContent = text
  el.className = 'toast ' + (kind || '')
  el.hidden = false
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { el.hidden = true }, kind === 'bad' ? 7000 : 3500)
}

function progress(on) {
  $('progress').hidden = !on
}

// ─── talking to the module ──────────────────────────────────────────────

async function api(path, options) {
  const res = await fetch(path, options)
  const type = res.headers.get('content-type') || ''
  if (!type.includes('json')) {
    throw new Error(res.status + ' ' + res.statusText)
  }
  const data = await res.json()
  if (data && data.error) throw new Error(data.error)
  return data
}

async function post(path, body) {
  return api(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body || {}),
  })
}

// A permit for pictures lives ten minutes; one 401 is what its end looks like. The screen asks for a
// new one and reloads the picture that asked (anytext-gallery, 23.11.2026).
async function refreshPermit(doc) {
  try {
    const media = await api('api/signed?bucket=' + encodeURIComponent(state.bucket) +
      '&doc=' + encodeURIComponent(doc))
    if (media && media.token) {
      state.media = media
      return true
    }
  } catch (e) { /* the picture stays broken; the reason is said by the next action */ }
  return false
}

// ─── loading ────────────────────────────────────────────────────────────

async function loadState() {
  progress(true)
  try {
    const data = await api('api/state')
    state.collections = data.collections || []
    state.media = data.media || { base: '', token: '' }
    state.person = data.person || state.person
    drawCollections()
    const first = state.collections[0]
    if (first) await openCollection(first.id)
    else $('summary').textContent = t('в этой установке нет коллекций')
  } catch (e) {
    toast(t('установка не отвечает: ') + e.message, 'bad')
    $('summary').textContent = t('установка не отвечает')
  } finally {
    progress(false)
  }
}

async function openCollection(id) {
  if (!id) return
  state.bucket = id
  const bucket = state.collections.find((b) => b.id === id)
  $('collection-name').textContent = bucket ? bucket.name : id
  state.folder = ''
  state.selected = null
  state.picked.clear()
  state.lastPicked = -1
  state.shown = PAGE_LIMIT
  closePreview()
  await reload()
  drawCollections()
}

async function reload() {
  if (!state.bucket) return
  progress(true)
  state.loading = true
  try {
    const data = await api('api/files?bucket=' + encodeURIComponent(state.bucket))
    state.files = (data.documents || []).slice()
    state.counts = data.counts || {}
    state.loadedAt = Date.now()
    drawFolders()
    drawFilters()
    const wanted = new URLSearchParams(location.search).get('doc')
    if (wanted) {
      const doc = state.files.find((d) => d.key === wanted)
      if (doc) setTimeout(() => select(doc.key), 0)
    }
  } catch (e) {
    toast(t('не удалось прочитать коллекцию: ') + e.message, 'bad')
  } finally {
    state.loading = false
    progress(false)
    drawAll()
  }
}

// ─── drawing the left column ────────────────────────────────────────────

function drawCollections() {
  const box = $('collections')
  box.innerHTML = state.collections.map((b) => {
    const on = b.id === state.bucket ? ' on' : ''
    // The folders are shown with the collection: "why are there three files here" is answered by the
    // path, and a collection is a name over one or more folders of the disk.
    const folders = (b.folders || []).join(', ')
    const title = [b.description, folders].filter(Boolean).join(' · ')
    return '<div class="collection' + on + '" data-id="' + esc(b.id) + '" title="' + esc(title) + '">' +
      '<span class="name">' + esc(b.name || b.id) + '</span>' +
      (on && folders ? '<span class="path">' + esc(folders) + '</span>' : '') +
      '</div>'
  }).join('') || t('<div class="empty">коллекций нет</div>')
  box.querySelectorAll('.collection').forEach((el) => {
    el.onclick = () => { setSide(false); openCollection(el.dataset.id) }
  })

  drawFilters()
}

// drawFilters draws the state column: the counts of the whole collection and which of them is chosen.
// It is called after every reload as well - a scan changes the numbers, and a filter with yesterday's
// count is a filter that lies.
function drawFilters() {
  const filters = [
    { id: '', label: 'все файлы', color: 'var(--accent)', n: state.files.length },
    { id: 'indexed', label: 'в поиске', color: 'var(--ok)', n: state.counts.indexed || 0 },
    { id: 'skipped', label: 'пропущено', color: 'var(--warn)', n: state.counts.skipped || 0 },
    { id: 'excluded', label: 'убрано вами', color: 'var(--bad)', n: state.counts.excluded || 0 },
    { id: 'unscanned', label: 'не сканировано', color: 'var(--dim)', n: state.counts.unscanned || 0 },
  ]
  const fbox = $('filters')
  fbox.innerHTML = filters.map((f) => {
    const on = f.id === state.filterState ? ' on' : ''
    return '<div class="filter' + on + '" data-state="' + f.id + '">' +
      '<span class="dot" style="background:' + f.color + '"></span>' +
      '<span>' + esc(f.label) + '</span><span class="n">' + f.n + '</span></div>'
  }).join('')
  fbox.querySelectorAll('.filter').forEach((el) => {
    el.onclick = () => {
      state.filterState = el.dataset.state
      state.shown = PAGE_LIMIT
      drawFilters()
      drawAll()
    }
  })
}

function drawFolders() {
  const counts = new Map()
  for (const doc of state.files) {
    const folder = doc.folder || ''
    counts.set(folder, (counts.get(folder) || 0) + 1)
  }
  const rows = [...counts.entries()].sort((a, b) => a[0].localeCompare(b[0], 'ru'))
  const box = $('folders')
  box.innerHTML = rows.map(([folder, n]) => {
    const on = folder === state.folder ? ' on' : ''
    const short = folder.split(/[\\/]/).filter(Boolean).slice(-1)[0] || folder
    return '<div class="folder' + on + '" data-folder="' + esc(folder) + '" title="' + esc(folder) + '">' +
      esc(short) + ' <span class="n">' + n + '</span></div>'
  }).join('') || '<div class="empty">папок нет</div>'
  box.querySelectorAll('.folder').forEach((el) => {
    el.onclick = () => {
      setSide(false)
      state.folder = state.folder === el.dataset.folder ? '' : el.dataset.folder
      state.shown = PAGE_LIMIT
      drawFolders()
      drawAll()
    }
  })
}

// ─── drawing the list ───────────────────────────────────────────────────

function visibleFiles() {
  const q = state.q.trim().toLowerCase()
  let list = state.files.filter((d) => {
    if (state.filterState && d.state !== state.filterState) return false
    if (state.folder && d.folder !== state.folder) return false
    if (q && !((d.name || '') + ' ' + (d.path || '')).toLowerCase().includes(q)) return false
    return true
  })
  const by = {
    name: (a, b) => (a.name || '').localeCompare(b.name || '', 'ru'),
    size: (a, b) => (b.size || 0) - (a.size || 0),
    date: (a, b) => String(b.mod_time || '').localeCompare(String(a.mod_time || '')),
    state: (a, b) => String(a.state || '').localeCompare(String(b.state || '')) ||
      (a.name || '').localeCompare(b.name || '', 'ru'),
  }
  return list.sort(by[state.sort] || by.name)
}

function drawAll() {
  const list = visibleFiles()
  drawBulk(list)
  const shown = list.slice(0, state.shown)
  $('summary').textContent = list.length + ' из ' + state.files.length + ' файлов' +
    (state.filterState ? ' · фильтр: ' + stateOf({ state: state.filterState }).label : '') +
    (state.folder ? ' · папка: ' + state.folder : '')

  const box = $('list')
  if (!state.files.length) {
    box.className = 'list'
    box.innerHTML = '<div class="empty">' + (state.loading ? 'читаю коллекцию…' : 'в этой коллекции нет файлов') + '</div>'
    $('more').hidden = true
    return
  }
  if (!list.length) {
    box.className = 'list'
    box.innerHTML = '<div class="empty">ничего не подходит под фильтр</div>'
    $('more').hidden = true
    return
  }

  if (state.view === 'grid') {
    box.className = 'list grid'
    box.innerHTML = shown.map((doc, i) => cardHTML(doc, i)).join('')
  } else {
    box.className = 'list'
    box.innerHTML = shown.map((doc, i) => rowHTML(doc, i)).join('')
  }

  box.querySelectorAll('[data-key]').forEach((el) => {
    el.onclick = (ev) => {
      if (ev.target.closest('[data-tick]')) return
      select(el.dataset.key)
    }
  })
  box.querySelectorAll('[data-tick]').forEach((el) => {
    el.onclick = (ev) => {
      ev.stopPropagation()
      const key = el.dataset.tick
      const index = shown.findIndex((d) => d.key === key)
      if (ev.shiftKey && state.lastPicked >= 0) {
        const [from, to] = [state.lastPicked, index].sort((a, b) => a - b)
        for (let i = from; i <= to; i++) state.picked.add(shown[i].key)
      } else if (state.picked.has(key)) {
        state.picked.delete(key)
      } else {
        state.picked.add(key)
      }
      state.lastPicked = index
      drawAll()
    }
  })


  const more = $('more')
  if (list.length > shown.length) {
    more.hidden = false
    more.innerHTML = 'показано ' + shown.length + ' из ' + list.length +
      ' <button class="btn" id="more-btn">показать ещё ' + Math.min(PAGE_LIMIT, list.length - shown.length) + '</button>'
    $('more-btn').onclick = () => { state.shown += PAGE_LIMIT; drawAll() }
  } else {
    more.hidden = true
  }
}

function rowHTML(doc, index) {
  const st = stateOf(doc)
  const on = state.selected === doc.key ? ' on' : ''
  const ticked = state.picked.has(doc.key) ? ' checked' : ''
  const reason = doc.reason ? ' · ' + (REASON[doc.reason] || doc.reason) : ''
  return '<div class="row' + on + '" data-key="' + esc(doc.key) + '" role="listitem">' +
    '<input type="checkbox" class="tick" data-tick="' + esc(doc.key) + '" data-index="' + index + '"' + ticked + ' />' +
    '<span class="dot" style="background:' + st.color + '"></span>' +
    '<span class="chip ' + st.cls + '">' + esc(st.label) + '</span>' +
    '<span class="name">' + esc(doc.name) + '<span class="sub">' + esc(doc.folder) + reason + '</span></span>' +
    '<span class="size">' + humanSize(doc.size) + '</span>' +
    '<span class="date">' + humanDate(doc.mod_time) + '</span>' +
    '</div>'
}

function cardHTML(doc) {
  const st = stateOf(doc)
  const on = state.selected === doc.key ? ' on' : ''
  const thumb = isImage(doc)
    ? '<img loading="lazy" src="' + thumbURL(doc, 320) + '" alt="" data-permit="' + esc(doc.key) + '" />'
    : '<span class="kind">' + esc(kindLabel(doc)) + '</span>'
  const ticked = state.picked.has(doc.key) ? ' checked' : ''
  return '<div class="card' + on + (ticked ? ' picked' : '') + '" data-key="' + esc(doc.key) + '" role="listitem">' +
    '<input type="checkbox" class="tick" data-tick="' + esc(doc.key) + '"' + ticked + ' />' +
    '<div class="thumb">' + thumb + '</div>' +
    '<div class="meta"><span class="name" title="' + esc(doc.name) + '">' + esc(doc.name) + '</span>' +
    '<span class="sub"><span class="dot" style="width:7px;height:7px;border-radius:50%;background:' + st.color + '"></span>' +
    esc(st.label) + ' · ' + humanSize(doc.size) + '</span></div>' +
    '</div>'
}

// A picture that comes back 401 means the permit is over: ask for a new one and reload this picture
// once (an <img> carries no token, so the permit travels in its address).
document.addEventListener('error', async (e) => {
  const img = e.target
  if (!img || img.tagName !== 'IMG' || !img.dataset.permit) return
  const doc = state.files.find((d) => d.key === img.dataset.permit)
  if (!img.dataset.retried) {
    // The first failure is usually the permit: it lives ten minutes, and a picture loaded from the
    // cache outlives it. Ask for a new one and try the same picture once.
    img.dataset.retried = '1'
    if (await refreshPermit(img.dataset.permit)) {
      if (doc) img.src = img.src.replace(/mt=[^&]*/, 'mt=' + encodeURIComponent(state.media.token))
      return
    }
  }
  // The picture is really not there: a card says what kind of file it is instead of a torn icon.
  const thumb = img.closest('.card .thumb')
  if (thumb) {
    thumb.innerHTML = '<span class="kind">' + esc(doc ? kindLabel(doc) : 'файл') + '</span>'
  } else {
    img.replaceWith(document.createTextNode(doc ? 'превью недоступно: ' + doc.name : 'превью недоступно'))
  }
}, true)

// ─── the preview ────────────────────────────────────────────────────────

function select(key) {
  const doc = state.files.find((d) => d.key === key)
  if (!doc) return
  state.selected = key
  drawAll()
  openPreview(doc)
}

function closePreview() {
  state.preview = null
  $('preview').hidden = true
  $('preview-media').innerHTML = ''
  $('preview-body').innerHTML = ''
  $('preview-actions').innerHTML = ''
  document.querySelector('.shell').classList.remove('with-preview')
}

async function openPreview(doc) {
  const st = stateOf(doc)
  state.preview = doc
  $('preview').hidden = false
  document.querySelector('.shell').classList.add('with-preview')
  $('preview-title').textContent = doc.name
  $('preview-actions').innerHTML = ''
  $('preview-media').innerHTML = isImage(doc)
    ? '<img src="' + thumbURL(doc, 900) + '" alt="" data-permit="' + esc(doc.key) + '" data-big="1" />'
    : ''

  const meta =
    '<dl class="meta">' +
    '<dt>тип</dt><dd>' + esc(doc.kind || '—') + '</dd>' +
    '<dt>размер</dt><dd>' + humanSize(doc.size) + '</dd>' +
    '<dt>изменён</dt><dd>' + humanDate(doc.mod_time) + '</dd>' +
    '<dt>папка</dt><dd>' + esc(doc.folder || '—') + '</dd>' +
    '<dt>состояние</dt><dd class="' + st.cls + '">' + esc(st.label) +
    (doc.reason ? ' — ' + esc(REASON[doc.reason] || doc.reason) : '') + '</dd>' +
    '</dl>'
  $('preview-body').innerHTML = meta + '<div class="hint" style="margin-top:14px;color:var(--dim);font-size:12.5px">читаю текст из индекса…</div>'

  const buttons = []
  buttons.push(button('Открыть', () => window.open(fileURL(doc), '_blank', 'noopener')))
  buttons.push(button('Скачать', () => {
    const a = document.createElement('a')
    a.href = fileURL(doc, true)
    a.download = doc.name || 'file'
    document.body.appendChild(a)
    a.click()
    a.remove()
  }))
  if (doc.kind === 'text') {
    buttons.push(button('Править файл', () => editFile(doc)))
  }
  if (doc.state === 'excluded') {
    buttons.push(button('Вернуть в поиск', () => act('api/restore', doc, 'возвращён в поиск')))
  } else {
    buttons.push(button('Убрать из поиска', () => act('api/exclude', doc, 'убран из поиска, файл на месте')))
  }
  if (isImage(doc)) {
    buttons.push(button('Описать моделью', () => describe(doc), 'accent'))
  }
  buttons.push(button('Переименовать', () => renameDoc(doc)))
  buttons.push(button('Переместить', () => moveDoc(doc)))
  buttons.push(button('Удалить', () => deleteDoc(doc), 'danger'))
  $('preview-actions').innerHTML = buttons.join('')

  try {
    const txt = await api('api/text?bucket=' + encodeURIComponent(doc.bucket) +
      '&doc=' + encodeURIComponent(doc.key))
    $('preview-body').innerHTML = meta + textHTML(txt)
  } catch (e) {
    $('preview-body').innerHTML = meta +
      '<div class="hint" style="margin-top:14px;color:var(--bad)">текст не прочитался: ' + esc(e.message) + '</div>'
  }
}

function button(label, onClick, kind) {
  const id = 'b' + Math.random().toString(36).slice(2)
  pending[id] = onClick
  return '<button class="btn' + (kind === 'danger' ? ' danger' : kind === 'accent' ? ' accent' : '') +
    '" data-act="' + id + '">' + esc(label) + '</button>'
}

const pending = {}
document.addEventListener('click', (e) => {
  const el = e.target.closest('[data-act]')
  if (!el) return
  const fn = pending[el.dataset.act]
  if (fn) fn()
})

function textHTML(txt) {
  let html = ''
  const section = (title, kind, body) => {
    const id = 'e' + Math.random().toString(36).slice(2)
    pending[id] = () => editIndexText(state.preview, kind, body)
    // A word, not a pen: the glyph is not on every font, and an empty box reads as a broken screen.
    return '<h4>' + title + '<button class="pen" data-act="' + id + '" title="Править текст в поиске">править</button></h4>' +
      '<pre>' + esc(body) + '</pre>'
  }
  if (txt.description) {
    html += section('описание', 'description', txt.description)
  }
  if (txt.audio) {
    html += section('расшифровка', 'audio', txt.audio)
  }
  if (txt.text) {
    html += section('текст в поиске' + (txt.truncated ? ' (показан не весь)' : ''), 'text', txt.text)
  }
  if (!html) {
    html = '<div class="hint" style="margin-top:14px;color:var(--dim);font-size:12.5px">' +
      'в индексе нет текста этого файла</div>'
  }
  return html
}

// ─── actions ────────────────────────────────────────────────────────────

async function act(path, doc, done) {
  progress(true)
  try {
    await post(path, { bucket: doc.bucket, doc: doc.key })
    toast(doc.name + ': ' + done, 'good')
    await reload()
    const again = state.files.find((d) => d.key === doc.key)
    if (again) openPreview(again)
    else closePreview()
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

async function describe(doc) {
  progress(true)
  toast('описываю картинку моделью…')
  try {
    await post('api/describe', { bucket: doc.bucket, doc: doc.key })
    toast(doc.name + ': описан моделью', 'good')
    await reload()
    const again = state.files.find((d) => d.key === doc.key)
    if (again) openPreview(again)
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

async function scan() {
  if (!state.bucket) return
  const bucket = state.collections.find((b) => b.id === state.bucket)
  if (!confirm('Проиндексировать новое и изменённое в коллекции «' + (bucket ? bucket.name : state.bucket) + '»?')) return
  progress(true)
  toast('индексирую коллекцию…')
  try {
    const res = await post('api/scan', { bucket: state.bucket, mode: 'changed' })
    toast('просканировано ' + (res.scanned || 0) + ' · добавлено ' + (res.ingested || 0) +
      ' · без изменений ' + (res.unchanged || 0) + ' · не распознано ' + (res.skipped || 0), 'good')
    await reload()
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

// setSide opens or closes the left column on a phone. On a wide screen the column is always
// there and the button is not drawn, so the class does nothing.
function setSide(open) {
  const shell = document.querySelector('.shell')
  if (!shell) return
  shell.classList.toggle('side-open', !!open)
  const backdrop = $('side-backdrop')
  if (backdrop) backdrop.hidden = !open
  const btn = $('btn-side')
  if (btn) btn.setAttribute('aria-expanded', open ? 'true' : 'false')
}

// ─── wiring ─────────────────────────────────────────────────────────────

$('btn-side').onclick = () => setSide(!document.querySelector('.shell').classList.contains('side-open'))
$('side-backdrop').onclick = () => setSide(false)
$('btn-refresh').onclick = () => reload()
$('btn-scan').onclick = () => scan()
$('preview-close').onclick = () => { closePreview(); drawAll() }

$('q').oninput = (e) => {
  state.q = e.target.value
  state.shown = PAGE_LIMIT
  drawAll()
}

document.addEventListener('keydown', (e) => {
  // Delete removes what is marked, or the file the preview shows: the key a person presses without
  // looking for a button.
  if (e.key === 'Delete' && $('modal').hidden && !state.loading) {
    e.preventDefault()
    if (state.picked.size > 0) {
      bulk('delete')
      return
    }
    const doc = state.selected ? state.files.find((d) => d.key === state.selected) : null
    if (doc) deleteDoc(doc)
    return
  }
  if (e.key === '/' && document.activeElement !== $('q')) {
    e.preventDefault()
    $('q').focus()
  }
  if (e.key === 'Escape') {
    if (document.activeElement === $('q') && state.q) {
      $('q').value = ''
      state.q = ''
      drawAll()
    } else if (state.preview) {
      closePreview()
      drawAll()
    }
  }
})

document.querySelectorAll('#sort button').forEach((el) => {
  el.onclick = () => {
    state.sort = el.dataset.sort
    document.querySelectorAll('#sort button').forEach((b) => b.classList.toggle('on', b === el))
    drawAll()
  }
})
document.querySelectorAll('#view button').forEach((el) => {
  el.onclick = () => {
    state.view = el.dataset.view
    localStorage.setItem('explorer.view', state.view)
    document.querySelectorAll('#view button').forEach((b) => b.classList.toggle('on', b === el))
    drawAll()
  }
})

// A theme and a view can be asked for in the address: ?theme=dark, ?view=grid. The choice is kept, so
// a person who prefers one does not repeat it on every open.
function startOptions() {
  const params = new URLSearchParams(location.search)
  const stored = { theme: localStorage.getItem('explorer.theme'), view: localStorage.getItem('explorer.view') }
  const theme = params.get('theme') || stored.theme
  const view = params.get('view') || stored.view
  if (theme === 'dark' || theme === 'light') {
    document.documentElement.dataset.theme = theme
    localStorage.setItem('explorer.theme', theme)
  }
  if (view === 'grid' || view === 'list') {
    state.view = view
    localStorage.setItem('explorer.view', view)
    document.querySelectorAll('#view button').forEach((b) => b.classList.toggle('on', b.dataset.view === view))
  }
}


// A theme and a view can be asked for in the address: ?theme=dark, ?view=grid. The choice is kept, so
// a person who prefers one does not repeat it on every open.
function startOptions() {
  const params = new URLSearchParams(location.search)
  const theme = params.get('theme') || localStorage.getItem('explorer.theme')
  const view = params.get('view') || localStorage.getItem('explorer.view')
  if (theme === 'dark' || theme === 'light') {
    document.documentElement.dataset.theme = theme
    localStorage.setItem('explorer.theme', theme)
  }
  if (view === 'grid' || view === 'list') {
    state.view = view
    localStorage.setItem('explorer.view', view)
    document.querySelectorAll('#view button').forEach((b) => b.classList.toggle('on', b.dataset.view === view))
  }
}

// ─── the modal: one door for every question the screen asks ──────────────

let modalClose = null

function openModal(title, bodyHTML, actions) {
  $('modal-title').textContent = title
  $('modal-body').innerHTML = bodyHTML
  const foot = $('modal-foot')
  foot.innerHTML = ''
  for (const a of actions) {
    const el = document.createElement('button')
    el.className = 'btn ' + (a.kind || '')
    el.textContent = a.label
    el.onclick = () => a.onClick()
    foot.appendChild(el)
  }
  $('modal').hidden = false
  modalClose = () => { $('modal').hidden = true; $('modal-body').innerHTML = '' }
  const first = $('modal-body').querySelector('input, textarea, select')
  if (first) { first.focus(); if (first.select) first.select() }
}

function closeModal() {
  if (modalClose) modalClose()
  modalClose = null
}

$('modal-close').onclick = () => closeModal()
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && !$('modal').hidden) closeModal()
})

// ─── the three actions of a file: rename, move, delete ──────────────────

function renameDoc(doc) {
  openModal('Переименовать', '<p>Новое имя файла в папке ' + esc(doc.folder) + '</p>' +
    '<input id="f-name" value="' + esc(doc.name) + '" />', [
    { label: 'Отмена', onClick: () => closeModal() },
    { label: 'Переименовать', kind: 'primary', onClick: () => submitMove(doc, { folder: doc.folder, name: $('f-name').value }) },
  ])
}

// moveDoc asks where the document goes: another folder, another collection, or both. A link has no
// file, so it has no folder - the collection and the name are the whole question (11.12.2026).
function moveDoc(doc) {
  const isLink = doc.kind === 'link'
  const collections = (state.collections || []).map((b) =>
    '<option value="' + esc(b.id) + '"' + (b.id === doc.bucket ? ' selected' : '') + '>' +
    esc(b.name || b.id) + '</option>').join('')
  openModal(t('Переместить'),
    '<dl class="form">' +
    '<dt>' + esc(t('коллекция')) + '</dt><dd><select id="m-bucket">' + collections + '</select></dd>' +
    (isLink ? '' : '<dt>' + esc(t('папка в коллекции')) + '</dt><dd><select id="m-folder"></select></dd>') +
    '<dt>' + esc(t('имя')) + '</dt><dd><input id="m-name" value="' + esc(doc.name) + '" /></dd>' +
    '</dl>' +
    (isLink ? '<p class="hint">' + esc(t('Ссылка переезжает текстом: страница заново не читается.')) + '</p>' : '') +
    '<p class="hint">' + esc(t('Файл переносится вместе с описанием и расшифровкой, если они были.')) + '</p>',
    [
      { label: t('Отмена'), onClick: () => closeModal() },
      { label: t('Переместить'), kind: 'accent', onClick: () => submitMove(doc) },
    ])
  fillMoveFolders(doc, doc.bucket)
  if ($('m-bucket')) $('m-bucket').onchange = () => fillMoveFolders(doc, $('m-bucket').value)
}

// fillMoveFolders fills the folder list of the chosen collection: its roots, plus the folders its
// documents already live in (asking the installation for that collection's listing once).
async function fillMoveFolders(doc, bucketID) {
  const sel = $('m-folder')
  if (!sel) return
  const folders = new Set()
  const b = (state.collections || []).find((x) => x.id === bucketID)
  for (const f of (b && b.folders) || []) folders.add(f)
  if (bucketID === state.bucket) {
    for (const d of state.files) if (d.folder && d.kind !== 'link') folders.add(d.folder)
  } else {
    try {
      const list = await api('api/files?bucket=' + encodeURIComponent(bucketID))
      for (const d of (list.documents || [])) if (d.folder && d.kind !== 'link') folders.add(d.folder)
    } catch (e) { /* the roots of the collection are enough to move a file into it */ }
  }
  const list = [...folders].sort((a, z) => a.localeCompare(z, 'ru'))
  sel.innerHTML = list.length
    ? list.map((f) => '<option value="' + esc(f) + '"' + (f === doc.folder ? ' selected' : '') + '>' + esc(f) + '</option>').join('')
    : '<option value="">' + esc(t('корень коллекции')) + '</option>'
}

// collectionFolders answers the folders a file of this collection may live in: the collection's own
// roots and every folder the listing has shown, which is where a person wants to put a file.
function collectionFolders() {
  const out = new Set()
  const bucket = state.collections.find((b) => b.id === state.bucket)
  for (const f of (bucket && bucket.folders) || []) out.add(f)
  // A link has no folder on the disk: its "folder" is the word the screen groups links under, and a
  // file cannot be moved into a word.
  for (const d of state.files) if (d.folder && d.kind !== 'link') out.add(d.folder)
  return [...out].sort((a, b) => a.localeCompare(b, 'ru'))
}

async function submitMove(doc, asked) {
  // Two dialogs end here: "Переименовать" (folder and name only) and "Переместить" (collection, folder,
  // name). The fields of a dialog that is not on the screen are not read.
  const pick = asked || {}
  const bucket = pick.bucket || ($('m-bucket') ? $('m-bucket').value : doc.bucket)
  const folder = pick.folder !== undefined ? pick.folder : ($('m-folder') ? $('m-folder').value : '')
  const name = pick.name !== undefined ? pick.name.trim() : ($('m-name') ? $('m-name').value.trim() : doc.name)
  closeModal()
  progress(true)
  try {
    const body = { bucket: doc.bucket, doc: doc.key, folder, name }
    if (bucket !== doc.bucket) body.to_bucket = bucket
    const res = await post('api/move', body)
    const into = bucket !== doc.bucket ? ' → ' + bucketTitle(bucket) : ''
    toast(doc.name + ': ' + (res.moved ? t('перемещён') + into : t('имя не изменилось')), 'good')
    // The target collection owns the text of a moved file: its scan is the one that indexes it.
    if (res.moved) await scanQuiet(res.scan && res.bucket ? res.bucket : state.bucket)
    state.selected = null
    closePreview()
    await reload()
    await loadState()
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

function deleteDoc(doc) {
  openModal(t('Удалить файл'), t('<p>Файл будет удалён с диска, а документ — из поиска. Это не отмена.</p>') +
    '<p style="color:var(--text)"><b>' + esc(doc.name) + '</b><br />' + esc(doc.folder) + '</p>', [
    { label: t('Отмена'), onClick: () => closeModal() },
    { label: t('Удалить'), kind: 'danger', onClick: () => submitDelete(doc) },
  ])
}

async function submitDelete(doc) {
  closeModal()
  progress(true)
  try {
    await post('api/delete', { bucket: doc.bucket, doc: doc.key })
    toast(doc.name + t(': удалён'), 'good')
    state.selected = null
    state.picked.delete(doc.key)
    closePreview()
    await reload()
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

// ─── editing: the text the search holds, and the file itself ─────────────

function editIndexText(doc, kind, current) {
  const titles = { text: t('Текст в поиске'), description: t('Описание'), audio: t('Расшифровка') }
  openModal(t('Править: ') + (titles[kind] || kind), '<p>' + esc(doc.name) + '</p>' +
    '<textarea id="f-text">' + esc(current) + '</textarea>' +
    t('<p>Эти слова будет находить поиск. Сам файл не меняется.</p>'), [
    { label: t('Отмена'), onClick: () => closeModal() },
    { label: t('Сохранить'), kind: 'primary', onClick: () => submitText(doc, kind, $('f-text').value) },
  ])
}

async function submitText(doc, kind, text) {
  closeModal()
  progress(true)
  try {
    await post('api/save', { bucket: doc.bucket, doc: doc.key, kind, text })
    toast(doc.name + t(': сохранено'), 'good')
    await reload()
    const again = state.files.find((d) => d.key === doc.key)
    if (again) openPreview(again)
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

// editFile opens the file itself: a markdown note, a text file, a draft. The window edits the index
// text the same way; this one writes the file, because a file manager is expected to.
async function editFile(doc) {
  progress(true)
  try {
    const raw = await api('api/raw?bucket=' + encodeURIComponent(doc.bucket) + '&doc=' + encodeURIComponent(doc.key))
    openModal(t('Править файл: ') + doc.name, '<textarea id="f-text">' + esc(raw.text) + '</textarea>' +
      t('<p>Сохраняется в файл ') + esc(doc.path || doc.name) + t(' и переиндексируется.</p>'), [
      { label: t('Отмена'), onClick: () => closeModal() },
      { label: t('Сохранить'), kind: 'primary', onClick: () => submitFile(doc, $('f-text').value) },
    ])
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

async function submitFile(doc, text) {
  closeModal()
  progress(true)
  try {
    await post('api/save', { bucket: doc.bucket, doc: doc.key, kind: 'file', text })
    toast(doc.name + t(': файл сохранён'), 'good')
    await scanQuiet()
    await reload()
    const again = state.files.find((d) => d.key === doc.key)
    if (again) openPreview(again)
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

// scanQuiet indexes the new and changed files without a question: the person already said what he
// wants by moving or saving a file.
async function scanQuiet(bucket) {
  try {
    await post('api/scan', { bucket: bucket || state.bucket, mode: 'changed' })
  } catch (e) { /* the answer of the move is what matters; a failed scan shows on the next refresh */ }
}

// ─── selection and group actions ────────────────────────────────────────

function pickedDocs() {
  return state.files.filter((d) => state.picked.has(d.key))
}

function drawBulk(list) {
  const n = state.picked.size
  $('bulkbar').hidden = n === 0
  if (n) $('bulk-count').textContent = t('выбрано ') + n
  list = list || visibleFiles()
  const box = $('pick-all')
  const all = list.length > 0 && list.every((d) => state.picked.has(d.key))
  box.checked = all
  box.indeterminate = !all && n > 0
  box.disabled = list.length === 0
}

const BULK_DONE = {
  exclude: t('убрано из поиска'),
  restore: t('возвращено в поиск'),
  describe: t('описано моделью'),
  move: t('перемещено'),
  delete: t('удалено с диска'),
}

async function bulk(action) {
  if (action === 'clear') {
    state.picked.clear()
    state.lastPicked = -1
    drawAll()
    return
  }
  const docs = pickedDocs()
  if (!docs.length) return
  if (action === 'zip') {
    await downloadZip(docs)
    return
  }
  // Two actions ask a question first: where to put the files, and whether to really erase them.
  if (action === 'move') {
    const folders = collectionFolders()
    openModal(t('Переместить ') + docs.length + t(' файлов'),
      t('<p>Куда положить выбранные файлы. Имена останутся прежними.</p>') +
      '<select id="f-folder">' + folders.map((f) =>
        '<option value="' + esc(f) + '">' + esc(f) + '</option>').join('') + '</select>', [
        { label: t('Отмена'), onClick: () => closeModal() },
        { label: t('Переместить'), kind: 'primary', onClick: () => runBulk('move', $('f-folder').value) },
      ])
    return
  }
  if (action === 'delete') {
    openModal(t('Удалить ') + docs.length + t(' файлов'),
      t('<p>Файлы будут удалены с диска, документы — из поиска. Это не отмена.</p>') +
      '<p style="color:var(--text)">' + docs.slice(0, 12).map((d) => esc(d.name)).join('<br />') +
      (docs.length > 12 ? t('<br />… и ещё ') + (docs.length - 12) : '') + '</p>', [
        { label: t('Отмена'), onClick: () => closeModal() },
        { label: t('Удалить'), kind: 'danger', onClick: () => runBulk('delete') },
      ])
    return
  }
  await runBulk(action)
}

// runBulk is the request itself, once the question (if any) is answered.
async function runBulk(action, folder) {
  const docs = pickedDocs()
  if (!docs.length) return
  closeModal()
  progress(true)
  toast(t('выполняю: ') + docs.length + t(' файлов…'))
  try {
    const res = await post('api/bulk', {
      action, bucket: state.bucket, docs: docs.map((d) => d.key), folder: folder || '',
    })
    const bad = (res.failed || []).length
    toast(BULK_DONE[action] + ': ' + (res.done || 0) + (bad ? t(', ошибок ') + bad : ''), bad ? 'bad' : 'good')
    state.picked.clear()
    state.lastPicked = -1
    // A move changes the addresses the index knows: the new ones come from a scan, not from a guess.
    if (action === 'move') await scanQuiet()
    state.selected = null
    closePreview()
    await reload()
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

// downloadZip asks the module for one archive of the chosen files: twenty separate "save as" dialogs
// is not a download, it is a chore.
async function downloadZip(docs) {
  progress(true)
  toast(t('собираю архив из ') + docs.length + t(' файлов…'))
  try {
    const res = await fetch('api/zip', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ bucket: state.bucket, docs: docs.map((d) => d.key) }),
    })
    if (!res.ok || !(res.headers.get('content-type') || '').includes('zip')) {
      const data = await res.json().catch(() => ({}))
      throw new Error(data.error || ('HTTP ' + res.status))
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'anytext-' + state.bucket + '.zip'
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(url), 30000)
    toast(t('архив готов'), 'good')
  } catch (e) {
    toast(e.message, 'bad')
  } finally {
    progress(false)
  }
}

$('pick-all').onchange = (e) => {
  const list = visibleFiles().slice(0, state.shown)
  if (e.target.checked) list.forEach((d) => state.picked.add(d.key))
  else list.forEach((d) => state.picked.delete(d.key))
  drawAll()
}

document.querySelectorAll('[data-bulk]').forEach((el) => {
  el.onclick = () => bulk(el.dataset.bulk)
})

// ─── adding files ───────────────────────────────────────────────────────

async function uploadFiles(files) {
  const list = [...(files || [])]
  if (!list.length || !state.bucket) return
  progress(true)
  toast(t('добавляю файлов: ') + list.length + '…')
  const form = new FormData()
  for (const f of list) form.append('file', f, f.name)
  try {
    const res = await fetch('api/upload?bucket=' + encodeURIComponent(state.bucket), { method: 'POST', body: form })
    const data = await res.json()
    if (data.error) throw new Error(data.error)
    const saved = (data.saved || []).length
    const failed = (data.failed || []).length
    toast(t('добавлено ') + saved + (failed ? t(', ошибок ') + failed : '') + t(' — индексирую…'), failed ? 'bad' : 'good')
    if (saved) {
      await post('api/scan', { bucket: state.bucket, mode: 'changed' })
      await reload()
    }
  } catch (e) {
    toast(t('не удалось добавить: ') + e.message, 'bad')
  } finally {
    progress(false)
    $('file-input').value = ''
  }
}

$('btn-upload').onclick = () => $('file-input').click()
$('file-input').onchange = (e) => uploadFiles(e.target.files)

// Drag and drop: a person with the files in hand should not have to find a dialog.
let dragDepth = 0
const listArea = document.querySelector('.content')
listArea.addEventListener('dragenter', (e) => {
  if (!state.bucket || ![...(e.dataTransfer?.types || [])].includes('Files')) return
  dragDepth += 1
  $('drop').hidden = false
})
listArea.addEventListener('dragleave', () => {
  dragDepth = Math.max(0, dragDepth - 1)
  if (!dragDepth) $('drop').hidden = true
})
listArea.addEventListener('dragover', (e) => {
  if (state.bucket) e.preventDefault()
})
listArea.addEventListener('drop', (e) => {
  e.preventDefault()
  dragDepth = 0
  $('drop').hidden = true
  uploadFiles(e.dataTransfer?.files)
})


// ─── drives ─────────────────────────────────────────────────────────────
/* The second section of the window: the drives a person connected. A collection is an index of
   files, a drive is a place where the files lie, and the copy between them is an explicit act - that
   is why they are two sections and not one tree (docs/MODULES.md in anytext-gui). */
const drive = {
  mode: 'collections',
  provider: 'gdrive',
  label: 'Диск',
  configured: false,
  connected: false,
  account: '',
  note: '',
  path: [{ id: '', name: 'Диск' }],
  entries: [],
  loading: false,
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

function driveLabelOf(st) {
  return st.label || 'Диск'
}

function drivePathText() {
  return '/' + drive.path.map((p) => p.name).join('/')
}

// setMode switches the two sections: the collections keep their state, the drives read theirs when
// the section is opened for the first time.
function setMode(mode) {
  drive.mode = mode
  const drives = mode === 'drives'
  document.querySelectorAll('#mode button').forEach((b) => b.classList.toggle('on', b.dataset.mode === mode))
  $('drives').hidden = !drives
  document.querySelector('.side').hidden = drives
  document.querySelector('.shell').classList.toggle('no-side', drives)
  $('list').hidden = drives
  $('more').hidden = true
  $('bulkbar').hidden = true
  document.querySelector('.toolbar').hidden = drives
  // The header's collection buttons add files, reload a collection and scan it: none of the three
  // means anything while the person looks at a drive (09.12.2026).
  for (const id of ['btn-upload', 'btn-refresh', 'btn-scan', 'collection-name']) {
    const el = $(id)
    if (el) el.hidden = drives
  }
  $('preview').hidden = true
  document.querySelector('.shell').classList.remove('with-preview')
  // The section travels in the address: a reload, a bookmark or a link to the drives keeps the
  // person where they were instead of dropping them among the collections.
  try {
    const target = drives ? '#drives' : '#collections'
    if (location.hash !== target) history.replaceState(null, '', target)
  } catch (e) { /* an older browser: the section still switches */ }
  if (drives) loadDrives()
}

async function loadDrives() {
  try {
    const data = await api('api/disks')
    const st = (data.providers || []).find((p) => p.id === drive.provider) || {}
    drive.configured = !!st.configured
    drive.connected = !!st.connected
    drive.account = st.account || ''
    drive.note = st.error || ''
    drive.label = driveLabelOf(st)
  } catch (e) {
    drive.configured = false
    drive.note = e.message
  }
  drawDrives()
  if (drive.connected) {
    await driveStatus()
    await openDrive()
  }
}

function drawDrives() {
  const head = $('drive-head')
  const crumbs = $('drive-crumbs')
  const box = $('drive-list')

  if (!drive.configured) {
    head.innerHTML = ''
    crumbs.innerHTML = ''
    box.innerHTML = '<div class="empty">' + esc(drive.note || t('диск не настроен')) + '</div>'
    return
  }

  if (!drive.connected) {
    head.innerHTML = '<button class="btn accent" id="drive-connect">' + esc(t('Подключить {label}', { label: drive.label })) + '</button>' +
      (drive.note ? '<span class="who">' + esc(drive.note) + '</span>' : '')
    crumbs.innerHTML = ''
    box.innerHTML = '<div class="drive-note">' + esc(t('Диск подключается один раз: Google спросит разрешение на чтение файлов, и после этого они появятся здесь. Файл попадает в коллекцию только по вашему действию.')) + '</div>' +
      '<div class="drive-manual">' +
      '<div class="drive-note">' + esc(t('Если окно AnyText открыто на другом компьютере, страница 127.0.0.1 там не откроется — вставьте адрес из строки браузера целиком, и подключение завершится здесь.')) + '</div>' +
      '<input id="drive-code" type="url" placeholder="http://127.0.0.1:…/oauth/callback?code=…" />' +
      '<button class="btn" id="drive-code-ok">' + esc(t('Подключить по адресу')) + '</button>' +
      '</div>'
    $('drive-connect').onclick = connectDrive
    $('drive-code-ok').onclick = finishManual
    return
  }

  head.innerHTML = '<span class="who">' + esc(drive.account || t('подключено')) + '</span>' +
    '<button class="btn" id="drive-refresh">' + esc(t('Перечитать')) + '</button>'
  $('drive-refresh').onclick = () => openDrive()

  crumbs.innerHTML = drive.path.map((p, i) =>
    (i ? '<span class="sep">/</span>' : '') +
    '<button data-crumb="' + i + '">' + esc(p.name) + '</button>').join('')
  crumbs.querySelectorAll('[data-crumb]').forEach((el) => {
    el.onclick = () => {
      drive.path = drive.path.slice(0, Number(el.dataset.crumb) + 1)
      openDrive()
    }
  })

  if (drive.loading) {
    box.innerHTML = '<div class="empty">' + esc(t('читаю диск…')) + '</div>'
    return
  }
  if (!drive.entries.length) {
    box.innerHTML = '<div class="empty">' + (drive.note ? esc(drive.note) : esc(t('здесь пусто'))) + '</div>'
    return
  }
  box.innerHTML = drive.entries.map(driveRow).join('')
  box.querySelectorAll('[data-id]').forEach((el) => {
    el.onclick = () => {
      const entry = drive.entries.find((e) => e.id === el.dataset.id)
      if (!entry) return
      if (entry.dir) {
        drive.path.push({ id: entry.id, name: entry.name })
        openDrive()
      } else {
        previewDrive(entry)
      }
    }
  })
}

function driveRow(e) {
  const icon = e.dir ? '▣' : (e.mime && e.mime.indexOf('image/') === 0 ? '▤' : '▢')
  const kind = e.export_as ? '<span class="native">' +
    esc(t(e.export_as === 'text/csv' ? 'таблица Google' : 'документ Google')) + '</span>' : ''
  return '<div class="row" data-id="' + esc(e.id) + '" role="listitem">' +
    '<span class="icon">' + icon + '</span>' +
    '<span class="name">' + esc(e.name) + kind + '</span>' +
    '<span class="size">' + (e.dir ? '' : humanSize(e.size)) + '</span>' +
    '<span class="date">' + humanDate(e.modified) + '</span>' +
    '</div>'
}

async function openDrive() {
  const here = drive.path[drive.path.length - 1]
  drive.loading = true
  drawDrives()
  try {
    const data = await api('api/disks/list?provider=' + encodeURIComponent(drive.provider) +
      '&id=' + encodeURIComponent(here.id) +
      '&path=' + encodeURIComponent(drivePathText()))
    drive.entries = data.entries || []
    drive.note = ''
  } catch (e) {
    drive.entries = []
    drive.note = e.message
    toast(e.message, 'bad')
  } finally {
    drive.loading = false
    drawDrives()
    drawSourceLine()
  }
}

// connectDrive sends the person to Google in another window and waits for the token: the consent is
// theirs to give, and the section asks the module until it appears.
async function connectDrive() {
  try {
    const { url } = await post('api/disks/auth', { provider: drive.provider })
    window.open(url, '_blank', 'noopener')
    toast(t('подтвердите доступ в браузере…'))
    for (let i = 0; i < 60; i++) {
      await sleep(3000)
      const data = await api('api/disks')
      const st = (data.providers || []).find((p) => p.id === drive.provider) || {}
      if (st.connected) {
        toast(t('диск подключён: {account}', { account: st.account || '' }), 'good')
        drive.path = [{ id: '', name: drive.label }]
        await loadDrives()
        return
      }
    }
    toast(t('доступ не подтверждён'), 'bad')
  } catch (e) {
    toast(e.message, 'bad')
  }
}

// finishManual closes the flow with the code from the address bar: the browser of the person and
// the machine of the installation are not always the same computer.
async function finishManual() {
  const input = $('drive-code')
  const address = (input && input.value || '').trim()
  if (!address) return
  try {
    const res = await post('api/disks/code', { provider: drive.provider, url: address })
    toast(t('диск подключён: {account}', { account: res.account || '' }), 'good')
    drive.path = [{ id: '', name: drive.label }]
    await loadDrives()
  } catch (e) {
    toast(e.message, 'bad')
  }
}

function driveRawURL(entry) {
  return 'api/disks/raw?provider=' + encodeURIComponent(drive.provider) +
    '&id=' + encodeURIComponent(entry.id) +
    '&name=' + encodeURIComponent(entry.name || '') +
    (entry.size ? '&size=' + entry.size : '')
}

async function previewDrive(entry) {
  $('preview').hidden = false
  document.querySelector('.shell').classList.add('with-preview')
  $('preview-title').textContent = entry.name
  const isImage = entry.mime && entry.mime.indexOf('image/') === 0
  $('preview-media').innerHTML = isImage
    ? '<img src="' + driveRawURL(entry) + '" alt="" />'
    : ''

  const meta =
    '<dl class="meta">' +
    '<dt>' + esc(t('тип')) + '</dt><dd>' + esc(entry.export_as || entry.mime || '—') + '</dd>' +
    '<dt>' + esc(t('размер')) + '</dt><dd>' + humanSize(entry.size) + '</dd>' +
    '<dt>' + esc(t('изменён')) + '</dt><dd>' + humanDate(entry.modified) + '</dd>' +
    '<dt>' + esc(t('путь')) + '</dt><dd>' + esc((entry.path || '') + '/' + entry.name) + '</dd>' +
    '<dt>' + esc(t('в AnyText')) + '</dt><dd>' + esc(t(entry.export_as ? 'текст по запросу' : 'копии нет')) + '</dd>' +
    '</dl>'
  $('preview-body').innerHTML = meta

  const actions = []
  if (entry.web) actions.push(button(t('Открыть в Google'), () => window.open(entry.web, '_blank', 'noopener')))
  if (!entry.export_as) actions.push(button(t('В коллекцию…'), () => saveToCollection(entry), 'accent'))
  if (!entry.export_as) actions.push(button(t('Скачать'), () => downloadDrive(entry)))
  $('preview-actions').innerHTML = actions.join('')

  // A Google document has no bytes of its own: what can be read is its exported text.
  if (entry.export_as) {
    try {
      const { text } = await api('api/disks/text?provider=' + encodeURIComponent(drive.provider) +
        '&id=' + encodeURIComponent(entry.id))
      $('preview-body').innerHTML = meta + '<div class="drive-preview"><pre>' + esc(text || t('(пусто)')) + '</pre></div>'
      $('preview-actions').innerHTML = actions.concat(
        button(t('В коллекцию…'), () => saveToCollection(entry), 'accent')).join('')
    } catch (e) {
      $('preview-body').innerHTML = meta +
        '<div class="drive-note" style="color:var(--bad)">' + esc(t('текст не прочитался: ')) + esc(e.message) + '</div>'
    }
  }
}

function downloadDrive(entry) {
  const a = document.createElement('a')
  a.href = driveRawURL(entry)
  a.download = entry.name || 'file'
  document.body.appendChild(a)
  a.click()
  a.remove()
}

// saveToCollection is the bridge between the two sections: a copy of the file goes into the
// collection the person names, and the search picks it up from there.
function saveToCollection(entry) {
  if (!state.collections.length) {
    toast(t('в этой установке нет коллекций'), 'bad')
    return
  }
  const options = state.collections.map((b) =>
    '<option value="' + esc(b.id) + '">' + esc(b.name) + '</option>').join('')
  openModal(t('В коллекцию'),
    '<p>' + esc(t('Копия файла «{name}» будет скачана в выбранную коллекцию и проиндексирована. На Диске файл остаётся на месте.', { name: entry.name })) + '</p>' +
    '<select id="save-bucket">' + options + '</select>',
    [
      { label: t('Отмена'), onClick: closeModal },
      { label: t('Скопировать'), kind: 'accent', onClick: async () => {
          const bucket = $('save-bucket').value
          closeModal()
          progress(true)
          try {
            const res = await post('api/disks/save', {
              provider: drive.provider, id: entry.id, name: entry.name, bucket,
            })
            toast(t('сохранено: {n}', { n: res.saved }) + (res.warning ? ' (' + res.warning + ')' : ''), res.warning ? 'bad' : 'good')
          } catch (e) {
            toast(e.message, 'bad')
          } finally {
            progress(false)
          }
        } },
    ])
}

document.querySelectorAll('#mode button').forEach((b) => {
  b.onclick = () => setMode(b.dataset.mode)
})

// A link to the drives opens the drives: #drives is what a person can paste into a message.
if (location.hash === '#drives') setMode('drives')

// The last line of the file: nothing else waits for it.
translateStatic()

startOptions()

loadState()


// --- a folder of the drive feeds a collection ------------------------------------------------

// The whole feature is one sentence under the breadcrumbs: this folder is (or is not) feeding a
// collection, and here is the button that says so. The form appears only when a person asks for it,
// because a form standing open at the bottom of a file list is a form nobody reads (09.12.2026).

const drives = { status: null };

// driveStatus reads the list of what is added and redraws the line. It is called when the section
// opens, after every change, and while a pass runs.
async function driveStatus() {
  try {
    drives.status = await api('api/disksync');
  } catch (e) {
    drives.status = { sources: [] };
  }
  drawSourceLine();
  return drives.status;
}

// sourceOf answers the source of a folder, or the nearest one above it: a folder inside an added
// folder is collected together with it, and the screen must say so instead of offering to add it again.
function sourceOf(folderID) {
  const list = (drives.status && drives.status.sources) || [];
  const own = list.find((s) => s.folder === folderID) || null;
  if (own) return { source: own, own: true };
  for (let i = drive.path.length - 2; i >= 0; i--) {
    const above = list.find((s) => s.folder === drive.path[i].id);
    if (above) return { source: above, own: false };
  }
  return { source: null, own: false };
}

function bucketTitle(id) {
  const c = (state.collections || []).find((b) => b.id === id);
  return c && c.name ? c.name : id;
}

function drawSourceLine() {
  const box = $('drive-source');
  if (!box) return;
  if (!drive.connected) {
    box.innerHTML = '';
    return;
  }
  const here = drive.path[drive.path.length - 1] || { id: '', name: 'Диск' };
  const found = sourceOf(here.id);
  const src = found.source;
  const running = (drives.status && drives.status.running && drives.status.folder === (src && src.folder)) || false;

  if (!src) {
    const label = here.id
      ? t('Добавить папку «{name}» в коллекцию', { name: here.name })
      : t('Добавить весь диск в коллекцию');
    box.className = 'drive-source empty-source';
    box.innerHTML = '<button class="btn accent" id="src-add">' + esc(label) + '</button>' +
      '<div class="src-adopt" id="src-adopt"></div>';
    $('src-add').onclick = () => sourceForm(null);
    // The record of what was collected can be lost (the single-source file of 0.6.0 did exactly
    // that), so before offering to collect a folder again the module looks for its documents.
    lookForAdoption(here.id, here.name);
    return;
  }

  box.className = 'drive-source';
  let line = '';
  if (found.own) {
    line = src.subfolder
      ? t('Папка «{name}» → коллекция «{bucket}», папка «{sub}»',
          { name: src.folder_name || here.name, bucket: bucketTitle(src.bucket), sub: src.subfolder })
      : t('Папка «{name}» → коллекция «{bucket}»',
          { name: src.folder_name || here.name, bucket: bucketTitle(src.bucket) });
  } else {
    const parent = drive.path.find((p) => p.id === src.folder);
    line = t('Собирается вместе с «{name}» → коллекция «{bucket}»',
      { name: parent ? parent.name : (src.folder_name || ''), bucket: bucketTitle(src.bucket) });
  }
  let detail = '';
  if (running) {
    detail = t('читаю диск… {done} из {total}', { done: drives.status.done || 0, total: drives.status.total || 0 });
  } else {
    const parts = [src.enabled ? t('обновляется сама') : t('обновляется вручную')];
    if (src.documents) parts.push(t('документов: {n}', { n: src.documents }));
    if (src.last_run) parts.push(t('последний сбор: {when}', { when: src.last_run }));
    detail = parts.join(' · ');
  }
  if (src.last_error) detail += ' · ' + src.last_error;

  const buttons = [];
  if (found.own) {
    buttons.push('<button class="btn" id="src-update"' + (running ? ' disabled' : '') + '>' + esc(t('Собрать сейчас')) + '</button>');
    buttons.push('<button class="btn" id="src-edit">' + esc(t('Изменить')) + '</button>');
  }
  box.innerHTML = '<div class="src-line"><span class="src-text">' + esc(line) + '</span>' +
    '<span class="src-actions">' + buttons.join('') + '</span></div>' +
    '<div class="src-detail">' + esc(detail) + '</div>';

  if ($('src-update')) $('src-update').onclick = () => runSource(src.folder);
  if ($('src-edit')) $('src-edit').onclick = () => sourceForm(src);
}

// looked remembers what the module found per drive folder, so moving up and down the tree does not
// scan the collections again.
const looked = {};

function lookForAdoption(folderID, folderName) {
  const box = $('src-adopt');
  if (!box) return;
  if (!folderID) {
    box.innerHTML = '';
    return;
  }
  const render = (candidates) => {
    const el = $('src-adopt');
    if (!el) return;
    if (!candidates || !candidates.length) {
      el.innerHTML = '';
      return;
    }
    const c = candidates[0];
    el.innerHTML = '<div class="src-line">' +
      '<span class="src-text">' +
      esc(t('Эта папка уже собиралась в «{bucket}» → «{sub}»: документов {matched} из {total}',
        { bucket: c.bucket_name || c.bucket, sub: c.subfolder, matched: c.matched, total: c.total })) +
      '</span><span class="src-actions"><button class="btn" id="src-adopt-go">' + esc(t('Подключить')) + '</button></span></div>';
    $('src-adopt-go').onclick = () => adoptFolder(c, folderID, folderName);
  };
  if (looked[folderID]) {
    render(looked[folderID]);
    return;
  }
  render([]);
  api('api/disksync/look?folder=' + encodeURIComponent(folderID))
    .then((data) => {
      looked[folderID] = data.candidates || [];
      render(looked[folderID]);
    })
    .catch(() => { looked[folderID] = []; });
}

// adoptFolder connects a folder to the collection that already holds its documents: no second pass,
// no duplicates, and the line becomes the normal one with «Собрать сейчас» and «Изменить».
async function adoptFolder(candidate, folderID, folderName) {
  try {
    const r = await postJSON('api/disksync/adopt', {
      folder: folderID, folder_name: folderName, bucket: candidate.bucket, subfolder: candidate.subfolder,
    });
    toast(t('подключено: документов {n}', { n: r.adopted }), 'good');
    await driveStatus();
  } catch (e) {
    toast(e.message, 'bad');
  }
}

// runSource starts a pass and follows it: the line shows the files read, and the collection is read
// again when the pass ends, because the folder list counts what the pass brought.
async function runSource(folder) {
  try {
    await postJSON('api/disksync/run', { folder });
    watchSource();
  } catch (e) {
    toast(e.message, 'bad');
  }
}

let sourceWatch = null;
function watchSource() {
  if (sourceWatch) return;
  sourceWatch = setInterval(async () => {
    const s = await api('api/disksync').catch(() => null);
    if (!s) return;
    drives.status = s;
    drawSourceLine();
    if (s.running) return;
    clearInterval(sourceWatch);
    sourceWatch = null;
    await reload();
    await loadState();
    drawSourceLine();
  }, 1500);
}

// sourceForm is the only place a folder is added or changed: one window, two fields, one button.
function sourceForm(src) {
  const here = drive.path[drive.path.length - 1] || { id: '', name: 'Диск' };
  const folderID = src ? src.folder : (here.id || '');
  const folderName = src ? (src.folder_name || here.name) : here.name;
  const collections = state.collections || [];
  if (!collections.length) {
    toast(t('в этой установке нет коллекций'), 'bad');
    return;
  }
  const options = collections.map((b) =>
    '<option value="' + esc(b.id) + '"' + (src && src.bucket === b.id ? ' selected' : '') + '>' +
    esc(b.name || b.id) + (b.name && b.name !== b.id ? ' (' + esc(b.id) + ')' : '') + '</option>').join('');
  const sub = src ? src.subfolder : (here.id ? here.name : 'с диска');

  openModal(src ? t('Папка в коллекции') : t('Добавить папку в коллекцию'),
    '<p class="muted">' + esc(t('Текст документов уйдёт в коллекцию установки, оригиналы останутся на Диске. Повторный сбор не читает то, что не менялось.')) + '</p>' +
    '<dl class="form">' +
    '<dt>' + esc(t('папка на Диске')) + '</dt><dd><b>' + esc(folderName || t('весь диск')) + '</b></dd>' +
    '<dt>' + esc(t('коллекция')) + '</dt><dd><select id="src-bucket">' + options + '</select></dd>' +
    '<dt>' + esc(t('папка в коллекции')) + '</dt><dd><input id="src-sub" value="' + esc(sub) + '" />' +
    '<span class="hint">' + esc(t('сюда лягут тексты — папка создастся, если её нет')) + '</span></dd>' +
    '<dt>' + esc(t('обновление')) + '</dt><dd><label class="check"><input type="checkbox" id="src-on"' +
    (src && src.enabled ? ' checked' : '') + ' /> ' + esc(t('раз в сутки, само')) + '</label></dd>' +
    '</dl>',
    [
      { label: t('Отмена'), onClick: closeModal },
      ...(src ? [{ label: t('Убрать из коллекции'), kind: 'danger', onClick: () => removeSource(src) }] : []),
      { label: src ? t('Сохранить') : t('Добавить'), kind: 'accent', onClick: () => saveSource(folderID, folderName, !!src) },
    ]);
}

async function saveSource(folderID, folderName, editing) {
  const bucket = $('src-bucket').value;
  const subfolder = $('src-sub').value.trim() || 'с диска';
  const enabled = $('src-on').checked;
  closeModal();
  try {
    await postJSON('api/disksync', {
      provider: 'gdrive',
      folder: folderID,
      folder_name: folderName,
      bucket,
      subfolder,
      enabled,
    });
    await driveStatus();
    // One button does both: the choice is stored and the first pass starts at once. A person who
    // pressed "Добавить" expects the documents to appear, not to press a second button.
    await runSource(folderID);
    if (!editing) toast(t('добавлено в коллекцию «{bucket}»', { bucket: bucketTitle(bucket) }), 'good');
  } catch (e) {
    toast(e.message, 'bad');
  }
}

async function removeSource(src) {
  const answer = confirm(t('Убрать «{name}» из коллекции «{bucket}»?\n\nДокументы, собранные из этой папки, будут удалены из коллекции. Оригиналы на Диске останутся.',
    { name: src.folder_name || src.folder, bucket: bucketTitle(src.bucket) }));
  if (!answer) return;
  closeModal();
  try {
    const r = await postJSON('api/disksync/remove', { folder: src.folder });
    toast(t('убрано документов: {n}', { n: r.removed }) + (r.failed ? t(', ошибок: {n}', { n: r.failed }) : ''),
      r.failed ? 'bad' : 'good');
    await driveStatus();
    await reload();
    await loadState();
  } catch (e) {
    toast(e.message, 'bad');
  }
}

// postJSON is the module's own POST: api() answers with the parsed body of any method.
// postJSON is the module's own POST: api() answers with the parsed body of any method.
// postJSON is the module's own POST: api() answers with the parsed body of any method.
async function postJSON(path, body) {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok || data.error) throw new Error(data.error || ('HTTP ' + res.status));
  return data;
}
