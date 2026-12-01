// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// disksync_api.go — the screen's side of "the drive as a collection".
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// syncStatus answers the block: what is chosen, what happened last time, whether a pass is running.
func (a *app) syncStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.sync.status())
}

// syncSettings stores the choices: which drive, which folder, which collection.
func (a *app) syncSettings(w http.ResponseWriter, r *http.Request) {
	var in syncConfig
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "не разобрать запрос: " + err.Error()})
		return
	}
	if err := a.sync.setConfig(in); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, a.sync.status())
}

// syncRun does one pass now. The pass can take minutes (a drive of a thousand documents), so it runs
// in the background and the screen asks the status: a request that hangs for minutes is a request
// nobody trusts.
func (a *app) syncRun(w http.ResponseWriter, r *http.Request) {
	st := a.sync
	st.mu.Lock()
	if st.running {
		st.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"running": true, "note": "уже идёт"})
		return
	}
	cfg := st.cfg
	st.running = true
	st.lastError = ""
	st.mu.Unlock()

	go func() {
		defer func() {
			st.mu.Lock()
			st.running = false
			st.mu.Unlock()
		}()
		p, perr := a.driveFor(cfg.Provider)
		if perr != nil {
			st.mu.Lock()
			st.lastError = perr.Error()
			st.cfg.LastRun = formatTime(time.Now())
			st.cfg.LastNote = "диск не подключён"
			st.cfg.Last = SyncLast{Kind: "error", Error: perr.Error()}
			_ = st.save()
			st.mu.Unlock()
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		folder := cfg.Folder
		// A folder given by name (a person typing "Dustland" into the old field) is looked up once:
		// Drive wants an id, and a name in that place answers 404 "File not found" (01.12.2026).
		if folder != "" && !looksLikeID(folder) {
			if id, rerr := resolveDriveFolder(ctx, p, folder); rerr == nil {
				folder = id
			} else {
				st.mu.Lock()
				st.lastError = "папка «" + folder + "» не найдена на диске"
				st.cfg.LastRun = formatTime(time.Now())
				st.cfg.LastNote = st.lastError
				st.cfg.Last = SyncLast{Kind: "error", Error: "файл не найден"}
				_ = st.save()
				st.mu.Unlock()
				return
			}
		}
		rep, err := a.runSync(ctx, p, "", cfg.Bucket, cfg.Subfolder, folder)
		st.mu.Lock()
		st.cfg.LastRun = formatTime(time.Now())
		if err != nil {
			st.lastError = err.Error()
			st.cfg.LastNote = "прервано: " + err.Error()
			st.cfg.Last = SyncLast{Kind: "error", Error: err.Error()}
		} else {
			st.cfg.LastNote = SyncHint(rep)
			st.cfg.Last = SyncLast{
				Kind:         "sync",
				Written:      rep.Written,
				Skipped:      rep.Skipped,
				Failed:       rep.Failed,
				Indexed:      rep.Indexed,
				IndexRunning: rep.IndexRunning,
				IndexError:   rep.IndexError,
			}
		}
		_ = st.save()
		st.mu.Unlock()
	}()

	writeJSON(w, http.StatusOK, map[string]any{"running": true})
}

// driveFor answers the provider with its token: the same door the Drives section uses.
func (a *app) driveFor(id string) (Provider, error) {
	p := a.disks.provider(id)
	account, err := p.Account(context.Background())
	if err != nil || account == "" {
		return nil, fmt.Errorf("диск не подключён")
	}
	return p, nil
}

// syncClean takes the collected documents out of the collection: the module's own work, undone by the
// module, so a person does not have to select a folder of documents by hand.
func (a *app) syncClean(w http.ResponseWriter, r *http.Request) {
	a.sync.mu.Lock()
	running := a.sync.running
	a.sync.mu.Unlock()
	if running {
		writeJSON(w, http.StatusOK, map[string]any{"error": "сбор идёт, дождитесь конца"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	removed, failed, err := a.cleanSync(ctx, "")
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": removed, "failed": failed})
}
