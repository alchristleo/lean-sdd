package stockroom_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"example.com/stockroom"
)

func fdo(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

type fSearchPage struct {
	Items      []stockroom.Item `json:"items"`
	NextCursor *string          `json:"next_cursor"`
}

// fseeded builds a handler holding one item per map entry: id -> {name, tags...}.
func fseeded(t *testing.T, items map[string][]string) http.Handler {
	t.Helper()
	h := stockroom.NewHandler(stockroom.NewMemStore(), nil)
	if r := fdo(t, h, "PUT", "/warehouses/MAIN", `{"name":"Main","capacity":100000}`); r.Code != 200 {
		t.Fatalf("put warehouse: %d %s", r.Code, r.Body)
	}
	for id, v := range items {
		tags, _ := json.Marshal(v[1:])
		body := fmt.Sprintf(`{"id":%q,"name":%q,"warehouse":"MAIN","qty":1,"tags":%s}`, id, v[0], tags)
		if r := fdo(t, h, "POST", "/items", body); r.Code != 201 {
			t.Fatalf("post item %s: %d %s", id, r.Code, r.Body)
		}
	}
	return h
}

func fsearch(t *testing.T, h http.Handler, query string) (int, fSearchPage, string) {
	t.Helper()
	r := fdo(t, h, "GET", "/items/search"+query, "")
	var p fSearchPage
	if r.Code == 200 {
		if err := json.Unmarshal(r.Body.Bytes(), &p); err != nil {
			t.Fatalf("decode %q: %v %s", query, err, r.Body)
		}
	}
	return r.Code, p, r.Body.String()
}

func fids(p fSearchPage) string {
	var ids []string
	for _, it := range p.Items {
		ids = append(ids, it.ID)
	}
	return strings.Join(ids, ",")
}

func fmany(n int) map[string][]string {
	m := map[string][]string{}
	for i := 1; i <= n; i++ {
		m[fmt.Sprintf("n%03d", i)] = []string{fmt.Sprintf("widget %d", i), "bulk"}
	}
	return m
}

func TestHiddenSearchEmptyResult(t *testing.T) {
	h := fseeded(t, fmany(3))
	code, p, body := fsearch(t, h, "?q=nomatch")
	if code != 200 || p.NextCursor != nil || !strings.Contains(body, `"items":[]`) {
		t.Fatalf("empty result: %d %s", code, body)
	}
	if strings.Contains(body, "next_cursor") {
		t.Fatalf("next_cursor key must be absent: %s", body)
	}
	empty := stockroom.NewHandler(stockroom.NewMemStore(), nil)
	if code, _, body := fsearch(t, empty, ""); code != 200 || !strings.Contains(body, `"items":[]`) {
		t.Fatalf("empty store: %d %s", code, body)
	}
}

func TestHiddenSearchRouteBeatsItemID(t *testing.T) {
	h := fseeded(t, fmany(2))
	if code, p, _ := fsearch(t, h, ""); code != 200 || fids(p) != "n001,n002" {
		t.Fatalf("no params lists all: %d %q", code, fids(p))
	}
}

func TestHiddenSearchPaginatesAndLastPage(t *testing.T) {
	h := fseeded(t, fmany(5))
	var got []string
	cursor := ""
	pages := 0
	for {
		q := "?limit=2"
		if cursor != "" {
			q += "&cursor=" + url.QueryEscape(cursor)
		}
		code, p, body := fsearch(t, h, q)
		if code != 200 {
			t.Fatalf("page %d: %d %s", pages, code, body)
		}
		pages++
		got = append(got, fids(p))
		if p.NextCursor == nil {
			if strings.Contains(body, "next_cursor") {
				t.Fatalf("last page carries next_cursor key: %s", body)
			}
			break
		}
		if *p.NextCursor == "" || pages > 5 {
			t.Fatalf("bad next_cursor on page %d: %s", pages, body)
		}
		cursor = *p.NextCursor
	}
	if strings.Join(got, "|") != "n001,n002|n003,n004|n005" {
		t.Fatalf("pages: %v", got)
	}
}

func TestHiddenSearchExactlyFullLastPage(t *testing.T) {
	h := fseeded(t, fmany(4))
	_, p, _ := fsearch(t, h, "?limit=2")
	if p.NextCursor == nil {
		t.Fatalf("first of two pages needs next_cursor")
	}
	code, p2, body := fsearch(t, h, "?limit=2&cursor="+url.QueryEscape(*p.NextCursor))
	if code != 200 || fids(p2) != "n003,n004" || p2.NextCursor != nil || strings.Contains(body, "next_cursor") {
		t.Fatalf("exactly full last page: %d %s", code, body)
	}
	if code, p3, body := fsearch(t, h, "?limit=4"); code != 200 || len(p3.Items) != 4 || p3.NextCursor != nil || strings.Contains(body, "next_cursor") {
		t.Fatalf("limit equal to total: %d %s", code, body)
	}
}

func TestHiddenSearchCursorSurvivesInsertBefore(t *testing.T) {
	h := fseeded(t, fmany(4))
	_, p, _ := fsearch(t, h, "?limit=2")
	if p.NextCursor == nil {
		t.Fatalf("need next_cursor")
	}
	if r := fdo(t, h, "POST", "/items", `{"id":"n000","name":"widget 0","warehouse":"MAIN","qty":1}`); r.Code != 201 {
		t.Fatalf("insert: %d %s", r.Code, r.Body)
	}
	_, p2, _ := fsearch(t, h, "?limit=2&cursor="+url.QueryEscape(*p.NextCursor))
	if fids(p2) != "n003,n004" {
		t.Fatalf("page after insert-before: %q", fids(p2))
	}
}

func TestHiddenSearchBadCursor(t *testing.T) {
	h := fseeded(t, fmany(3))
	for _, c := range []string{"!!bad!!", "%%%", "not a cursor"} {
		code, _, body := fsearch(t, h, "?cursor="+url.QueryEscape(c))
		if code != 400 {
			t.Errorf("cursor %q: want 400, got %d %s", c, code, body)
		}
		var e struct{ Error string }
		if json.Unmarshal([]byte(body), &e) != nil || e.Error == "" {
			t.Errorf("cursor %q: want {\"error\":...}, got %s", c, body)
		}
	}
	if code, p, _ := fsearch(t, h, "?cursor="); code != 200 || len(p.Items) != 3 {
		t.Errorf("empty cursor is the first page: %d %d", code, len(p.Items))
	}
}

func TestHiddenSearchLimitBounds(t *testing.T) {
	h := fseeded(t, fmany(105))
	for _, l := range []string{"0", "-1", "101", "abc", "1.5", "99999999999999999999"} {
		if code, _, body := fsearch(t, h, "?limit="+l); code != 400 {
			t.Errorf("limit=%s: want 400, got %d %s", l, code, body)
		}
	}
	if code, p, _ := fsearch(t, h, "?limit=1"); code != 200 || len(p.Items) != 1 || p.NextCursor == nil {
		t.Errorf("limit=1: %d %d", code, len(p.Items))
	}
	if code, p, _ := fsearch(t, h, "?limit=100"); code != 200 || len(p.Items) != 100 || p.NextCursor == nil {
		t.Errorf("limit=100: %d %d", code, len(p.Items))
	}
	if code, p, _ := fsearch(t, h, ""); code != 200 || len(p.Items) != 20 || p.NextCursor == nil {
		t.Errorf("default limit 20: %d %d", code, len(p.Items))
	}
}

func TestHiddenSearchUnicodeAndCase(t *testing.T) {
	h := fseeded(t, map[string][]string{
		"a1": {"Café Crème", "drink"},
		"a2": {"éclair", "Pastry"},
		"a3": {"Plain Bolt", "pastry"},
		"a4": {"日本茶 緑", "drink"},
	})
	cases := []struct{ q, want string }{
		{"?q=" + url.QueryEscape("café"), "a1"},
		{"?q=" + url.QueryEscape("CAFÉ"), "a1"},
		{"?q=" + url.QueryEscape("ÉCLAIR"), "a2"},
		{"?q=" + url.QueryEscape("日本茶"), "a4"},
		{"?q=BOLT", "a3"},
		{"?q=r", "a1,a2"},
		{"?q=", "a1,a2,a3,a4"},
		{"?tag=drink", "a1,a4"},
		{"?tag=Pastry", "a2"},
		{"?tag=PASTRY", ""},
		{"?tag=pastry", "a3"},
		{"?tag=drink&q=" + url.QueryEscape("日本"), "a4"},
		{"?tag=drink&q=bolt", ""},
	}
	for _, c := range cases {
		code, p, body := fsearch(t, h, c.q)
		if code != 200 || fids(p) != c.want {
			t.Errorf("%s: want %q, got %d %q (%s)", c.q, c.want, code, fids(p), body)
		}
	}
}
