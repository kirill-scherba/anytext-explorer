// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Install is the AnyText installation this module works for. Everything the screen shows comes from
// here: the collections, the files and their state, the text the search holds of them.
type Install struct {
	base   string
	client *http.Client
}

// newInstall answers a client for the installation at base.
func newInstall(base string) *Install {
	return &Install{
		base: strings.TrimRight(strings.TrimSpace(base), "/"),
		// A collection of two hundred thousand files answers doc.list slowly, and a scan answers when
		// it is done: a short timeout would report a working installation as dead.
		client: &http.Client{Timeout: 10 * time.Minute},
	}
}

// Bucket is a collection of the installation with the folders it indexes.
type Bucket struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Folders     []string `json:"folders"`
	Builtin     string   `json:"builtin"`
}

// Doc is one file as the installation reports it (doc.list).
type Doc struct {
	Bucket         string `json:"bucket"`
	Key            string `json:"key"`
	Path           string `json:"path"`
	Name           string `json:"name"`
	Folder         string `json:"folder"`
	Kind           string `json:"kind"`
	State          string `json:"state"`
	Reason         string `json:"reason,omitempty"`
	Size           int64  `json:"size,omitempty"`
	ModTime        string `json:"mod_time,omitempty"`
	Description    string `json:"description,omitempty"`
	HasText        bool   `json:"has_text,omitempty"`
	HasDescription bool   `json:"has_description,omitempty"`
	HasAudio       bool   `json:"has_audio,omitempty"`
}

// DocList is the answer of doc.list.
type DocList struct {
	Counts    map[string]int `json:"counts"`
	Documents []Doc          `json:"documents"`
	Total     int            `json:"total"`
	Shown     int            `json:"shown"`
}

