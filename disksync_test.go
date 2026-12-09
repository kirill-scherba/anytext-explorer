// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDrive is a drive of three files in two folders, with one native document.
type fakeDrive struct{}

func (fakeDrive) ID() string                              { return "fake" }
func (fakeDrive) Label() string                           { return "Fake" }
func (fakeDrive) Account(context.Context) (string, error) { return "person@example.com", nil }
func (fakeDrive) Root(context.Context) (Entry, error) {
	return Entry{ID: "", Name: "root", Dir: true}, nil
}
func (fakeDrive) Open(context.Context, string) (io.ReadCloser, string, error) {
	return io.NopCloser(strings.NewReader("")), "text/plain", nil
}
func (fakeDrive) Text(context.Context, string) (string, error) { return "", nil }
func (fakeDrive) List(_ context.Context, id string) ([]Entry, error) {
	switch id {
	case "":
		return []Entry{
			{ID: "f1", Name: "Договоры", Dir: true},
			{ID: "d1", Name: "Заметки", Native: true, Modified: "2026-11-30T10:00:00Z"},
		}, nil
	case "f1":
		return []Entry{
			{ID: "p1", Name: "Акт.pdf", Modified: "2026-11-29T10:00:00Z"},
			{ID: "t1", Name: "список.txt", Modified: "2026-11-28T10:00:00Z"},
		}, nil
	}
	return nil, nil
}

// TestWalkDriveFlattensTheTree: a document deep in the drive gets a name that says where it was, and
// two files of the same name in different folders do not collide.
func TestWalkDriveFlattensTheTree(t *testing.T) {
	entries, err := walkDrive(context.Background(), fakeDrive{}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("файлов: %d (%+v)", len(entries), entries)
	}
	names := map[string]string{}
	for _, e := range entries {
		names[e.ID] = syncName(e)
	}
	if names["p1"] != "Договоры · Акт.md" {
		t.Fatalf("имя акта: %q", names["p1"])
	}
	if names["d1"] != "Заметки.md" {
		t.Fatalf("имя заметки: %q", names["d1"])
	}
}

// TestSyncDocumentKeepsTheSource: the text in the collection says where it came from, so a person can
// open the original on the drive.
func TestSyncDocumentKeepsTheSource(t *testing.T) {
	doc := syncDocument(Entry{Name: "Акт.pdf", Path: "Договоры/Акт.pdf", Modified: "2026-11-29T10:00:00Z",
		Web: "https://drive.google.com/file/d/p1"}, "текст акта")
	for _, want := range []string{"# Акт.pdf", "Договоры/Акт.pdf", "2026-11-29", "https://drive", "текст акта"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("в документе нет %q:\n%s", want, doc)
		}
	}
}

// TestTextExtension: a file that is text by itself is read as is; anything else goes to the
// installation's extractor.
func TestTextExtension(t *testing.T) {
	for _, name := range []string{"a.txt", "b.md", "c.CSV", "d.json"} {
		if !textExtension(name) {
			t.Fatalf("%s должен читаться как текст", name)
		}
	}
	for _, name := range []string{"a.pdf", "b.docx", "c.xlsx", "d.png"} {
		if textExtension(name) {
			t.Fatalf("%s не текст", name)
		}
	}
}

// TestLooksLikeID: a name a person types ("Dustland") must not be sent to Drive as a file id.
func TestLooksLikeID(t *testing.T) {
	for _, id := range []string{"1AbCdEfGhIjKlMnOpQrStUvWxYz012345", "0B1c2D3e4F5g6H7i8J9k"} {
		if !looksLikeID(id) {
			t.Fatalf("%q должен считаться идентификатором", id)
		}
	}
	for _, name := range []string{"Dustland", "Мои документы", "a b", "", ".", "short"} {
		if looksLikeID(name) {
			t.Fatalf("%q не идентификатор", name)
		}
	}
}

// TestResolveDriveFolderByName: "Dustland" finds the folder of that name at the root of the drive.
func TestResolveDriveFolderByName(t *testing.T) {
	id, err := resolveDriveFolder(context.Background(), namedDrive{}, "Dustland")
	if err != nil || id != "fld-1" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	if _, err := resolveDriveFolder(context.Background(), namedDrive{}, "Нет такой"); err == nil {
		t.Fatal("отсутствующая папка найдена")
	}
}

