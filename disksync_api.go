// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// disksync_api.go — the screen's side of "a folder of the drive feeds a collection".
//
// A person adds a folder where they stand, names a collection, and the module takes it from there:
// one button does both the choice and the first pass. Everything else on the screen is the state of
// that one decision, listed per folder, because a person adds as many as they like (09.12.2026).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// syncStatus answers the section: every added folder, what happened last time, whether a pass is
// running and for which folder.
func (a *app) syncStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.sync.status())
}

// syncSettings adds a folder or changes the place of one already added, and answers the new list.
//
// It does not start a pass: the person pressed «Добавить», and the screen starts the pass itself with
// syncRun — one call, one obvious effect, instead of a form that saves and a button that collects.
func (a *app) syncSettings(w http.ResponseWriter, r *http.Request) {
	var in syncConfig
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "не разобрать запрос: " + err.Error()})
		return
	}
	if in.Bucket == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "выберите коллекцию"})
		return
	}
	if in.Provider == "" {
		in.Provider = "gdrive"
	}
	// A folder given by name is looked up once: Drive wants an id, and a name in that place answers
	// 404 "File not found" (01.12.2026).
	if in.Folder != "" && !looksLikeID(in.Folder) {
		p, perr := a.driveFor(in.Provider)
		if perr != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": perr.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
		defer cancel()
		id, rerr := resolveDriveFolder(ctx, p, in.Folder)
		if rerr != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": rerr.Error()})
			return
		}
		in.Folder = id
	}
	// A changed place means the documents of the old place are no longer this source's: they are
	// taken out first, otherwise the collection keeps two copies of the same folder and nobody knows
	// which one is alive.
	if prev, ok := a.sync.readSource(in.Folder); ok && (prev.Bucket != in.Bucket || prev.Subfolder != in.Subfolder) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Minute)
		defer cancel()
		if _, _, cerr := a.cleanSource(ctx, "", prev); cerr != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": "не удалось убрать старые документы: " + cerr.Error()})
			return
		}
	}
	if err := a.sync.upsert(in); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, a.sync.status())
}

// syncRun does one pass now, for one folder. The pass can take minutes (a drive of a thousand
// documents), so it runs in the background and the screen asks the status.
func (a *app) syncRun(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Folder string `json:"folder"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	st := a.sync
	st.mu.Lock()
	running := st.running
	st.mu.Unlock()
	if running {
		writeJSON(w, http.StatusOK, map[string]any{"running": true, "note": "уже идёт"})
		return
	}
	src, ok := st.readSource(in.Folder)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "эта папка не добавлена в коллекцию"})
		return
	}
	if src.Bucket == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "выберите коллекцию"})
		return
	}
	a.startPass(src, false)
	writeJSON(w, http.StatusOK, map[string]any{"running": true})
}

// syncRemove takes a folder back out: what it brought is deleted from the collection, then the record
// goes. The originals on the drive are not touched — the module never had them.
func (a *app) syncRemove(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Folder string `json:"folder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Folder == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужна папка"})
		return
	}
	a.sync.mu.Lock()
	running := a.sync.running
	a.sync.mu.Unlock()
	if running {
		writeJSON(w, http.StatusOK, map[string]any{"error": "сбор идёт, дождитесь конца"})
		return
	}
	src, ok := a.sync.readSource(in.Folder)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "эта папка не добавлена в коллекцию"})
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Minute)
	defer cancel()
	removed, failed, err := a.cleanSource(ctx, "", src)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	a.sync.remove(in.Folder)
	writeJSON(w, http.StatusOK, map[string]any{"removed": removed, "failed": failed})
}

// driveFor answers the provider with its token: the same door the Drives section uses.
func (a *app) driveFor(id string) (Provider, error) {
	p := a.disks.provider(id)
	if p == nil {
		return nil, fmt.Errorf("такой диск не поддерживается")
	}
	account, err := p.Account(context.Background())
	if err != nil || account == "" {
		return nil, fmt.Errorf("диск не подключён")
	}
	return p, nil
}
