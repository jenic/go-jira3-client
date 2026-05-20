package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestAttachments_ListUploadDownload(t *testing.T) {
	var downloaded bytes.Buffer
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/issue/ABC-1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"fields": map[string]any{"attachment": []map[string]any{{"id": "att-1", "filename": "a.txt", "size": 3, "content": r.Host + "/download/att-1"}}}})
	})
	mux.HandleFunc("/rest/api/3/issue/ABC-1/attachments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Atlassian-Token") != "no-check" {
			t.Fatalf("missing no-check header")
		}
		mr, err := r.MultipartReader()
		if err != nil {
			t.Fatalf("no multipart: %v", err)
		}
		// consume parts
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, part)
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": "att-2", "filename": "b.txt", "size": 4, "content": r.Host + "/download/att-2"}})
	})
	mux.HandleFunc("/rest/api/3/attachment/att-2", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "att-2", "filename": "b.txt", "size": 4, "content": "http://" + r.Host + "/download/att-2"})
	})
	mux.HandleFunc("/download/att-2", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "data")
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// list
	atts, err := cl.ListAttachments(ctx, "ABC-1")
	if err != nil || len(atts) != 1 {
		t.Fatalf("list: %v %v", err, atts)
	}
	// upload
	up, err := cl.UploadAttachment(ctx, "ABC-1", "b.txt", bytes.NewReader([]byte("data")))
	if err != nil || len(up) != 1 || up[0].ID != "att-2" {
		t.Fatalf("upload: %v %v", err, up)
	}
	// get + download
	meta, err := cl.GetAttachment(ctx, "att-2")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if err := cl.DownloadAttachment(ctx, meta.Content, &downloaded); err != nil {
		t.Fatalf("download: %v", err)
	}
	if downloaded.String() != "data" {
		t.Fatalf("downloaded=%q", downloaded.String())
	}
}

func TestGetAttachment_AcceptsNumericID(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/api/3/attachment/349383", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":       349383,
			"filename": "attach.txt",
			"size":     17,
			"content":  "http://" + r.Host + "/download/349383",
		})
	})
	ts := testutil.NewServer(t, mux)
	defer ts.Close()

	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	meta, err := cl.GetAttachment(context.Background(), "349383")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if meta.ID != "349383" {
		t.Fatalf("meta.ID = %q, want %q", meta.ID, "349383")
	}
}

func TestDownloadAttachment_HostPolicy(t *testing.T) {
	base := testutil.NewServer(t, http.NewServeMux())
	defer base.Close()

	cl, err := NewClient(newTestConfig(base.URL))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if err := cl.DownloadAttachment(context.Background(), "https://example.org/download.bin", io.Discard); err == nil {
		t.Fatalf("expected blocked download for foreign host")
	}
}

func TestDownloadAttachment_HostAllowlist(t *testing.T) {
	base := testutil.NewServer(t, http.NewServeMux())
	defer base.Close()
	media := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer media.Close()
	mediaURL, err := url.Parse(media.URL)
	if err != nil {
		t.Fatalf("parse media URL: %v", err)
	}

	cfg := newTestConfig(base.URL, func(c *Config) {
		c.AttachmentAllowHosts = []string{mediaURL.Hostname()}
	})
	cl, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if err := cl.DownloadAttachment(context.Background(), media.URL, io.Discard); err != nil {
		t.Fatalf("allowlisted download should succeed: %v", err)
	}
}

func TestDownloadAttachment_BlocksHTTPSDowngrade(t *testing.T) {
	requests := 0
	target := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = io.WriteString(w, "unexpected")
	}))
	defer target.Close()
	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatalf("parse target URL: %v", err)
	}

	cl, err := NewClient(newTestConfig("https://" + targetURL.Host))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if err := cl.DownloadAttachment(context.Background(), target.URL, io.Discard); err == nil {
		t.Fatalf("expected HTTPS downgrade to be blocked")
	}
	if requests != 0 {
		t.Fatalf("download made %d requests before blocking", requests)
	}
}

func TestDownloadAttachment_AllowlistDoesNotBypassDowngradeBlock(t *testing.T) {
	requests := 0
	target := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = io.WriteString(w, "unexpected")
	}))
	defer target.Close()
	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatalf("parse target URL: %v", err)
	}

	cl, err := NewClient(newTestConfig("https://jira.example", func(c *Config) {
		c.AttachmentAllowHosts = []string{targetURL.Hostname()}
	}))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if err := cl.DownloadAttachment(context.Background(), target.URL, io.Discard); err == nil {
		t.Fatalf("expected allowlist not to bypass HTTPS downgrade block")
	}
	if requests != 0 {
		t.Fatalf("download made %d requests before blocking", requests)
	}
}

func TestDownloadAttachment_AllowInsecureDowngradeOverride(t *testing.T) {
	requests := 0
	target := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = io.WriteString(w, "ok")
	}))
	defer target.Close()
	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatalf("parse target URL: %v", err)
	}

	cl, err := NewClient(newTestConfig("https://"+targetURL.Host, func(c *Config) {
		c.AllowInsecureAttachmentDownloads = true
	}))
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if err := cl.DownloadAttachment(context.Background(), target.URL, io.Discard); err != nil {
		t.Fatalf("expected explicit override to permit download: %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests=%d want 1", requests)
	}
}
