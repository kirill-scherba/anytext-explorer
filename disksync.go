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
	// Added is when the folder was added, for the screen.
	Added string `json:"added,omitempty"`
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

// syncState is the whole file on disk: the sources a person added, and the pass that may be running.
//
// A source is one folder of a drive and the place in a collection it feeds. There is no limit on how
// many there are and no reason for one: "Договоры" may take a folder of the drive, "Изображения"
// another, and a second drive later (09.12.2026 - Kirill asked for exactly that).
type syncState struct {
	mu      sync.Mutex
	sources []syncConfig
	path    string
	// running answers whether a pass is in progress right now, and runningFolder names the source it
	// belongs to, so the screen can show the progress where the source is listed.
	running       bool
	runningFolder string
	// done and total are the files of the pass: the drive's own count and how many are already read.
	done, total int
	// lastError is the failure of the last pass, shown on the screen.
	lastError string
}

// syncDoc is the file as it lies on disk. The old shape (one source at the top level) is read too, so
// a person who added a folder before this change keeps the documents that pass brought.
type syncDoc struct {
	Sources []syncConfig `json:"sources"`
}

// syncPath is where the choices live: next to the drive tokens, in the module's own folder.
func syncPath() string { return filepath.Join(configDir(), "sync.json") }

// loadSync reads the file; a missing or broken file means "nothing added yet".
func loadSync() *syncState {
	st := &syncState{path: syncPath()}
	data, err := os.ReadFile(st.path)
	if err != nil {
		return st
	}
	var doc syncDoc
	if err := json.Unmarshal(data, &doc); err != nil || len(doc.Sources) == 0 {
		// The shape before 0.7.0: one source at the top level of the file.
		var one syncConfig
		if err := json.Unmarshal(data, &one); err != nil || (one.Bucket == "" && one.Folder == "") {
			return st
		}
		doc.Sources = []syncConfig{one}
	}
	for k := range doc.Sources {
		st.normalise(&doc.Sources[k])
	}
	st.sources = doc.Sources
	return st
}

// normalise fills what a source cannot do without: a drive, a place in the collection and a manifest.
func (st *syncState) normalise(src *syncConfig) {
	if src.Provider == "" {
		src.Provider = "gdrive"
	}
	if src.Subfolder == "" {
		src.Subfolder = "с диска"
	}
	if src.Files == nil {
		src.Files = map[string]syncFile{}
	}
}

