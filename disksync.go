// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// disksync.go — a collection whose files live on a drive.
//
// The search of an installation works over text, and the text of every document lives in its index.
// So a drive becomes searchable without copying anything: the module walks the drive, takes the
// **text** of every document and puts it into a folder of a chosen collection; the originals stay
// where they are. Opening such a document shows its text and a link to the original on the drive.
//
// What is copied: the text, because that is what a search is made of. What is not copied: the files
// themselves, their versions and their previews (30.11.2026).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// syncConfig is what a person chose in the "drive as a collection" block.
type syncConfig struct {
	// Enabled turns the daily refresh on. A manual run works either way.
	Enabled bool `json:"enabled"`
	// Provider is the drive ("gdrive" today).
	Provider string `json:"provider"`
	// Folder is the drive folder to read, by id; empty means the root of the drive.
	Folder string `json:"folder"`
	// FolderName is the same folder as a person reads it ("Dustland"), for the screen.
	FolderName string `json:"folder_name,omitempty"`
	// Bucket is the collection of the installation that receives the text.
	Bucket string `json:"bucket"`
	// Subfolder is the folder inside that collection ("с диска" by default).
	Subfolder string `json:"subfolder"`
	// LastRun and LastNote say what happened last time, for the screen. LastNote is the sentence the
	// module wrote itself (a journal line); Last is the same pass as numbers, which the window turns
	// into a sentence of the person's own language (01.12.2026).
	LastRun  string   `json:"last_run,omitempty"`
	LastNote string   `json:"last_note,omitempty"`
	Last     SyncLast `json:"last,omitempty"`
	// Files remembers what came from where, so a second pass does not upload what did not change.
	Files map[string]syncFile `json:"files,omitempty"`
}

// syncFile is one document taken from the drive.
type syncFile struct {
	Name string `json:"name"`
	// Key is the document key the installation gave the file ("todo/todo/с диска/Акт.md"): the only
	// thing doc.delete accepts without guessing how a collection names its folders.
	Key      string `json:"key,omitempty"`
	Modified string `json:"modified,omitempty"`
	Chars    int    `json:"chars,omitempty"`
}

// syncState is the whole file on disk.
type syncState struct {
	mu   sync.Mutex
	cfg  syncConfig
	path string
	// running answers whether a pass is in progress right now.
	running bool
	// done and total are the files of the pass: the drive's own count and how many are already read,
	// which is what the block shows while a pass runs (01.12.2026).
	done, total int
	// lastError is the failure of the last pass, shown on the screen.
	lastError string
}

// syncPath is where the choices live: next to the drive tokens, in the module's own folder.
func syncPath() string { return filepath.Join(configDir(), "sync.json") }

// loadSync reads the file; a missing or broken file means "not configured".
func loadSync() *syncState {
	st := &syncState{path: syncPath(), cfg: syncConfig{Provider: "gdrive", Subfolder: "с диска"}}
	data, err := os.ReadFile(st.path)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(data, &st.cfg); err != nil {
		return st
	}
	if st.cfg.Provider == "" {
		st.cfg.Provider = "gdrive"
	}
	if st.cfg.Subfolder == "" {
		st.cfg.Subfolder = "с диска"
	}
	if st.cfg.Files == nil {
		st.cfg.Files = map[string]syncFile{}
	}
	return st
}