// namedDrive has one folder at its root.
type namedDrive struct{ fakeDrive }

func (namedDrive) List(_ context.Context, id string) ([]Entry, error) {
	if id == "" {
		return []Entry{{ID: "fld-1", Name: "Dustland", Dir: true}}, nil
	}
	return nil, nil
}

// TestFoldername: the folder name a document carries may be a bare name or a path with either slash.
func TestFoldername(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"\u0441 \u0434\u0438\u0441\u043a\u0430", "\u0441 \u0434\u0438\u0441\u043a\u0430"},
		{"todo/\u0441 \u0434\u0438\u0441\u043a\u0430", "\u0441 \u0434\u0438\u0441\u043a\u0430"},
		{"todo\\\u0441 \u0434\u0438\u0441\u043a\u0430/", "\u0441 \u0434\u0438\u0441\u043a\u0430"},
		{"/home/kirill/todo/\u0441 \u0434\u0438\u0441\u043a\u0430", "\u0441 \u0434\u0438\u0441\u043a\u0430"},
		{"", ""},
	} {
		if got := foldername(c.in); got != c.want {
			t.Fatalf("foldername(%q)=%q, \u0436\u0434\u0430\u043b\u0438 %q", c.in, got, c.want)
		}
	}
}

// TestDocKey: doc.delete wants the collection, the folder of the collection and the path inside it -
// the file system path the upload answers deletes nothing.
func TestDocKey(t *testing.T) {
	app, done := newTestApp(t)
	defer done()
	key, err := app.install.DocKey(context.Background(), "", "docs", "/data/docs/\u0441 \u0434\u0438\u0441\u043a\u0430/\u0410\u043a\u0442.md")
	if err != nil || key != "docs/docs/\u0441 \u0434\u0438\u0441\u043a\u0430/\u0410\u043a\u0442.md" {
		t.Fatalf("key=%q err=%v", key, err)
	}
	if _, err := app.install.DocKey(context.Background(), "", "docs", "/elsewhere/\u0444\u0430\u0439\u043b.md"); err == nil {
		t.Fatal("\u0444\u0430\u0439\u043b \u0432\u043d\u0435 \u043a\u043e\u043b\u043b\u0435\u043a\u0446\u0438\u0438 \u043f\u043e\u043b\u0443\u0447\u0438\u043b \u043a\u043b\u044e\u0447")
	}
}

// ─── the sources of a drive: a list, not one choice ─────────────────────────

