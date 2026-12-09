// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// adopt.go — the module recognises documents it already wrote, so a folder is not collected twice.
//
// Why this exists: until 0.7.0 the file of choices held **one** source, so adding a second folder
// replaced the record of the first while its documents stayed in the collection. The screen then
// honestly said "this folder is not added" about a folder whose seventeen documents were lying
// right there (09.12.2026, Kirill saw exactly that on Dustland).
//
// Recognising them is cheap and exact enough: a document the module wrote has the name `syncName`
// gives it, and that name is derived from the file's path on the drive. So a collection where most
// files of a drive folder are present by that name is that folder's collection, and the manifest can
// be rebuilt from the documents themselves - one button, no second pass, no duplicates.
package main

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"sort"
	"time"
)

// adoptCandidate is one collection that already holds this drive folder.
type adoptCandidate struct {
	Bucket     string `json:"bucket"`
	BucketName string `json:"bucket_name,omitempty"`
	Subfolder  string `json:"subfolder"`
	Matched    int    `json:"matched"`
	Total      int    `json:"total"`
}

// findAdoption looks for documents of one drive folder in every collection of the installation.
// A collection counts when most of the folder's files are there by the name the module gives them.
func (a *app) findAdoption(ctx context.Context, token string, p Provider, folderID string) ([]adoptCandidate, error) {
	entries, err := walkDrive(ctx, p, folderID, "")
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}
	collections, err := a.install.Collections(ctx, token)
	if err != nil {
		return nil, err
	}
	out := []adoptCandidate{}
	for _, b := range collections {
		list, lerr := a.install.Files(ctx, token, b.ID)
		if lerr != nil || len(list.Documents) == 0 {
			continue
		}
		byName := make(map[string]string, len(list.Documents)) // base name -> folder
		for _, d := range list.Documents {
			byName[d.Name] = d.Folder
		}
		matched := 0
		folders := map[string]int{}
		for _, e := range entries {
			name := syncName(e)
			if folder, ok := byName[name]; ok {
				matched++
				folders[folder]++
			}
		}
		// Most of the folder, not a coincidence of two files with the same name.
		if matched == 0 || matched*10 < len(entries)*6 {
			continue
		}
		best, bestN := "", 0
		for folder, n := range folders {
			if n > bestN {
				best, bestN = folder, n
			}
		}
		out = append(out, adoptCandidate{
			Bucket:     b.ID,
			BucketName: b.Name,
			Subfolder:  filepath.Base(best),
			Matched:    matched,
			Total:      len(entries),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Matched > out[j].Matched })
	return out, nil
}

// adopt builds the manifest of a source from the documents that are already in the collection and
// stores it. Nothing is uploaded and nothing is read again: a later pass only takes what changed
// since the day the documents were written.
func (a *app) adopt(ctx context.Context, token string, p Provider, src syncConfig) (syncConfig, error) {
	entries, err := walkDrive(ctx, p, src.Folder, "")
	if err != nil {
		return src, err
	}
	list, err := a.install.Files(ctx, token, src.Bucket)
	if err != nil {
		return src, err
	}
	byName := make(map[string]struct{ key, folder string }, len(list.Documents))
	for _, d := range list.Documents {
		byName[d.Name] = struct{ key, folder string }{d.Key, d.Folder}
	}
	files := map[string]syncFile{}
	for _, e := range entries {
		doc, ok := byName[syncName(e)]
		if !ok {
			continue
		}
		files[e.ID] = syncFile{Name: filepath.Base(doc.key), Key: doc.key, Modified: e.Modified}
	}
	if len(files) == 0 {
		return src, nil
	}
	src.Files = files
	if err := a.sync.upsert(src); err != nil {
		return src, err
	}
	return src, nil
}

// syncLook answers the screen: does this folder already live in some collection?
func (a *app) syncLook(w http.ResponseWriter, r *http.Request) {
	folder := r.URL.Query().Get("folder")
	if folder == "" {
		writeJSON(w, http.StatusOK, map[string]any{"candidates": []adoptCandidate{}})
		return
	}
	p, err := a.driveFor("gdrive")
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"candidates": []adoptCandidate{}, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	list, err := a.findAdoption(ctx, "", p, folder)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"candidates": []adoptCandidate{}, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidates": list})
}

// syncAdopt connects a folder to the collection that already holds its documents.
func (a *app) syncAdopt(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Folder     string `json:"folder"`
		FolderName string `json:"folder_name"`
		Bucket     string `json:"bucket"`
		Subfolder  string `json:"subfolder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Folder == "" || in.Bucket == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "нужны папка и коллекция"})
		return
	}
	p, err := a.driveFor("gdrive")
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Minute)
	defer cancel()
	src, err := a.adopt(ctx, "", p, syncConfig{
		Provider:   "gdrive",
		Folder:     in.Folder,
		FolderName: in.FolderName,
		Bucket:     in.Bucket,
		Subfolder:  in.Subfolder,
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"adopted": len(src.Files), "status": a.sync.status()})
}