// save writes the file; the caller holds the lock.
func (st *syncState) save() error {
	if err := os.MkdirAll(filepath.Dir(st.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(syncDoc{Sources: st.sources}, "", "  ")
	if err != nil {
		return err
	}
	tmp := st.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, st.path)
}

// source answers one source by the folder it reads, and its index in the list; -1 when it is not
// there. The caller holds the lock.
func (st *syncState) source(folder string) (int, *syncConfig) {
	for i := range st.sources {
		if st.sources[i].Folder == folder {
			return i, &st.sources[i]
		}
	}
	return -1, nil
}

// SyncStatus is what the screen shows: every source a person added, and the pass in progress.
type SyncStatus struct {
	Sources []SyncSourceStatus `json:"sources"`
	// Running is the pass in progress: Folder names the source it belongs to, Done and Total count the
	// files of the drive it has to read.
	Running   bool   `json:"running"`
	Folder    string `json:"folder,omitempty"`
	Done      int    `json:"done,omitempty"`
	Total     int    `json:"total,omitempty"`
	LastError string `json:"last_error,omitempty"`
}

// SyncSourceStatus is one added folder as the screen reads it.
type SyncSourceStatus struct {
	Provider   string       `json:"provider"`
	Folder     string       `json:"folder"`
	FolderName string       `json:"folder_name,omitempty"`
	Bucket     string       `json:"bucket"`
	Subfolder  string       `json:"subfolder"`
	Enabled    bool         `json:"enabled"`
	Added      string       `json:"added,omitempty"`
	LastRun    string       `json:"last_run,omitempty"`
	LastNote   string       `json:"last_note,omitempty"`
	Last       SyncLast     `json:"last,omitempty"`
	Documents  int          `json:"documents"`
	Recent     []SyncRecent `json:"recent,omitempty"`
	// Running, Done and Total belong to this source only while its own pass runs.
	Running   bool   `json:"running,omitempty"`
	Done      int    `json:"done,omitempty"`
	Total     int    `json:"total,omitempty"`
	LastError string `json:"last_error,omitempty"`
}

// SyncRecent is one document of the last pass.
type SyncRecent struct {
	Name  string `json:"name"`
	Chars int    `json:"chars"`
}

// status answers the screen with every source.
func (st *syncState) status() SyncStatus {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := SyncStatus{
		Sources:   []SyncSourceStatus{},
		Running:   st.running,
		Folder:    st.runningFolder,
		Done:      st.done,
		Total:     st.total,
		LastError: st.lastError,
	}
	for _, src := range st.sources {
		item := SyncSourceStatus{
			Provider:   src.Provider,
			Folder:     src.Folder,
			FolderName: src.FolderName,
			Bucket:     src.Bucket,
			Subfolder:  src.Subfolder,
			Enabled:    src.Enabled,
			Added:      src.Added,
			LastRun:    src.LastRun,
			LastNote:   src.LastNote,
			Last:       src.Last,
			Documents:  len(src.Files),
		}
		if st.running && st.runningFolder == src.Folder {
			item.Running, item.Done, item.Total = true, st.done, st.total
			item.LastError = st.lastError
		}
		// The map is keyed by the drive id; a person reads names, so the list is sorted by name.
		list := make([]syncFile, 0, len(src.Files))
		for _, f := range src.Files {
			list = append(list, f)
		}
		sort.Slice(list, func(a, b int) bool { return list[a].Name < list[b].Name })
		for k, f := range list {
			if k >= 5 {
				break
			}
			item.Recent = append(item.Recent, SyncRecent{Name: f.Name, Chars: f.Chars})
		}
		out.Sources = append(out.Sources, item)
	}
	return out
}

// upsert adds a folder or changes the place of one already added. The manifest of what a pass brought
// survives: a person who only turns the daily refresh on must not have the files read again.
func (st *syncState) upsert(in syncConfig) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	// The two defaults of a source, without touching the manifest: normalise() would give an empty
	// map, and an empty map means "nothing was collected" instead of "the caller did not say".
	if in.Provider == "" {
		in.Provider = "gdrive"
	}
	if in.Subfolder == "" {
		in.Subfolder = "с диска"
	}
	idx, cur := st.source(in.Folder)
	if cur != nil {
		// A manifest given by the caller wins: adoption rebuilds it from the documents that are
		// already in the collection. A form that only changes the place or the switch keeps the old
		// one (nil), so the files are not read a second time.
		if in.Files == nil {
			in.Files = cur.Files
		}
		in.Added = cur.Added
		in.LastRun, in.LastNote, in.Last = cur.LastRun, cur.LastNote, cur.Last
		if in.Added == "" {
			in.Added = time.Now().UTC().Format(time.RFC3339)
		}
		st.sources[idx] = in
	} else {
		if in.Files == nil {
			in.Files = map[string]syncFile{}
		}
		in.Added = time.Now().UTC().Format(time.RFC3339)
		st.sources = append(st.sources, in)
	}
	return st.save()
}

// readSource answers one source as it is now, for a pass that is about to start.
func (st *syncState) readSource(folder string) (syncConfig, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, cur := st.source(folder); cur != nil {
		return *cur, true
	}
	return syncConfig{}, false
}

// remove takes a source out of the list and answers it, so that what it brought can be deleted.
func (st *syncState) remove(folder string) (syncConfig, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	idx, cur := st.source(folder)
	if cur == nil {
		return syncConfig{}, false
	}
	out := *cur
	st.sources = append(st.sources[:idx], st.sources[idx+1:]...)
	_ = st.save()
	return out, true
}

// fileOf answers what a previous pass wrote for one drive file of one source.
func (st *syncState) fileOf(folder, id string) (syncFile, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	_, cur := st.source(folder)
	if cur == nil {
		return syncFile{}, false
	}
	f, ok := cur.Files[id]
	return f, ok
}

// setFile remembers what a pass wrote for one drive file.
func (st *syncState) setFile(folder, id string, f syncFile) {
	st.mu.Lock()
	defer st.mu.Unlock()
	_, cur := st.source(folder)
	if cur == nil {
		return
	}
	if cur.Files == nil {
		cur.Files = map[string]syncFile{}
	}
	cur.Files[id] = f
	_ = st.save()
}

// finish records how a pass ended, on the source it belonged to.
func (st *syncState) finish(folder, when, note string, last SyncLast, failure string) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.lastError = failure
	if _, cur := st.source(folder); cur != nil {
		cur.LastRun, cur.LastNote, cur.Last = when, note, last
	}
	_ = st.save()
}

