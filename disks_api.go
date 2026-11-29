// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

// disks_api.go — the section "Drives" of the screen: the state of the connected drives, the folder
// tree, the bytes of a file and the exported text of a native document.
//
// A drive is connected once, by the owner of the installation, with their own Google account. Its
// files are therefore the owner's files: a person who may only read the collections is told so
// instead of being shown somebody else's drive.
package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// diskPerson answers the person of a drive request, and whether they may see the drives at all.
func diskPerson(w http.ResponseWriter, r *http.Request) (person, bool) {
	p := who(r)
	if !p.MayWrite {
		writeJSON(w, http.StatusForbidden, map[string]any{
			"error": "диски подключены владельцем установки и доступны только ему",
		})
		return p, false
	}
	return p, true
}

// disksState is the whole answer the section needs before it draws anything.
func (a *app) disksState(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	writeJSON(w, http.StatusOK, map[string]any{"providers": a.disks.statesOf(ctx)})
}

// disksAuth starts the connection of one drive: the screen opens the address in a browser.
func (a *app) disksAuth(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужен провайдер"})
		return
	}
	if req.Provider != gdriveID {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "такой диск не поддерживается"})
		return
	}
	g := newGDrive(a.disks)
	address, err := g.AuthURL()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": address})
}

// disksCode finishes the connection from the address the browser was sent to: the fallback for a
// person whose browser is not on the machine of the installation.
func (a *app) disksCode(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
		URL      string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужен адрес из строки браузера"})
		return
	}
	if req.Provider != gdriveID {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "такой диск не поддерживается"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	account, err := newGDrive(a.disks).FinishManual(ctx, req.URL)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"connected": true, "account": account})
}

// disksList answers the children of one folder of a drive.
func (a *app) disksList(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	q := r.URL.Query()
	p := a.disks.provider(q.Get("provider"))
	if p == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "такой диск не поддерживается"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	path := q.Get("path")
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	entries, err := p.List(ctx, q.Get("id"))
	if err != nil {
		a.disks.setError(p.ID(), err.Error())
		writeError(w, err)
		return
	}
	// The path is the screen's, not the drive's: a file is shown where the person is looking, and no
	// second request is spent on walking up the parents.
	for i := range entries {
		entries[i].Path = path
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"provider": p.ID(),
		"path":     path,
		"entries":  entries,
	})
}

// disksRoot answers the root entry of a drive: its name and its id.
func (a *app) disksRoot(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	p := a.disks.provider(r.URL.Query().Get("provider"))
	if p == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "такой диск не поддерживается"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	root, err := p.Root(ctx)
	if err != nil {
		a.disks.setError(p.ID(), err.Error())
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, root)
}

// disksRaw streams the bytes of a file: a picture for the preview, a document for "save".
func (a *app) disksRaw(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	q := r.URL.Query()
	p := a.disks.provider(q.Get("provider"))
	id := q.Get("id")
	if p == nil || id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужен файл"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	body, contentType, err := p.Open(ctx, id)
	if err != nil {
		writeError(w, err)
		return
	}
	defer body.Close()
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if size, err := strconv.ParseInt(q.Get("size"), 10, 64); err == nil && size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	}
	w.Header().Set("Cache-Control", "no-store")
	// A drive file may be a film; the ceiling is the copy of a collection, not a stream of the disk.
	_, _ = io.Copy(w, io.LimitReader(body, 512<<20))
}

// disksText answers the text of a native document: a Google Doc has no bytes, and its text is what
// the person wants to read and what a collection could index.
func (a *app) disksText(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	q := r.URL.Query()
	p := a.disks.provider(q.Get("provider"))
	id := q.Get("id")
	if p == nil || id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужен документ"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	text, err := p.Text(ctx, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "text": text})
}

// disksSave copies one file of a drive into a collection of the installation: the explicit act that
// turns a drive into a source of the knowledge base. A copy, never a move - the drive stays the
// person's, and a collection is where the search lives.
func (a *app) disksSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := diskPerson(w, r); !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
		ID       string `json:"id"`
		Name     string `json:"name"`
		Bucket   string `json:"bucket"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.Bucket == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужны файл и коллекция"})
		return
	}
	p := a.disks.provider(req.Provider)
	if p == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "такой диск не поддерживается"})
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Minute)
	defer cancel()

	body, contentType, err := p.Open(ctx, req.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	defer body.Close()

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "drive-file"
	}
	// A native document has no bytes of its own: what the collection gets is its text, which is what
	// the search would keep anyway.
	if strings.HasPrefix(contentType, "text/plain") || contentType == "text/csv" {
		if !strings.Contains(name, ".") {
			name += ".txt"
		}
	}
	if err := a.install.Upload(ctx, token(r), req.Bucket, name, body); err != nil {
		writeError(w, err)
		return
	}
	// The collection is rescanned after the copy: the new file is the only change, and an incremental
	// scan costs one pass over the folder.
	if _, err := a.install.Scan(ctx, token(r), req.Bucket, "changed"); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"saved": name, "warning": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": name})
}
