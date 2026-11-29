// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// emptyDir answers a folder with no credentials in it.
func emptyDir(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

// configured answers a folder with an OAuth client and a token that is good for an hour.
func configured(t *testing.T, tokenFile bool) string {
	t.Helper()
	dir := t.TempDir()
	oauth := map[string]string{"client_id": "test-client", "client_secret": "test-secret"}
	data, _ := json.Marshal(oauth)
	if err := os.WriteFile(filepath.Join(dir, "oauth.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if tokenFile {
		tok := map[string]any{
			"access_token":  "test-token",
			"refresh_token": "test-refresh",
			"token_type":    "Bearer",
			"expiry":        time.Now().Add(time.Hour).Format(time.RFC3339),
		}
		data, _ := json.Marshal(tok)
		if err := os.WriteFile(filepath.Join(dir, gdriveID+"-token.json"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A module without an OAuth client is not a broken module: the screen has to say "not configured"
// instead of showing an empty drive.
func TestStatesWithoutClient(t *testing.T) {
	d := newDisks(emptyDir(t))
	list := d.statesOf(context.Background())
	if len(list) != 1 || list[0].ID != gdriveID {
		t.Fatalf("ожидался один провайдер gdrive: %+v", list)
	}
	if list[0].Configured {
		t.Error("без oauth.json провайдер не должен считаться настроенным")
	}
	if !strings.Contains(list[0].Error, "не настроен") {
		t.Errorf("нет объяснения для человека: %q", list[0].Error)
	}
}

// A client without a token means "not connected", and the person is told to connect it.
func TestStatesWithoutToken(t *testing.T) {
	d := newDisks(configured(t, false))
	list := d.statesOf(context.Background())
	if !list[0].Configured {
		t.Fatal("клиент есть, провайдер должен быть настроен")
	}
	if list[0].Connected {
		t.Error("без токена диск не подключён")
	}
	if !strings.Contains(list[0].Error, "не подключён") {
		t.Errorf("нет объяснения: %q", list[0].Error)
	}
}

// A token is a key to somebody's drive: it is written with the rights of the person only.
func TestTokenIsPrivate(t *testing.T) {
	dir := t.TempDir()
	d := newDisks(dir)
	if err := d.saveToken(gdriveID, map[string]string{"access_token": "x"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, gdriveID+"-token.json"))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("права на токен: %o, нужны 600", mode)
	}
}

// The redirect is a loopback address that the system chose: a desktop OAuth client accepts any port,
// and a fixed one would collide with whatever else runs on the machine.
func TestListenAnswersLoopback(t *testing.T) {
	d := newDisks(t.TempDir())
	address, err := d.listen(gdriveID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(address, "http://127.0.0.1:") || !strings.HasSuffix(address, "/oauth/callback") {
		t.Fatalf("не тот адрес возврата: %s", address)
	}
	// A second call answers the same listener: the flow the person started is the one that finishes.
	again, err := d.listen(gdriveID)
	if err != nil || again != address {
		t.Fatalf("второй вызов дал %q (%v), ожидался %q", again, err, address)
	}
	d.mu.Lock()
	l := d.listeners[gdriveID]
	d.mu.Unlock()
	_ = l.Close()
}

// The list of a folder: folders first, native documents marked as exportable, everything else with
// its bytes.
func TestGDriveList(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/files") {
			t.Errorf("неожиданный путь: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("q"); !strings.Contains(got, "'root' in parents") {
			t.Errorf("запрос без родителя: %q", got)
		}
		_, _ = w.Write([]byte(`{"files":[
			{"id":"1","name":"b.txt","mimeType":"text/plain","size":"12","modifiedTime":"2026-11-01T10:00:00Z"},
			{"id":"2","name":"Договоры","mimeType":"application/vnd.google-apps.folder"},
			{"id":"3","name":"Смета","mimeType":"application/vnd.google-apps.spreadsheet"}
		]}`))
	}))
	defer ts.Close()

	d := newDisks(configured(t, true))
	g := newGDrive(d)
	g.base = ts.URL

	list, err := g.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("ожидалось три записи: %+v", list)
	}
	if !list[0].Dir || list[0].Name != "Договоры" {
		t.Errorf("папки должны идти первыми: %+v", list[:1])
	}
	var sheet Entry
	for _, e := range list {
		if e.ID == "3" {
			sheet = e
		}
	}
	if sheet.ExportAs != "text/csv" {
		t.Errorf("таблица Google должна экспортироваться в csv: %+v", sheet)
	}
	if sheet.Native {
		t.Error("таблица Google не имеет своих байтов — Native должен быть false")
	}
	var file Entry
	for _, e := range list {
		if e.ID == "1" {
			file = e
		}
	}
	if file.Size != 12 || !file.Native || file.ExportAs != "" {
		t.Errorf("обычный файл разобран неверно: %+v", file)
	}
}

// A person who may only read the collections is not shown the owner's drive.
func TestDisksStateRefusesReaders(t *testing.T) {
	a := &app{disks: newDisks(t.TempDir())}
	req := httptest.NewRequest(http.MethodGet, "/api/disks", nil)
	req.Header.Set("X-AnyText-Rights", "read")
	rec := httptest.NewRecorder()
	a.disksState(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("код ответа %d, ожидался 403", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "владельцем") {
		t.Errorf("отказ без объяснения: %s", rec.Body.String())
	}
}

// The owner at the machine gets the list of providers even when nothing is configured.
func TestDisksStateForOwner(t *testing.T) {
	a := &app{disks: newDisks(t.TempDir())}
	rec := httptest.NewRecorder()
	a.disksState(rec, httptest.NewRequest(http.MethodGet, "/api/disks", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("код ответа %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "gdrive") {
		t.Errorf("в ответе нет провайдера: %s", rec.Body.String())
	}
}