// DocText is the answer of doc.text: the texts the search holds for one document.
type DocText struct {
	Doc            string `json:"doc"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	Text           string `json:"text"`
	Description    string `json:"description"`
	Audio          string `json:"audio"`
	HasText        bool   `json:"has_text"`
	HasDescription bool   `json:"has_description"`
	HasAudio       bool   `json:"has_audio"`
	Truncated      bool   `json:"truncated"`
	Edited         bool   `json:"edited"`
	File           string `json:"file"`
	Folder         string `json:"folder"`
}

// Document states, as doc.list names them.
const (
	StateIndexed   = "indexed"
	StateSkipped   = "skipped"
	StateExcluded  = "excluded"
	StateUnscanned = "unscanned"
)

// command posts one command on behalf of a person and decodes its result into out.
//
// The person's account token travels with the request: the installation decides what that person may
// do, and a module that dropped the token would work as the owner for everybody
// (docs/MODULES.md, "What a module sees").
func (in *Install) command(ctx context.Context, token, cmd string, args map[string]any, out any) error {
	if args == nil {
		args = map[string]any{}
	}
	body, err := json.Marshal(map[string]any{"command": cmd, "args": args})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, in.base+"/api/command", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := in.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", in.base, err)
	}
	defer resp.Body.Close()
	// Forty thousand characters of a document, times four buffers: the answer to doc.text is large by
	// design and must not be cut at a megabyte.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return err
	}
	var answer struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return fmt.Errorf("%s: %s", cmd, snippet(raw))
	}
	if answer.Error != "" {
		return errors.New(answer.Error)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", cmd, http.StatusText(resp.StatusCode))
	}
	if out == nil || len(answer.Result) == 0 || string(answer.Result) == "null" {
		return nil
	}
	return json.Unmarshal(answer.Result, out)
}

// Collections lists the collections of the installation.
func (in *Install) Collections(ctx context.Context, token string) ([]Bucket, error) {
	var out []Bucket
	if err := in.command(ctx, token, "bucket.list", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Files answers every file of one collection with its state. One request per collection: the screen
// then walks the tree it already holds, and a click costs nothing.
func (in *Install) Files(ctx context.Context, token, bucket string) (*DocList, error) {
	var out DocList
	if err := in.command(ctx, token, "doc.list", map[string]any{
		"bucket": bucket, "limit": 200000,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Text answers what the search holds for one document.
func (in *Install) Text(ctx context.Context, token, bucket, doc string) (*DocText, error) {
	var out DocText
	if err := in.command(ctx, token, "doc.text", map[string]any{"bucket": bucket, "doc": doc}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Exclude takes a document out of the search and keeps the file where it is.
func (in *Install) Exclude(ctx context.Context, token, bucket, doc string) error {
	return in.command(ctx, token, "doc.delete", map[string]any{
		"bucket": bucket, "doc": doc, "delete_file": false,
	}, nil)
}

// Restore puts an excluded document back into the search.
func (in *Install) Restore(ctx context.Context, token, bucket, doc string) error {
	return in.command(ctx, token, "doc.restore", map[string]any{"bucket": bucket, "doc": doc}, nil)
}

// Describe asks the vision model what a picture shows.
func (in *Install) Describe(ctx context.Context, token, bucket, doc string) (string, error) {
	var out struct {
		Text string `json:"text"`
	}
	if err := in.command(ctx, token, "doc.describe", map[string]any{"bucket": bucket, "doc": doc}, &out); err != nil {
		return "", err
	}
	return out.Text, nil
}

// Scan brings the collection's index up to date. "changed" reads only what the scan has not seen or
// what has been rewritten since; "all" rebuilds the collection.
func (in *Install) Scan(ctx context.Context, token, bucket, mode string) (map[string]any, error) {
	if mode == "" {
		mode = "changed"
	}
	var out map[string]any
	if err := in.command(ctx, token, "bucket.scan", map[string]any{"bucket": bucket, "mode": mode}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// File answers the bytes of one document: the installation's own /api/file, asked with the person's
// token. The module never reads a disk, so a download is a copy of a copy.
func (in *Install) File(ctx context.Context, token, bucket, doc string) (io.ReadCloser, error) {
	u := in.base + "/api/file?" + url.Values{"bucket": {bucket}, "doc": {doc}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := in.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return nil, fmt.Errorf("%s: %s", doc, snippet(raw))
	}
	return resp.Body, nil
}

// Upload puts one file into a collection through the installation's own endpoint, so the file lands
// where the collection expects it and not where this program guesses. The body is streamed: a file of
// two hundred megabytes must not be kept in memory twice.
func (in *Install) Upload(ctx context.Context, token, bucket, name string, data io.Reader) error {
	_, err := in.UploadTo(ctx, token, bucket, "", name, data)
	return err
}

// UploadTo puts a file into a folder of a collection: the same endpoint, with the folder named.
// UploadTo answers the path the installation gave the file (what doc.delete wants as the key).
func (in *Install) UploadTo(ctx context.Context, token, bucket, folder, name string, data io.Reader) (string, error) {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		defer pw.Close()
		_ = mw.WriteField("bucket", bucket)
		if folder != "" {
			_ = mw.WriteField("folder", folder)
		}
		part, err := mw.CreateFormFile("file", name)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(part, data); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = mw.Close()
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, in.base+"/api/upload", pr)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := in.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var answer struct {
		Error string `json:"error"`
		Saved []struct {
			Path string `json:"path"`
			Name string `json:"name"`
		} `json:"saved"`
	}
	_ = json.Unmarshal(raw, &answer)
	if answer.Error != "" {
		return "", errors.New(answer.Error)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upload: %s", snippet(raw))
	}
	if len(answer.Saved) > 0 {
		return answer.Saved[0].Path, nil
	}
	return "", nil
}

// Move renames or moves the file of one document. An empty folder means the same folder, an empty
// name means the same name.
func (in *Install) Move(ctx context.Context, token, bucket, doc, folder, name, toBucket string) (map[string]any, error) {
	var out map[string]any
	args := map[string]any{"bucket": bucket, "doc": doc, "folder": folder, "name": name}
	// A document may move to another collection: the core moves the bytes and the index with them.
	if toBucket != "" && toBucket != bucket {
		args["to_bucket"] = toBucket
	}
	if err := in.command(ctx, token, "file.move", args, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes the file itself: the document leaves the search and the file leaves the disk.
func (in *Install) Delete(ctx context.Context, token, bucket, doc string) error {
	return in.command(ctx, token, "doc.delete", map[string]any{
		"bucket": bucket, "doc": doc, "delete_file": true,
	}, nil)
}

// SaveText keeps a person's correction of one of the three texts the search holds: the extracted
// text, the description of a picture, the transcript of a recording. It is the same correction the
// document window makes (doc.save_text), and the scan leaves it as typed.
func (in *Install) SaveText(ctx context.Context, token, bucket, doc, kind, text string) error {
	return in.command(ctx, token, "doc.save_text", map[string]any{
		"bucket": bucket, "doc": doc, "kind": kind, "text": text,
	}, nil)
}

// SaveRaw writes a text file itself: the notes and the markdown a person edits in place.
func (in *Install) SaveRaw(ctx context.Context, token, bucket, doc, text string) error {
	return in.command(ctx, token, "doc.save_raw", map[string]any{
		"bucket": bucket, "doc": doc, "text": text,
	}, nil)
}

// Permission is an "<img src>" address needs a permit that the browser can carry in the query: a
// browser cannot put an Authorization header on a picture, and the relay refuses an address without
// one (anytext-gallery, 23.11.2026). One permit serves the whole screen for ten minutes.
type Permission struct {
	Base      string `json:"base"`
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
}

// permits keeps the permit of this installation, shared by every request the module answers.
type permits struct {
	mu    sync.Mutex
	base  string
	token string
	until time.Time
}

// Permit answers the address pictures and downloads live under, and a fresh permit when the kept one
// is old. The document is only the door: the installation checks that it exists before the relay is
// asked.
func (in *Install) Permit(ctx context.Context, token, bucket, doc string, cache *permits, max int) (Permission, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.token != "" && time.Now().Before(cache.until) {
		return Permission{Base: cache.base, Token: cache.token, ExpiresIn: int(time.Until(cache.until).Seconds())}, true
	}
	if strings.TrimSpace(doc) == "" {
		return Permission{}, false
	}
	var answer struct {
		URL       string `json:"url"`
		ExpiresIn int    `json:"expires_in"`
	}
	if err := in.command(ctx, token, "media.link", map[string]any{
		"bucket": bucket, "doc": doc, "max": max,
	}, &answer); err != nil || answer.URL == "" {
		return Permission{}, false
	}
	parsed, err := url.Parse(answer.URL)
	if err != nil {
		return Permission{}, false
	}
	permit := parsed.Query().Get("mt")
	if permit == "" {
		return Permission{}, false
	}
	// The base is the address without the route: ".../s/<id>" for a relayed installation.
	cut := strings.Index(answer.URL, "/api/")
	if cut <= 0 {
		return Permission{}, false
	}
	ttl := answer.ExpiresIn
	if ttl <= 0 {
		ttl = 600
	}
	// Kept a little shorter than it lives: an address built at the last second is expired by the time
	// the picture is asked for.
	cache.base, cache.token = answer.URL[:cut], permit
	cache.until = time.Now().Add(time.Duration(ttl)*time.Second - 45*time.Second)
	return Permission{Base: cache.base, Token: permit, ExpiresIn: ttl}, true
}

// snippet shortens an answer for an error message: a screen has room for one line.
func snippet(raw []byte) string {
	s := strings.TrimSpace(string(raw))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	if s == "" {
		return "пустой ответ"
	}
	return s
}

// ExtractFile asks the installation for the text of one file: the same extractor the scan uses
// (pdfium, OCR, office formats). The file is not added to any collection - only its text comes back.
func (in *Install) ExtractFile(ctx context.Context, token, path string) (string, error) {
	var out struct {
		Pages []struct {
			Text  string `json:"text"`
			Error string `json:"error"`
		} `json:"pages"`
	}
	if err := in.command(ctx, token, "file.extract", map[string]any{"file_path": path}, &out); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, p := range out.Pages {
		if p.Error != "" || strings.TrimSpace(p.Text) == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(p.Text)
	}
	return b.String(), nil
}

// Folders answers the folders of a collection a file may be written to.
func (in *Install) Folders(ctx context.Context, token, bucket string) ([]string, error) {
	var out struct {
		Folders []string `json:"folders"`
	}
	if err := in.command(ctx, token, "upload.targets", map[string]any{"bucket": bucket}, &out); err != nil {
		return nil, err
	}
	return out.Folders, nil
}

// Mkdir creates a folder inside a collection and answers its path. A folder that already exists is
// not an error here: the caller asks every pass, and the second pass must not fail.
func (in *Install) Mkdir(ctx context.Context, token, bucket, parent, name string) (string, error) {
	var out struct {
		Path string `json:"path"`
	}
	err := in.command(ctx, token, "folder.mkdir", map[string]any{
		"bucket": bucket, "parent": parent, "name": name,
	}, &out)
	if err != nil {
		// "already exists" and "папка ... уже есть" are the same thing for the caller.
		if strings.Contains(strings.ToLower(err.Error()), "существует") || strings.Contains(strings.ToLower(err.Error()), "уже есть") {
			return "", nil
		}
		return "", err
	}
	return out.Path, nil
}

// DeleteDoc removes one document from a collection, and with deleteFile its file from the disk too.
func (in *Install) DeleteDoc(ctx context.Context, token, bucket, doc string, deleteFile bool) error {
	return in.command(ctx, token, "doc.delete", map[string]any{
		"bucket": bucket, "doc": doc, "delete_file": deleteFile,
	}, nil)
}

// FindDoc answers the key of a document by its folder and name: needed when the manifest was written
// before keys were kept, and wanted when a person moved a file and the key changed.
func (in *Install) FindDoc(ctx context.Context, token, bucket, folder, name string) (string, error) {
	var out struct {
		Documents []struct {
			Key    string `json:"key"`
			Name   string `json:"name"`
			Folder string `json:"folder"`
		} `json:"documents"`
	}
	if err := in.command(ctx, token, "doc.list", map[string]any{
		"bucket": bucket, "query": name, "limit": 50,
	}, &out); err != nil {
		return "", err
	}
	want := filepath.Base(folder)
	for _, d := range out.Documents {
		if d.Name == name && (folder == "" || filepath.Base(d.Folder) == want || d.Folder == want) {
			return d.Key, nil
		}
	}
	return "", fmt.Errorf("документ «%s» не найден в коллекции", name)
}

// ListFolder answers the names of the documents that live directly in one folder of a collection.
func (in *Install) ListFolder(ctx context.Context, token, bucket, folder string, limit int) ([]string, error) {
	var out struct {
		Documents []struct {
			Name   string `json:"name"`
			Folder string `json:"folder"`
		} `json:"documents"`
	}
	if err := in.command(ctx, token, "doc.list", map[string]any{
		"bucket": bucket, "limit": limit, "offset": 0,
	}, &out); err != nil {
		return nil, err
	}
	want := foldername(folder)
	var names []string
	for _, d := range out.Documents {
		if foldername(d.Folder) == want {
			names = append(names, d.Name)
		}
	}
	return names, nil
}

// foldername is the last segment of a folder path, either kind of slash.
func foldername(path string) string {
	path = strings.TrimRight(path, "/\\")
	if i := strings.LastIndexAny(path, "/\\"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// BucketFolders answers the folders a collection points at, as the installation has them.
func (in *Install) BucketFolders(ctx context.Context, token, bucket string) ([]string, error) {
	var all []struct {
		ID      string   `json:"id"`
		Folders []string `json:"folders"`
	}
	if err := in.command(ctx, token, "bucket.list", map[string]any{}, &all); err != nil {
		return nil, err
	}
	for _, b := range all {
		if b.ID == bucket {
			return b.Folders, nil
		}
	}
	return nil, fmt.Errorf("коллекция «%s» не найдена", bucket)
}

// DocKey answers the key of a file that lies in a collection: "<collection>/<folder name>/<path inside
// that folder>". That is the form doc.delete wants - the upload answers a file system path, and a path
// in the place of a key deletes nothing (server/docinfo.go, docPath, builds the same prefix).
func (in *Install) DocKey(ctx context.Context, token, bucket, path string) (string, error) {
	folders, err := in.BucketFolders(ctx, token, bucket)
	if err != nil {
		return "", err
	}
	for _, root := range folders {
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		return bucket + "/" + filepath.Base(root) + "/" + filepath.ToSlash(rel), nil
	}
	return "", fmt.Errorf("файл %s не лежит в коллекции «%s»", path, bucket)
}
