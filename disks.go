// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

// disks.go — the drives a person connects to this module: Google Drive today, the same shape for
// another drive tomorrow.
//
// A drive is a place, not an index: the collections of the installation stay where they are, and the
// screen gains a second section that shows the files of a connected drive as they are. Copying a
// folder into a collection is a separate, explicit act (docs/MODULES.md in anytext-gui).
//
// The credentials live in the person's own folder, never in the module and never in this repository:
//
//	<config>/teonet/anytext/disks/oauth.json    {"client_id":"…","client_secret":"…"}
//	<config>/teonet/anytext/disks/<id>-token.json    the OAuth token, mode 600
//
// The OAuth flow is the installed-application one: the browser goes to Google, and Google returns to
// http://127.0.0.1:<port>/oauth/callback, a listener this module opens for the length of the flow.
// A desktop client may use any loopback port, so no fixed port has to be reserved on the machine.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Entry is one row of a drive: a folder or a file. It is the same shape for every provider, so the
// screen does not learn the differences between Google and anybody else.
type Entry struct {
	// ID is the provider's own identifier of the file (a Drive file id, for example).
	ID string `json:"id"`
	// Name is the file name, Path is the folder path from the drive root ("/Договоры/2026"), so the
	// screen can show where a search result lies without a second request.
	Name     string `json:"name"`
	Path     string `json:"path"`
	Dir      bool   `json:"dir"`
	Size     int64  `json:"size,omitempty"`
	Modified string `json:"modified,omitempty"`
	Mime     string `json:"mime,omitempty"`
	// Native is false for a document the drive does not store as bytes (a Google Doc, a Sheet, a
	// Slide): it can be exported to text but not downloaded as a file.
	Native bool `json:"native"`
	// ExportAs is the text form the drive offers for a native document ("text/plain", "text/csv").
	ExportAs string `json:"export_as,omitempty"`
	// Thumb is an address of a small picture, when the provider has one without asking for bytes.
	Thumb string `json:"thumb,omitempty"`
	// Web is where a person opens the file in the provider's own interface.
	Web string `json:"web,omitempty"`
}

// Provider is one connected drive. A provider owns its token and knows nothing about the screen.
type Provider interface {
	// ID is the path segment ("gdrive"); Label is what the screen shows.
	ID() string
	Label() string
	// Account answers the address the drive is connected as, or an error when it is not connected.
	Account(ctx context.Context) (string, error)
	// List answers the children of one folder; an empty id means the root of the drive.
	List(ctx context.Context, id string) ([]Entry, error)
	// Root answers the entry of the drive root, so the screen can show its name.
	Root(ctx context.Context) (Entry, error)
	// Open answers the bytes of a file and its content type. A native document answers its exported
	// text instead.
	Open(ctx context.Context, id string) (io.ReadCloser, string, error)
	// Text answers the text a native document exports to, for indexing and for the preview.
	Text(ctx context.Context, id string) (string, error)
}

// disks is the registry of providers and the place the credentials come from.
type disks struct {
	dir string

	mu        sync.Mutex
	cfg       disksConfig
	listeners map[string]net.Listener
	states    map[string]string // last error of a provider, so the screen can say what went wrong
	// redirects keeps the address of the flow that was handed to the browser. It is needed twice:
	// the token exchange has to name the same address, and a person who reaches the module through
	// the relay sees the loopback page fail on their own machine - the code then comes from the
	// address in their browser instead of from the listener (29.11.2026).
	redirects map[string]string
}

// disksConfig is the OAuth client of the module: one client per installation of AnyText, created by
// us in Google Cloud, not by the person.
type disksConfig struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// newDisks answers the registry for the folder the credentials live in.
func newDisks(dir string) *disks {
	return &disks{
		dir:       dir,
		listeners: map[string]net.Listener{},
		states:    map[string]string{},
		redirects: map[string]string{},
	}
}

// configDir is where the module keeps what belongs to the person: the OAuth client and the tokens.
// It follows the installation's own folder, so a person who moved the data folder keeps the drives.
func configDir() string {
	if v := strings.TrimSpace(os.Getenv("ANYTEXT_DISKS_DIR")); v != "" {
		return v
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "teonet", "anytext", "disks")
}

// loadConfig reads the OAuth client. A missing file is not an error of the program: it is a module
// without a configured client, which the screen reports in one sentence.
func (d *disks) loadConfig() error {
	data, err := os.ReadFile(filepath.Join(d.dir, "oauth.json"))
	if err != nil {
		return fmt.Errorf("нет файла %s: %v", filepath.Join(d.dir, "oauth.json"), err)
	}
	var cfg disksConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("файл oauth.json не читается: %v", err)
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return errors.New("в oauth.json нужны client_id и client_secret")
	}
	d.mu.Lock()
	d.cfg = cfg
	d.mu.Unlock()
	return nil
}

// tokenPath is the token of one provider.
func (d *disks) tokenPath(id string) string {
	return filepath.Join(d.dir, id+"-token.json")
}