// writeSync puts a file where loadSync looks for it.
func writeSync(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sync.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A file written before 0.7.0 holds one source at the top level. It has to become the first entry of
// the list, with the manifest of what that pass brought - otherwise a person loses the documents that
// are already in the collection.
func TestLoadSyncMigratesTheSingleSource(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	writeSync(t, dir, `{"enabled":true,"provider":"gdrive","folder":"F1","folder_name":"Dustland",
		"bucket":"todo","subfolder":"с диска","files":{"A":{"name":"Акт.md","key":"todo/с диска/Акт.md"}}}`)

	st := loadSync()
	if len(st.sources) != 1 {
		t.Fatalf("ожидался один источник, получено %d", len(st.sources))
	}
	src := st.sources[0]
	if src.Folder != "F1" || src.Bucket != "todo" || !src.Enabled {
		t.Errorf("источник разобран неверно: %+v", src)
	}
	if _, ok := src.Files["A"]; !ok {
		t.Error("манифест потерян при переносе")
	}
}

// Adding a second folder must not touch the first: that was the whole complaint about the old form.
func TestUpsertKeepsOtherSources(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	st := loadSync()
	if err := st.upsert(syncConfig{Folder: "F1", FolderName: "Dustland", Bucket: "todo", Subfolder: "с диска"}); err != nil {
		t.Fatal(err)
	}
	if err := st.upsert(syncConfig{Folder: "F2", FolderName: "images", Bucket: "images", Subfolder: "с диска"}); err != nil {
		t.Fatal(err)
	}
	status := st.status()
	if len(status.Sources) != 2 {
		t.Fatalf("ожидалось два источника: %+v", status.Sources)
	}
	if status.Sources[0].Bucket != "todo" || status.Sources[1].Bucket != "images" {
		t.Errorf("источники перепутаны: %+v", status.Sources)
	}
}

// Changing the place of an existing folder keeps its manifest: the documents are already there, and a
// second pass must not read them all again.
func TestUpsertKeepsManifest(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	st := loadSync()
	if err := st.upsert(syncConfig{Folder: "F1", Bucket: "todo", Subfolder: "с диска"}); err != nil {
		t.Fatal(err)
	}
	st.setFile("F1", "A", syncFile{Name: "Акт.md", Key: "todo/с диска/Акт.md"})
	if err := st.upsert(syncConfig{Folder: "F1", Bucket: "todo", Subfolder: "с диска", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	src, ok := st.readSource("F1")
	if !ok || len(src.Files) != 1 || !src.Enabled {
		t.Fatalf("после изменения настройки потерян манифест или флаг: %+v", src)
	}
}

// Removing one folder forgets only it; the other keeps its manifest.
func TestRemoveTakesOneSourceOnly(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	st := loadSync()
	_ = st.upsert(syncConfig{Folder: "F1", Bucket: "todo"})
	_ = st.upsert(syncConfig{Folder: "F2", Bucket: "images"})
	st.setFile("F1", "A", syncFile{Name: "Акт.md"})
	st.setFile("F2", "B", syncFile{Name: "План.md"})

	gone, ok := st.remove("F1")
	if !ok || gone.Folder != "F1" {
		t.Fatalf("источник не удалён: %+v", gone)
	}
	if _, still := st.readSource("F1"); still {
		t.Error("удалённый источник остался в списке")
	}
	if src, still := st.readSource("F2"); !still || len(src.Files) != 1 {
		t.Error("чужой источник пострадал при удалении")
	}
	// And the list is what a restart reads.
	if again := loadSync(); len(again.sources) != 1 || again.sources[0].Folder != "F2" {
		t.Errorf("после перезапуска список неверен: %+v", again.sources)
	}
}

// The file on disk keeps the new shape, so a restart does not migrate anything.
func TestSaveWritesTheList(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	st := loadSync()
	_ = st.upsert(syncConfig{Folder: "F1", Bucket: "todo"})
	data, err := os.ReadFile(filepath.Join(dir, "sync.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"sources"`) {
		t.Errorf("файл записан в старом виде: %s", data)
	}
}

// A pass remembers what it wrote per source: two folders with files of the same name must not fight
// over one manifest entry.
func TestManifestIsPerSource(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	st := loadSync()
	_ = st.upsert(syncConfig{Folder: "F1", Bucket: "todo"})
	_ = st.upsert(syncConfig{Folder: "F2", Bucket: "images"})
	st.setFile("F1", "A", syncFile{Name: "Акт.md", Chars: 10})
	st.setFile("F2", "A", syncFile{Name: "Акт.md", Chars: 99})
	one, _ := st.readSource("F1")
	two, _ := st.readSource("F2")
	if one.Files["A"].Chars != 10 || two.Files["A"].Chars != 99 {
		t.Errorf("манифесты перепутаны: %+v / %+v", one.Files, two.Files)
	}
}

// Adoption gives its own manifest, and a form that changes only the switch must not wipe it: that
// mistake collected seventeen documents a second time on 09.12.2026.
func TestUpsertKeepsGivenManifest(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANYTEXT_DISKS_DIR", dir)
	st := loadSync()
	_ = st.upsert(syncConfig{Folder: "F1", Bucket: "todo"})
	// Adoption: the manifest comes from the documents already in the collection.
	_ = st.upsert(syncConfig{Folder: "F1", Bucket: "todo", Files: map[string]syncFile{
		"A": {Name: "Акт.md", Key: "todo/с диска/Акт.md"},
	}})
	src, _ := st.readSource("F1")
	if len(src.Files) != 1 {
		t.Fatalf("манифест подключения потерян: %+v", src.Files)
	}
	// The form: no manifest in the request, the stored one stays.
	_ = st.upsert(syncConfig{Folder: "F1", Bucket: "todo", Enabled: true})
	src, _ = st.readSource("F1")
	if len(src.Files) != 1 || !src.Enabled {
		t.Fatalf("форма стёрла манифест: %+v", src)
	}
}
