package jira

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/jenic/go-jira3-client/internal/testutil"
)

func TestSearchUsersPageIteration(t *testing.T) {
	var starts []int
	const query = "Alice & Bob+team@example.com"
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/rest/api/3/user/search" || r.URL.Query().Get("query") != query || r.URL.Query().Get("maxResults") != "50" || len(r.URL.Query()) != 3 {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		start, err := strconv.Atoi(r.URL.Query().Get("startAt"))
		if err != nil {
			t.Error(err)
		}
		starts = append(starts, start)
		users := []User{}
		for i := start; i < start+50 && i < 51; i++ {
			users = append(users, User{AccountID: strconv.Itoa(i), DisplayName: "Alice", Active: true})
		}
		if start == 50 {
			users[0].Email = query
		}
		_ = json.NewEncoder(w).Encode(users)
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	var all []User
	for start := 0; ; start += 50 {
		page, err := cl.SearchUsersPage(context.Background(), query, start, 50)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, page...)
		if len(page) < 50 {
			break
		}
	}
	if !reflect.DeepEqual(starts, []int{0, 50}) || len(all) != 51 || all[50].Email != query || !all[50].Active || all[0].Email != "" {
		t.Fatalf("starts=%v users=%+v", starts, all)
	}
}

func TestSearchUsersPageExactPageMultipleAndEmpty(t *testing.T) {
	var starts []string
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := r.URL.Query().Get("startAt")
		starts = append(starts, start)
		if start == "0" {
			_, _ = w.Write([]byte(`[{"accountId":"a"},{"accountId":"b"}]`))
		} else {
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for start := 0; ; start += 2 {
		page, err := cl.SearchUsersPage(context.Background(), "alice", start, 2)
		if err != nil {
			t.Fatal(err)
		}
		total += len(page)
		if len(page) < 2 {
			break
		}
	}
	if total != 2 || !reflect.DeepEqual(starts, []string{"0", "2"}) {
		t.Fatalf("total=%d starts=%v", total, starts)
	}
}

func TestSearchUsersPageRejectsIncompleteSearch(t *testing.T) {
	requests := 0
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		users := make([]User, 50)
		_ = json.NewEncoder(w).Encode(users)
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	for start := 0; start <= 1000; start += 50 {
		page, err := cl.SearchUsersPage(context.Background(), "a", start, 50)
		if start == 1000 {
			if err == nil || !strings.Contains(err.Error(), "refine") {
				t.Fatalf("incomplete search accepted: %v", err)
			}
		} else if err != nil || len(page) != 50 {
			t.Fatalf("page at %d: %v %v", start, page, err)
		}
	}
	if requests != 20 {
		t.Fatalf("requests=%d", requests)
	}
}

func TestSearchUsersPageValidation(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid request reached transport") }))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query      string
		start, max int
	}{
		{"", 0, 50}, {" ", 0, 50}, {"a", -1, 50}, {"a", 0, 0}, {"a", 0, -1},
		{"a", 1000, 1}, {"a", 950, 51}, {"a", 0, 1001}, {"a", int(^uint(0) >> 1), 50},
	} {
		if _, err := cl.SearchUsersPage(context.Background(), tc.query, tc.start, tc.max); err == nil {
			t.Fatalf("accepted: %+v", tc)
		}
	}
}

func TestSearchUsersPageErrors(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"errorMessages":["lookup failed"]}`))
			}))
			defer ts.Close()
			cl, err := NewClient(newTestConfig(ts.URL))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := cl.SearchUsersPage(context.Background(), "a", 0, 50); err == nil || !strings.Contains(err.Error(), "lookup failed") {
				t.Fatalf("error: %v", err)
			}
		})
	}
	cl, err := NewClient(newTestConfig("http://unused.invalid"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := cl.SearchUsersPage(ctx, "a", 0, 50); !errors.Is(err, context.Canceled) {
		t.Fatalf("error: %v", err)
	}
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`[`)) }))
	defer ts.Close()
	cl, err = NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cl.SearchUsersPage(context.Background(), "a", 0, 50); err == nil {
		t.Fatal("malformed response accepted")
	}
}

func TestSearchUsersLegacyRequestUnchanged(t *testing.T) {
	ts := testutil.NewServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("startAt") {
			t.Error("legacy method gained paging arguments")
		}
		if r.URL.Query().Get("query") != "a" || r.URL.Query().Get("maxResults") != "50" {
			t.Errorf("query: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer ts.Close()
	cl, err := NewClient(newTestConfig(ts.URL))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cl.SearchUsers(context.Background(), "a", 50); err != nil {
		t.Fatal(err)
	}
}