// run takes the text of every document of the drive into the collection. It answers the number of
// documents written and skipped.
func (a *app) runSync(ctx context.Context, provider Provider, token string, src syncConfig) (SyncReport, error) {
	bucket, subfolder, folder := src.Bucket, src.Subfolder, src.Folder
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
		prev, seen := a.sync.fileOf(folder, e.ID)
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
		a.sync.setFile(folder, e.ID, syncFile{Name: name, Key: key, Modified: e.Modified, Chars: len([]rune(text))})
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

// syncTicker refreshes the added folders when their switch is on: once shortly after the start (a
// restart must not lose a day) and then every six hours. Every source is its own choice, so a pass is
// made per source.
func (a *app) syncTicker() {
	const period = 6 * time.Hour
	first := 2 * time.Minute
	select {
	case <-time.After(first):
	case <-time.After(period):
	}
	for {
		a.sync.mu.Lock()
		due := []syncConfig{}
		for _, src := range a.sync.sources {
			if src.Enabled && src.Bucket != "" {
				due = append(due, src)
			}
		}
		running := a.sync.running
		a.sync.mu.Unlock()
		for _, src := range due {
			if running {
				break
			}
			a.startPass(src, true)
		}
		time.Sleep(period)
	}
}

// startPass runs one source in the background and records how it ended. It is the only place a pass
// starts, so the screen sees the same progress whether a person pressed the button or the clock did.
func (a *app) startPass(src syncConfig, scheduled bool) bool {
	a.sync.mu.Lock()
	if a.sync.running {
		a.sync.mu.Unlock()
		return false
	}
	a.sync.running = true
	a.sync.runningFolder = src.Folder
	a.sync.lastError = ""
	a.sync.mu.Unlock()

	go func() {
		defer func() {
			a.sync.mu.Lock()
			a.sync.running = false
			a.sync.runningFolder = ""
			a.sync.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		p, err := a.driveFor(src.Provider)
		if err != nil {
			a.sync.finish(src.Folder, formatTime(time.Now()), "не начато: "+err.Error(),
				SyncLast{Kind: "error", Error: err.Error()}, err.Error())
			return
		}
		rep, serr := a.runSync(ctx, p, "", src)
		note := SyncHint(rep)
		last := SyncLast{
			Kind:         "sync",
			Written:      rep.Written,
			Skipped:      rep.Skipped,
			Failed:       rep.Failed,
			Indexed:      rep.Indexed,
			IndexRunning: rep.IndexRunning,
			IndexError:   rep.IndexError,
		}
		failure := ""
		if serr != nil {
			failure = serr.Error()
			note = "прервано: " + serr.Error()
			last = SyncLast{Kind: "error", Error: serr.Error()}
		}
		a.sync.finish(src.Folder, formatTime(time.Now()), note, last, failure)
		log.Printf("с диска %s: %s", src.FolderName, note)
	}()
	_ = scheduled
	return true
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
// cleanSource deletes from the collection everything one added folder brought: by the manifest first,
// then by the module's own folder, because a manifest may have forgotten an earlier pass.
func (a *app) cleanSource(ctx context.Context, token string, src syncConfig) (removed int, failed int, err error) {
	if src.Bucket == "" {
		return 0, 0, fmt.Errorf("коллекция не выбрана")
	}
	files := make([]syncFile, 0, len(src.Files))
	for _, f := range src.Files {
		files = append(files, f)
	}
	folder, ferr := a.syncFolder(ctx, token, src.Bucket, src.Subfolder, false)
	if ferr != nil {
		return 0, 0, ferr
	}

	// 1. What the manifest knows.
	gone := map[string]bool{}
	for _, f := range files {
		doc := f.Key
		if doc == "" {
			if key, kerr := a.install.FindDoc(ctx, token, src.Bucket, folder, f.Name); kerr == nil {
				doc = key
			}
		}
		if doc == "" {
			continue // not found by name: the folder pass below may still have it
		}
		if derr := a.install.DeleteDoc(ctx, token, src.Bucket, doc, true); derr != nil {
			continue
		}
		gone[f.Name] = true
		removed++
	}

	// 2. Everything else in the folder the module writes into: the folder is the module's own place, so
	// a document there is the module's work even when the manifest has forgotten it.
	if folder != "" {
		if left, lerr := a.install.ListFolder(ctx, token, src.Bucket, folder, 500); lerr == nil {
			for _, name := range left {
				if gone[name] {
					continue
				}
				key, kerr := a.install.FindDoc(ctx, token, src.Bucket, folder, name)
				if kerr != nil {
					failed++
					continue
				}
				if derr := a.install.DeleteDoc(ctx, token, src.Bucket, key, true); derr != nil {
					failed++
					continue
				}
				removed++
			}
		}
	}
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
