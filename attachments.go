package jira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// Attachment operations in this file cover attachment listing, upload, metadata, and download.

// Attachment provides minimal metadata for an issue attachment.
type Attachment struct {
	// ID is the Jira attachment identifier.
	ID string `json:"id"`
	// Filename is the display name of the attachment in Jira.
	Filename string `json:"filename"`
	// Size is the attachment size in bytes.
	Size int64 `json:"size"`
	// Author is the user that uploaded the attachment when Jira includes author details.
	Author *struct {
		// DisplayName is the uploader's display name.
		DisplayName string `json:"displayName"`
	} `json:"author"`
	// Content is the direct attachment content URL returned by Jira.
	Content string `json:"content"`
}

// UnmarshalJSON accepts Jira attachment metadata where the attachment ID may
// be serialized as either a JSON string or number.
func (a *Attachment) UnmarshalJSON(data []byte) error {
	type attachmentWire struct {
		ID       json.RawMessage `json:"id"`
		Filename string          `json:"filename"`
		Size     int64           `json:"size"`
		Author   *struct {
			DisplayName string `json:"displayName"`
		} `json:"author"`
		Content string `json:"content"`
	}

	var wire attachmentWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	id, err := decodeAttachmentID(wire.ID)
	if err != nil {
		return err
	}
	a.ID = id
	a.Filename = wire.Filename
	a.Size = wire.Size
	a.Author = wire.Author
	a.Content = wire.Content
	return nil
}

func decodeAttachmentID(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&n); err == nil {
		return n.String(), nil
	}
	return "", fmt.Errorf("decode attachment id: unsupported JSON value %s", string(raw))
}

// ListAttachments fetches attachments via issue fields=attachment.
func (c *Client) ListAttachments(ctx context.Context, idOrKey string) ([]Attachment, error) {
	var out struct {
		Fields struct {
			Attachments []Attachment `json:"attachment"`
		} `json:"fields"`
	}
	q := make(url.Values)
	q.Set("fields", "attachment")
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/issue/"+c.pathSegment(idOrKey), q, nil, &out); err != nil {
		return nil, err
	}
	return out.Fields.Attachments, nil
}

// UploadAttachment uploads a single attachment. Name is the filename as shown in Jira.
func (c *Client) UploadAttachment(ctx context.Context, idOrKey, name string, r io.Reader) ([]Attachment, error) {
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)

	// Write multipart in a goroutine
	go func() {
		defer pw.Close()
		defer mw.Close()
		fw, err := mw.CreateFormFile("file", name)
		if err != nil {
			pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(fw, r); err != nil {
			pw.CloseWithError(err)
			return
		}
	}()

	headers := map[string]string{
		"Content-Type":      mw.FormDataContentType(),
		"X-Atlassian-Token": "no-check",
		"Accept":            "application/json",
	}
	var out []Attachment
	if err := c.doWithHeaders(ctx, http.MethodPost, "/rest/api/3/issue/"+c.pathSegment(idOrKey)+"/attachments", nil, pr, &out, headers); err != nil {
		return nil, err
	}
	return out, nil
}

// GetAttachment fetches attachment metadata by ID.
func (c *Client) GetAttachment(ctx context.Context, id string) (*Attachment, error) {
	var out Attachment
	if err := c.do(ctx, http.MethodGet, "/rest/api/3/attachment/"+c.pathSegment(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DownloadAttachment streams the content URL to w using the client's auth headers.
// It performs a direct GET against the attachment content URL.
func (c *Client) DownloadAttachment(ctx context.Context, contentURL string, w io.Writer) error {
	safeURL, err := validateOutboundURL(contentURL, c.baseURL, c.opts.attachmentAllowHosts, c.opts.allowInsecureAttach)
	if err != nil {
		return fmt.Errorf("download attachment blocked by host policy: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, safeURL.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.authHeader)
	// carry over UA and headers
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	res, err := c.hc.Do(req) // #nosec G704 -- contentURL is validated by ValidateOutboundURL before request dispatch.
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("download attachment: %s: %s", res.Status, strings.TrimSpace(string(b)))
	}
	_, err = io.Copy(w, res.Body)
	return err
}