// save writes the file; the caller holds the lock.
func (st *syncState) save() error {
	if err := os.MkdirAll(filepath.Dir(st.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := st.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, st.path)
}

// SyncStatus is what the screen shows.
type SyncStatus struct {
	Configured bool     `json:"configured"`
	Enabled    bool     `json:"enabled"`
	Provider   string   `json:"provider,omitempty"`
	Folder     string   `json:"folder,omitempty"`
	FolderName string   `json:"folder_name,omitempty"`
	Bucket     string   `json:"bucket,omitempty"`
	Subfolder  string   `json:"subfolder,omitempty"`
	LastRun    string   `json:"last_run,omitempty"`
	LastNote   string   `json:"last_note,omitempty"`
	LastError  string   `json:"last_error,omitempty"`
	Running    bool     `json:"running"`
	Last       SyncLast `json:"last"`
	// Done and Total are the files of a pass in progress: the block counts them while it runs.
	Done      int          `json:"done"`
	Total     int          `json:"total"`
	Documents int          `json:"documents"`
	Recent    []SyncRecent `json:"recent,omitempty"`
}

// SyncRecent is one document of the last pass.
type SyncRecent struct {
	Name  string `json:"name"`
	Chars int    `json:"chars"`
}

// status answers the block on the screen.
func (st *syncState) status() SyncStatus {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := SyncStatus{
		Configured: st.cfg.Bucket != "",
		Enabled:    st.cfg.Enabled,
		Provider:   st.cfg.Provider,
		Folder:     st.cfg.Folder,
		FolderName: st.cfg.FolderName,
		Bucket:     st.cfg.Bucket,
		Subfolder:  st.cfg.Subfolder,
		LastRun:    st.cfg.LastRun,
		LastNote:   st.cfg.LastNote,
		LastError:  st.lastError,
		Running:    st.running,
		Last:       st.cfg.Last,
		Done:       st.done,
		Total:      st.total,
		Documents:  len(st.cfg.Files),
	}
	// The map is keyed by the drive id; a person reads names, so the list is sorted by name.
	list := make([]syncFile, 0, len(st.cfg.Files))
	for _, f := range st.cfg.Files {
		list = append(list, f)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	for i, f := range list {
		if i >= 5 {
			break
		}
		out.Recent = append(out.Recent, SyncRecent{Name: f.Name, Chars: f.Chars})
	}
	return out
}

// setConfig stores the choices of a person.
func (st *syncState) setConfig(in syncConfig) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if in.Provider == "" {
		in.Provider = "gdrive"
	}
	if in.Subfolder == "" {
		in.Subfolder = "с диска"
	}
	in.Files = st.cfg.Files
	if in.Files == nil {
		in.Files = map[string]syncFile{}
	}
	st.cfg = in
	return st.save()
}

// run takes the text of every document of the drive into the collection. It answers the number of
// documents written and skipped.
func (a *app) runSync(ctx context.Context, provider Provider, token, bucket, subfolder, folder string) (SyncReport, error) {
	var rep SyncReport
	// A pass starts with an empty counter: the block must not show the previous pass's numbers.
	a.setProgress(0, 0)
	// The place inside the collection: a folder of the collection, created on the first pass. The
	// installation refuses to write into a folder that is not part of the collection, and it is right
	// to: a module must ask, not invent a place (01.12.2026).
	target, terr := a.syncFolder(ctx, token, bucket, subfolder, true)
	if terr != nil {
		return rep, terr
	}
	entries, err := walkDrive(ctx, provider, folder, "")
	if err != nil {
		return rep, err
	}
	a.setProgress(0, len(entries))
	for _, e := range entries {
		if ctx.Err() != nil {
			return rep, ctx.Err()
		}
		text, terr := a.driveText(ctx, provider, token, e)
		if terr != nil {
			rep.Failed++
			a.addProgress()
			continue
		}
		if strings.TrimSpace(text) == "" {
			rep.Skipped++
			a.addProgress()
			continue
		}
		name := syncName(e)
		a.sync.mu.Lock()
		prev, seen := a.sync.cfg.Files[e.ID]
		a.sync.mu.Unlock()
		if seen && prev.Modified == e.Modified && prev.Name == name {
			rep.Skipped++
			a.addProgress()
			continue
		}
		body := syncDocument(e, text)
		path, uerr := a.install.UploadTo(ctx, token, bucket, target, name, strings.NewReader(body))
		if uerr != nil {
			rep.Failed++
			a.addProgress()
			continue
		}
		// The upload answers a file system path; the key has to be asked for separately.
		key, kerr := a.install.DocKey(ctx, token, bucket, path)
		if kerr != nil {
			key = ""
		}
		a.sync.mu.Lock()
		if a.sync.cfg.Files == nil {
			a.sync.cfg.Files = map[string]syncFile{}
		}
		a.sync.cfg.Files[e.ID] = syncFile{Name: name, Key: key, Modified: e.Modified, Chars: len([]rune(text))}
		_ = a.sync.save()
		a.sync.mu.Unlock()
		rep.Written++
		a.addProgress()
	}

	// The upload does not scan: reading the new files into the index is the client's step. Without it a
	// person finds the documents in the folder and not in the search (01.12.2026).
	if rep.Written > 0 {
		stats, serr := a.install.Scan(ctx, token, bucket, "changed")
		switch {
		case serr != nil:
			if strings.Contains(serr.Error(), "уже идёт") {
				rep.IndexRunning = true
			} else {
				rep.IndexError = serr.Error()
			}
		default:
			if n, ok := stats["ingested"].(float64); ok {
				rep.Indexed = int(n)
			}
		}
	}
	return rep, nil
}

// setProgress records how many files a pass has to read, and clears the counter of the previous one.
func (a *app) setProgress(done, total int) {
	a.sync.mu.Lock()
	a.sync.done, a.sync.total = done, total
	a.sync.mu.Unlock()
}

// addProgress counts one file read.
func (a *app) addProgress() {
	a.sync.mu.Lock()
	a.sync.done++
	a.sync.mu.Unlock()
}

// walkDrive lists the tree of a drive folder as entries of files with their path from the root.
func walkDrive(ctx context.Context, p Provider, folder, prefix string) ([]Entry, error) {
	children, err := p.List(ctx, folder)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, e := range children {
		e.Path = strings.TrimPrefix(prefix+"/"+e.Name, "/")
		if e.Dir {
			sub, serr := walkDrive(ctx, p, e.ID, e.Path)
			if serr != nil {
				continue
			}
			out = append(out, sub...)
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// syncName answers the file name inside the collection: the drive path, with slashes flattened and a
// markdown extension, so two files of the same name in different folders do not collide.
func syncName(e Entry) string {
	path := strings.TrimSpace(e.Path)
	if path == "" {
		path = e.Name
	}
	path = strings.NewReplacer("/", " · ", "\\", " · ").Replace(path)
	path = strings.TrimSuffix(path, filepath.Ext(path))
	if len([]rune(path)) > 150 {
		path = string([]rune(path)[:150])
	}
	return path + ".md"
}

// syncDocument is what lands in the collection: the text and where it came from.
func syncDocument(e Entry, text string) string {
	var b strings.Builder
	b.WriteString("# " + e.Name + "\n\n")
	b.WriteString("С диска: " + e.Path + "\n")
	if e.Modified != "" {
		b.WriteString("Изменён: " + e.Modified + "\n")
	}
	if e.Web != "" {
		b.WriteString("Оригинал: " + e.Web + "\n")
	}
	b.WriteString("\n---\n\n")
	b.WriteString(text)
	b.WriteString("\n")
	return b.String()
}

// driveText answers the text of one drive file: exported for a native document, read for a text
// file, and extracted by the installation for everything else.
func (a *app) driveText(ctx context.Context, p Provider, token string, e Entry) (string, error) {
	// A Google Doc, Sheet or Slide is exported to text by the provider; the drive stores no bytes of
	// it, so there is nothing to download (Entry.ExportAs says which export it offers).
	if e.ExportAs != "" {
		return p.Text(ctx, e.ID)
	}
	if textExtension(e.Name) {
		rc, _, err := p.Open(ctx, e.ID)
		if err != nil {
			return "", err
		}
		defer rc.Close()
		data, err := io.ReadAll(io.LimitReader(rc, 4<<20))
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	// Everything else — PDF, docx, xlsx — is extracted by the installation: it already knows these
	// formats (pdfium, OCR, office), and the module has no business carrying a second parser. The
	// file is written to a temporary folder and deleted at once; only the text travels further.
	rc, _, err := p.Open(ctx, e.ID)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	tmp, err := os.CreateTemp("", "anytext-drive-*"+extractExtension(e))
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := io.Copy(tmp, io.LimitReader(rc, 256<<20)); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return a.install.ExtractFile(ctx, token, tmpName)
}

// textExtension tells the files that are text by themselves.
func textExtension(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".markdown", ".csv", ".tsv", ".json", ".log", ".yaml", ".yml", ".xml", ".html", ".htm":
		return true
	}
	return false
}

// formatTime is the moment a pass happened, in the shape the screen shows.
func formatTime(t time.Time) string { return t.Format("2006-01-02 15:04") }

// SyncLast is the last pass as the screen reads it: a number per action and a flag per situation, not a
// ready-made sentence. The sentence belongs to the window, which knows the language of the reader.
type SyncLast struct {
	// Kind is "sync", "clean" or "error".
	Kind          string `json:"kind,omitempty"`
	Written       int    `json:"written,omitempty"`
	Removed       int    `json:"removed,omitempty"`
	Skipped       int    `json:"skipped,omitempty"`
	Failed        int    `json:"failed,omitempty"`
	Indexed       int    `json:"indexed,omitempty"`
	IndexRunning  bool   `json:"index_running,omitempty"`
	IndexError    string `json:"index_error,omitempty"`
	FolderRemoved bool   `json:"folder_removed,omitempty"`
	FolderName    string `json:"folder_name,omitempty"`
	Error         string `json:"error,omitempty"`
}

// SyncReport is what one pass did: files written into the collection, files passed over, failures,
// documents the installation then read into the index, and a note when indexing did not happen.
type SyncReport struct {
	Written int `json:"written"`
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
	Indexed int `json:"indexed"`
	// IndexRunning says another scan of the collection was already going: not a failure.
	IndexRunning bool `json:"index_running,omitempty"`
	// IndexError is why the documents did not reach the search, when that happened.
	IndexError string `json:"index_error,omitempty"`
}

// SyncHint is one line for the journal.
func SyncHint(r SyncReport) string {
	line := fmt.Sprintf("с диска: записано %d, пропущено %d, ошибок %d", r.Written, r.Skipped, r.Failed)
	switch {
	case r.IndexRunning:
		return line + "; индексация уже идёт"
	case r.IndexError != "":
		return line + "; проиндексировать не удалось: " + r.IndexError
	case r.Written > 0 || r.Indexed > 0:
		return line + fmt.Sprintf("; в поиске: %d", r.Indexed)
	}
	return line
}

// syncTicker refreshes the drive-backed collection when the switch is on: once shortly after the
// start (a restart must not lose a day) and then every six hours.
func (a *app) syncTicker() {
	const period = 6 * time.Hour
	first := 2 * time.Minute
	select {
	case <-time.After(first):
	case <-time.After(period):
	}
	for {
		a.sync.mu.Lock()
		on := a.sync.cfg.Enabled && a.sync.cfg.Bucket != ""
		running := a.sync.running
		a.sync.mu.Unlock()
		if on && !running {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			p, err := a.driveFor(a.sync.cfg.Provider)
			if err == nil {
				rep, serr := a.runSync(ctx, p, "",
					a.sync.cfg.Bucket, a.sync.cfg.Subfolder, a.sync.cfg.Folder)
				a.sync.mu.Lock()
				a.sync.cfg.LastRun = formatTime(time.Now())
				if serr != nil {
					a.sync.lastError = serr.Error()
					a.sync.cfg.LastNote = "прервано: " + serr.Error()
					a.sync.cfg.Last = SyncLast{Kind: "error", Error: serr.Error()}
				} else {
					a.sync.cfg.LastNote = SyncHint(rep)
					a.sync.cfg.Last = SyncLast{
						Kind:         "sync",
						Written:      rep.Written,
						Skipped:      rep.Skipped,
						Failed:       rep.Failed,
						Indexed:      rep.Indexed,
						IndexRunning: rep.IndexRunning,
						IndexError:   rep.IndexError,
					}
				}
				_ = a.sync.save()
				a.sync.mu.Unlock()
				log.Printf("с диска: %s", a.sync.cfg.LastNote)
			}
			cancel()
		}
		time.Sleep(period)
	}
}

// looksLikeID tells a Drive file id from a name a person typed: ids are long and have no spaces.
func looksLikeID(v string) bool {
	if len(v) < 10 || strings.ContainsAny(v, " /\\") {
		return false
	}
	for _, r := range v {
		if !(r == '-' || r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return false
		}
	}
	return true
}

// resolveDriveFolder answers the id of a folder by its name: the first folder with that name under the
// root wins, which is what a person means when typing "Dustland".
func resolveDriveFolder(ctx context.Context, p Provider, name string) (string, error) {
	children, err := p.List(ctx, "")
	if err != nil {
		return "", err
	}
	for _, e := range children {
		if e.Dir && strings.EqualFold(e.Name, name) {
			return e.ID, nil
		}
	}
	return "", fmt.Errorf("папка «%s» не найдена на диске", name)
}

// extractExtension answers the extension the extractor needs: the file's own, or one taken from the
// content type when the drive does not give a name with one (a scanned PDF called "Акт").
func extractExtension(e Entry) string {
	if ext := filepath.Ext(e.Name); ext != "" {
		return ext
	}
	switch e.Mime {
	case "application/pdf":
		return ".pdf"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return ".docx"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return ".xlsx"
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	}
	return ""
}

// syncFolder answers the folder inside the collection the text goes into, creating it when it is not
// there yet. An empty name means the collection's own default folder.
func (a *app) syncFolder(ctx context.Context, token, bucket, name string, create bool) (string, error) {
	folders, err := a.install.Folders(ctx, token, bucket)
	if err != nil {
		return "", err
	}
	if len(folders) == 0 {
		return "", fmt.Errorf("у коллекции «%s» нет папок, куда можно писать", bucket)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil
	}
	for _, f := range folders {
		if strings.EqualFold(filepath.Base(f), name) {
			return f, nil
		}
	}
	if !create {
		return "", nil
	}
	path, err := a.install.Mkdir(ctx, token, bucket, "", name)
	if err != nil {
		return "", err
	}
	if path != "" {
		return path, nil
	}
	// Created by somebody else between the two calls: ask once more.
	folders, err = a.install.Folders(ctx, token, bucket)
	if err != nil {
		return "", err
	}
	for _, f := range folders {
		if strings.EqualFold(filepath.Base(f), name) {
			return f, nil
		}
	}
	return "", fmt.Errorf("папка «%s» не появилась в коллекции", name)
}

// cleanSync takes back what the module brought: every document named in the manifest is removed from
// the collection, file and all, and the manifest is emptied. Documents a person edited by hand are
// removed too — they are copies of a drive file, and the drive keeps the original.
func (a *app) cleanSync(ctx context.Context, token string) (removed int, failed int, err error) {
	a.sync.mu.Lock()
	cfg := a.sync.cfg
	files := make([]syncFile, 0, len(a.sync.cfg.Files))
	for _, f := range a.sync.cfg.Files {
		files = append(files, f)
	}
	a.sync.mu.Unlock()
	if cfg.Bucket == "" {
		return 0, 0, fmt.Errorf("коллекция не выбрана")
	}
	folder, ferr := a.syncFolder(ctx, token, cfg.Bucket, cfg.Subfolder, false)
	if ferr != nil {
		return 0, 0, ferr
	}

	// 1. What the manifest knows.
	gone := map[string]bool{}
	for _, f := range files {
		doc := f.Key
		if doc == "" {
			if key, kerr := a.install.FindDoc(ctx, token, cfg.Bucket, folder, f.Name); kerr == nil {
				doc = key
			}
		}
		if doc == "" {
			continue // not found by name: the folder pass below may still have it
		}
		if derr := a.install.DeleteDoc(ctx, token, cfg.Bucket, doc, true); derr != nil {
			continue // best effort: the folder pass below will try the same document by name
		}
		gone[f.Name] = true
		removed++
	}

	// 2. Everything else in the folder the module writes into: the folder is the module's own place, so
	// a document there is the module's work even when the manifest has forgotten it (an earlier clean
	// emptied the list before deleting - 01.12.2026).
	if folder != "" {
		if left, lerr := a.install.ListFolder(ctx, token, cfg.Bucket, folder, 500); lerr == nil {
			for _, name := range left {
				if gone[name] {
					continue
				}
				key, kerr := a.install.FindDoc(ctx, token, cfg.Bucket, folder, name)
				if kerr != nil {
					continue
				}
				if derr := a.install.DeleteDoc(ctx, token, cfg.Bucket, key, true); derr != nil {
					failed++
					continue
				}
				removed++
			}
		}
	}

	// 3. The folder itself, when it is the module's own and stays empty: an empty "с диска" in the
	// collection is a leftover, not a place a person put anything into. os.Remove refuses a folder
	// that still has files, so a document kept there by hand keeps the folder alive.
	folderGone := false
	if folder != "" && folderHasNoFiles(folder) {
		folderGone = os.Remove(folder) == nil
	}

	// 4. The manifest keeps only documents that are really in the collection: an entry whose document is
	// gone - deleted by hand, or written before keys were kept - is not a collected document, and the
	// block must not count it (01.12.2026).
	stale := map[string]bool{}
	for _, f := range files {
		if gone[f.Name] {
			continue
		}
		if _, kerr := a.install.FindDoc(ctx, token, cfg.Bucket, folder, f.Name); kerr != nil {
			stale[f.Name] = true
		}
	}

	a.sync.mu.Lock()
	for id, f := range a.sync.cfg.Files {
		if gone[f.Name] || stale[f.Name] {
			delete(a.sync.cfg.Files, id)
		}
	}
	note := fmt.Sprintf("убрано с коллекции: %d, ошибок %d", removed, failed)
	if folderGone {
		note += ", папка «" + filepath.Base(folder) + "» убрана"
	}
	a.sync.cfg.LastNote = note
	a.sync.cfg.Last = SyncLast{
		Kind:          "clean",
		Failed:        failed,
		FolderRemoved: folderGone,
		FolderName:    filepath.Base(folder),
		Removed:       removed,
	}
	a.sync.cfg.LastRun = formatTime(time.Now())
	_ = a.sync.save()
	a.sync.mu.Unlock()
	return removed, failed, nil
}

// folderHasNoFiles answers whether a folder is empty (or gone already).
func folderHasNoFiles(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	return len(entries) == 0
}
