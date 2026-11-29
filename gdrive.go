// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

// gdrive.go — Google Drive as one provider.
//
// One permission is asked for: drive.readonly. Nothing is written to the drive, so the module cannot
// damage anything there; a file reaches the person only as a copy into a collection, and that copy is
// their own decision (docs/PRIVACY.md in anytext-gui).
//
// The REST calls are written by hand rather than through google.golang.org/api: three endpoints are
// used, and the generated client would bring a megabyte of code and its own idea of the module's
// versioning.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	gdriveID    = "gdrive"
	gdriveLabel = "Google Диск"
	// driveBase is the REST root; a field of the provider, so a test answers from its own server.
	driveBase = "https://www.googleapis.com/drive/v3"
	// driveAbout is where the connected account is named.
	driveAbout = "https://www.googleapis.com/oauth2/v3/userinfo"
)

// gdrive is Google Drive for one installation.
type gdrive struct {
	d    *disks
	base string
}

func newGDrive(d *disks) *gdrive { return &gdrive{d: d, base: driveBase} }

func (g *gdrive) ID() string    { return gdriveID }
func (g *gdrive) Label() string { return gdriveLabel }

// oauthConfig answers the client of the module with the redirect of this flow.
func (g *gdrive) oauthConfig(redirect string) (*oauth2.Config, error) {
	if err := g.d.loadConfig(); err != nil {
		return nil, err
	}
	g.d.mu.Lock()
	cfg := g.d.cfg
	g.d.mu.Unlock()
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  redirect,
		Scopes:       []string{"https://www.googleapis.com/auth/drive.readonly", "openid", "email"},
		Endpoint:     google.Endpoint,
	}, nil
}

// AuthURL starts the flow: a listener on loopback, then the address of the consent screen.
func (g *gdrive) AuthURL() (string, error) {
	redirect, err := g.d.listen(gdriveID)
	if err != nil {
		return "", err
	}
	cfg, err := g.oauthConfig(redirect)
	if err != nil {
		return "", err
	}
	// A listener without an answer would leak: the flow is served in the background and its error is
	// remembered for the screen.
	go func() {
		err := g.d.serve(gdriveID, redirect, func(ctx context.Context, code string) (string, error) {
			return g.finish(ctx, cfg, code)
		})
		if err != nil {
			g.d.setError(gdriveID, err.Error())
		}
	}()
	return cfg.AuthCodeURL("anytext", oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent")), nil
}

// FinishManual finishes a flow from the address the browser was sent to. A person who reaches this
// module through the relay runs the browser on another computer, so the loopback page fails there;
// the code in their address bar is the same code the listener was waiting for.
func (g *gdrive) FinishManual(ctx context.Context, address string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Host == "" {
		return "", errors.New("вставьте адрес из строки браузера целиком")
	}
	if msg := u.Query().Get("error"); msg != "" {
		return "", fmt.Errorf("Google отказал: %s", msg)
	}
	code := u.Query().Get("code")
	if code == "" {
		return "", errors.New("в адресе нет кода — скопируйте адрес, на который перебросило после согласия")
	}
	redirect := g.d.redirect(gdriveID)
	if redirect == "" {
		return "", errors.New("начните подключение заново: адрес возврата потерян")
	}
	cfg, err := g.oauthConfig(redirect)
	if err != nil {
		return "", err
	}
	return g.finish(ctx, cfg, code)
}

// finish exchanges the code, asks who the account is and stores the token.
func (g *gdrive) finish(ctx context.Context, cfg *oauth2.Config, code string) (string, error) {
	tok, err := cfg.Exchange(ctx, code)
	if err != nil {
		return "", fmt.Errorf("обмен кода: %w", err)
	}
	if err := g.d.saveToken(gdriveID, tok); err != nil {
		return "", err
	}
	g.d.setError(gdriveID, "")
	return g.Account(ctx)
}

// token answers the stored token, refreshed when it is old. A refreshed token is written back: the
// person should not have to agree again because a machine was asleep for a month.
func (g *gdrive) token(ctx context.Context) (*oauth2.Token, error) {
	data, err := os.ReadFile(g.d.tokenPath(gdriveID))
	if err != nil {
		return nil, errors.New("Диск не подключён")
	}
	var tok oauth2.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, fmt.Errorf("токен не читается: %v", err)
	}
	cfg, err := g.oauthConfig("")
	if err != nil {
		return nil, err
	}
	src := cfg.TokenSource(ctx, &tok)
	fresh, err := src.Token()
	if err != nil {
		return nil, fmt.Errorf("токен не обновляется — подключите Диск заново: %v", err)
	}
	if fresh.AccessToken != tok.AccessToken {
		_ = g.d.saveToken(gdriveID, fresh)
	}
	return fresh, nil
}

// client answers an HTTP client with the access token of the person.
func (g *gdrive) client(ctx context.Context) (*http.Client, error) {
	tok, err := g.token(ctx)
	if err != nil {
		return nil, err
	}
	return oauth2.NewClient(ctx, oauth2.StaticTokenSource(tok)), nil
}