// saveToken stores a token with the rights of the person only: a token is a key to somebody's drive.
func (d *disks) saveToken(id string, tok any) error {
	data, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d.dir, 0o700); err != nil {
		return err
	}
	path := d.tokenPath(id)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

// provider answers one provider by its id, or nil when the id is unknown.
func (d *disks) provider(id string) Provider {
	switch id {
	case "gdrive":
		return newGDrive(d)
	}
	return nil
}

// providers lists the drives this module knows, connected or not.
func (d *disks) providers() []Provider {
	return []Provider{newGDrive(d)}
}

// state is what the screen needs for the section "Drives": one row per provider.
type disksState struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Connected bool   `json:"connected"`
	Account   string `json:"account,omitempty"`
	Error     string `json:"error,omitempty"`
	// Configured is false when the module has no OAuth client at all: the person then sees "the
	// installation is not configured", not "the drive failed".
	Configured bool `json:"configured"`
}

// states answers the state of every known provider. An error of one provider never hides another.
func (d *disks) statesOf(ctx context.Context) []disksState {
	configured := d.loadConfig() == nil
	out := []disksState{}
	for _, p := range d.providers() {
		st := disksState{ID: p.ID(), Label: p.Label(), Configured: configured}
		if !configured {
			st.Error = "OAuth-клиент не настроен"
			out = append(out, st)
			continue
		}
		account, err := p.Account(ctx)
		if err != nil {
			st.Error = err.Error()
		} else {
			st.Connected = account != ""
			st.Account = account
		}
		d.mu.Lock()
		if st.Error == "" {
			st.Error = d.states[p.ID()]
		}
		d.mu.Unlock()
		out = append(out, st)
	}
	return out
}

// setError remembers the last failure of a provider, so a screen opened later still says what
// happened instead of showing an empty folder.
func (d *disks) setError(id, msg string) {
	d.mu.Lock()
	d.states[id] = msg
	d.mu.Unlock()
}

// callbackPage is what the person sees in the browser after agreeing: the flow ends here, and the
// window they came from is where the drive appears.
const callbackPage = `<!doctype html><html lang="ru"><head><meta charset="utf-8">
<title>AnyText — доступ получен</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:36rem;margin:4rem auto;padding:0 1rem;color:#222}
.ok{color:#1a7f37}</style></head><body>
<h1 class="ok">Доступ получен</h1>
<p>Вернитесь в окно AnyText — диск уже подключён. Эту страницу можно закрыть.</p>
</body></html>`

// listen opens the loopback listener of the flow. A desktop OAuth client accepts any loopback port,
// so the address is asked from the system and forgotten as soon as the token is stored.
func (d *disks) listen(id string) (string, error) {
	d.mu.Lock()
	if _, ok := d.listeners[id]; ok {
		redirect := d.redirects[id]
		d.mu.Unlock()
		return redirect, nil
	}
	d.mu.Unlock()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	d.mu.Lock()
	d.listeners[id] = l
	d.mu.Unlock()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/oauth/callback", l.Addr().(*net.TCPAddr).Port)
	d.mu.Lock()
	d.redirects[id] = redirect
	d.mu.Unlock()
	return redirect, nil
}

// redirect answers the address of the flow that was handed to the browser.
func (d *disks) redirect(id string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.redirects[id]
}

// serve answers the callback of one provider on its own listener and closes it afterwards: a receiver
// that stays open would be a second door into the module.
func (d *disks) serve(id, redirect string, finish func(ctx context.Context, code string) (string, error)) error {
	d.mu.Lock()
	l, ok := d.listeners[id]
	d.mu.Unlock()
	if !ok {
		return errors.New("приёмник не открыт")
	}
	done := make(chan error, 1)
	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if msg := q.Get("error"); msg != "" {
			http.Error(w, "Google отказал: "+msg, http.StatusBadRequest)
			done <- fmt.Errorf("google: %s", msg)
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "нет кода", http.StatusBadRequest)
			done <- errors.New("в ответе нет кода")
			return
		}
		account, err := finish(r.Context(), code)
		if err != nil {
			http.Error(w, "не удалось получить доступ: "+err.Error(), http.StatusBadGateway)
			done <- err
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, callbackPage)
		_ = account
		done <- nil
	})

	go func() { _ = srv.Serve(l) }()

	select {
	case err := <-done:
		// The browser may still be reading the answer: a short grace, then the listener goes.
		go func() {
			time.Sleep(2 * time.Second)
			_ = srv.Close()
			d.mu.Lock()
			delete(d.listeners, id)
			d.mu.Unlock()
		}()
		return err
	case <-time.After(5 * time.Minute):
		_ = srv.Close()
		d.mu.Lock()
		delete(d.listeners, id)
		d.mu.Unlock()
		return errors.New("никто не подтвердил доступ за 5 минут")
	}
}

// sortedEntries keeps folders first and names in the order a person expects.
func sortedEntries(list []Entry) []Entry {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Dir != list[j].Dir {
			return list[i].Dir
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list
}
