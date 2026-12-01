// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"io"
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