// getJSON performs one GET and decodes the answer.
func (g *gdrive) getJSON(ctx context.Context, address string, out any) error {
	client, err := g.client(ctx)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("Google ответил %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Account answers the address of the connected account and the name to show.
func (g *gdrive) Account(ctx context.Context) (string, error) {
	var info struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := g.getJSON(ctx, driveAbout, &info); err != nil {
		return "", err
	}
	if info.Email == "" {
		return "", errors.New("Google не назвал аккаунт")
	}
	if info.Name != "" {
		return info.Name + " <" + info.Email + ">", nil
	}
	return info.Email, nil
}

// driveFile is the shape Drive answers with; fields are asked for by name, so nothing else arrives.
type driveFile struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MimeType     string `json:"mimeType"`
	Size         string `json:"size"`
	ModifiedTime string `json:"modifiedTime"`
	Thumbnail    string `json:"thumbnailLink"`
	WebViewLink  string `json:"webViewLink"`
}

type driveList struct {
	Files         []driveFile `json:"files"`
	NextPageToken string      `json:"nextPageToken"`
}

const fileFields = "id,name,mimeType,size,modifiedTime,thumbnailLink,webViewLink"

// exportAs answers the text form of a native Google document, or "" when the file has its own bytes.
func exportAs(mime string) string {
	switch mime {
	case "application/vnd.google-apps.document":
		return "text/plain"
	case "application/vnd.google-apps.spreadsheet":
		return "text/csv"
	case "application/vnd.google-apps.presentation":
		return "text/plain"
	case "application/vnd.google-apps.folder":
		return ""
	}
	if strings.HasPrefix(mime, "application/vnd.google-apps.") {
		// A form, a drawing, a script: Drive exports none of them to text, and pretending otherwise
		// would give an empty document with no explanation.
		return ""
	}
	return ""
}

// toEntry turns one Drive file into the shape of the screen.
func toEntry(f driveFile) Entry {
	dir := f.MimeType == "application/vnd.google-apps.folder"
	export := exportAs(f.MimeType)
	var size int64
	fmt.Sscanf(f.Size, "%d", &size)
	return Entry{
		ID:       f.ID,
		Name:     f.Name,
		Dir:      dir,
		Size:     size,
		Modified: f.ModifiedTime,
		Mime:     f.MimeType,
		Native:   !dir && export == "",
		ExportAs: export,
		Thumb:    f.Thumbnail,
		Web:      f.WebViewLink,
	}
}

// List answers the children of a folder; an empty id means the root of the drive.
func (g *gdrive) List(ctx context.Context, id string) ([]Entry, error) {
	parent := id
	if parent == "" {
		parent = "root"
	}
	out := []Entry{}
	token := ""
	for page := 0; page < 40; page++ { // 40 pages of 200 is more than a person browses by hand
		q := url.Values{}
		q.Set("q", fmt.Sprintf("'%s' in parents and trashed = false", parent))
		q.Set("fields", "nextPageToken,files("+fileFields+")")
		q.Set("pageSize", "200")
		q.Set("orderBy", "folder,name")
		if token != "" {
			q.Set("pageToken", token)
		}
		var list driveList
		if err := g.getJSON(ctx, g.base+"/files?"+q.Encode(), &list); err != nil {
			return nil, err
		}
		for _, f := range list.Files {
			out = append(out, toEntry(f))
		}
		if list.NextPageToken == "" {
			break
		}
		token = list.NextPageToken
	}
	return sortedEntries(out), nil
}

// Root answers the drive itself, so the tree has a name and an id to start from.
func (g *gdrive) Root(ctx context.Context) (Entry, error) {
	var f driveFile
	q := url.Values{}
	q.Set("fields", fileFields)
	if err := g.getJSON(ctx, g.base+"/files/root?"+q.Encode(), &f); err != nil {
		return Entry{}, err
	}
	e := toEntry(f)
	e.Dir = true
	return e, nil
}

// Open answers the bytes of a file, or the exported text of a native document.
func (g *gdrive) Open(ctx context.Context, id string) (io.ReadCloser, string, error) {
	client, err := g.client(ctx)
	if err != nil {
		return nil, "", err
	}
	var meta driveFile
	q := url.Values{}
	q.Set("fields", "id,name,mimeType")
	if err := g.getJSON(ctx, g.base+"/files/"+url.PathEscape(id)+"?"+q.Encode(), &meta); err != nil {
		return nil, "", err
	}
	address := g.base + "/files/" + url.PathEscape(id) + "?alt=media"
	contentType := meta.MimeType
	if export := exportAs(meta.MimeType); export != "" {
		address = g.base + "/files/" + url.PathEscape(id) + "/export?mimeType=" + url.QueryEscape(export)
		contentType = export
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		resp.Body.Close()
		return nil, "", fmt.Errorf("Google ответил %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return resp.Body, contentType, nil
}

// Text answers the exported text of a native document; a file with bytes answers an error, because
// its text is extracted by AnyText from the copy, not by Drive.
func (g *gdrive) Text(ctx context.Context, id string) (string, error) {
	body, _, err := g.Open(ctx, id)
	if err != nil {
		return "", err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, 32<<20))
	if err != nil {
		return "", err
	}
	return string(data), nil
}
