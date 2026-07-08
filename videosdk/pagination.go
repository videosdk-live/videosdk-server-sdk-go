package videosdk

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"iter"
)

// ListParams carries the pagination query parameters common to every list
// endpoint. Resource-specific list params embed it.
type ListParams struct {
	// Page is the 1-based page number. Defaults server-side to 1.
	Page *int
	// PerPage is the items per page. Server default is 10 or 20 depending on the resource.
	PerPage *int
	// Cursor is an opaque cursor from a previous [Page.NextCursor]. Overrides Page/PerPage.
	Cursor string
}

// PageInfo is normalized pagination metadata, consistent across all list endpoints.
type PageInfo struct {
	CurrentPage int
	PerPage     int
	LastPage    int
	Total       int
}

// itemMapper converts a raw JSON list item into a typed value. Most resources use
// [unmarshalItem]; a few post-process (e.g. surfacing `id` from `callId`).
type itemMapper[T any] func(json.RawMessage) (T, error)

// fetchPageFunc fetches one raw page for a resolved 1-based page and perPage.
type fetchPageFunc func(ctx context.Context, page, perPage *int) (json.RawMessage, error)

// Page is a page of list results. It exposes this page's Data and a cursor to the
// next page, and can walk every page via [Page.All] or [Page.NextPage].
type Page[T any] struct {
	// Data holds the items on this page.
	Data []T

	pageInfo   PageInfo
	nextCursor string
	fetch      fetchPageFunc
	dataKey    string
	mapFn      itemMapper[T]
}

// PageInfo returns this page's normalized pagination metadata.
func (p *Page[T]) PageInfo() PageInfo { return p.pageInfo }

// Total returns the total item count across all pages (when the API reports it).
func (p *Page[T]) Total() int { return p.pageInfo.Total }

// NextCursor returns the opaque cursor for the next page, or "" if this is the last.
func (p *Page[T]) NextCursor() string { return p.nextCursor }

// HasNextPage reports whether another page is available.
func (p *Page[T]) HasNextPage() bool { return p.nextCursor != "" }

// NextPage fetches the next page, or returns (nil, nil) if there is none.
func (p *Page[T]) NextPage(ctx context.Context) (*Page[T], error) {
	if p.nextCursor == "" || p.fetch == nil {
		return nil, nil
	}
	return paginate(ctx, p.fetch, ListParams{Cursor: p.nextCursor}, p.dataKey, p.mapFn)
}

// All iterates every item across all pages, fetching subsequent pages on demand.
// On a fetch error it yields the zero value with a non-nil error and stops:
//
//	for room, err := range page.All(ctx) {
//	    if err != nil { return err }
//	    fmt.Println(room.RoomID)
//	}
func (p *Page[T]) All(ctx context.Context) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		page := p
		for page != nil {
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNextPage() {
				return
			}
			next, err := page.NextPage(ctx)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			page = next
		}
	}
}

// autoPage drives a list method into an auto-paging iterator, surfacing an error
// from the first fetch (or any subsequent one) through the iterator.
func autoPage[T any](ctx context.Context, first func() (*Page[T], error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		page, err := first()
		if err != nil {
			var zero T
			yield(zero, err)
			return
		}
		for item, err := range page.All(ctx) {
			if !yield(item, err) {
				return
			}
		}
	}
}

// unmarshalItem is the default [itemMapper]: JSON-decode the raw item into T.
func unmarshalItem[T any](raw json.RawMessage) (T, error) {
	var v T
	err := json.Unmarshal(raw, &v)
	return v, err
}

// paginate performs one list request and wraps it in a [Page] that can fetch
// subsequent pages. dataKey names the response array field (usually "data").
func paginate[T any](
	ctx context.Context,
	fetch fetchPageFunc,
	params ListParams,
	dataKey string,
	mapFn itemMapper[T],
) (*Page[T], error) {
	if mapFn == nil {
		mapFn = unmarshalItem[T]
	}
	page, perPage := resolvePageParams(params)
	raw, err := fetch(ctx, page, perPage)
	if err != nil {
		return nil, err
	}
	items, info, err := normalizeRawPage(raw, dataKey)
	if err != nil {
		return nil, err
	}
	data := make([]T, 0, len(items))
	for _, it := range items {
		v, err := mapFn(it)
		if err != nil {
			return nil, err
		}
		data = append(data, v)
	}
	nextCursor := ""
	if info.CurrentPage < info.LastPage && len(items) > 0 {
		nextCursor = encodeCursor(cursorState{Page: info.CurrentPage + 1, PerPage: info.PerPage})
	}
	return &Page[T]{
		Data:       data,
		pageInfo:   info,
		nextCursor: nextCursor,
		fetch:      fetch,
		dataKey:    dataKey,
		mapFn:      mapFn,
	}, nil
}

// staticPage wraps an already-materialized slice in a single, complete Page (used
// by endpoints that return a flat array, e.g. connectors, or that drain all pages).
func staticPage[T any](data []T) *Page[T] {
	return &Page[T]{Data: data, pageInfo: PageInfo{CurrentPage: 1, PerPage: len(data), LastPage: 1, Total: len(data)}}
}

/* ----------------------------- normalization ------------------------------ */

// normalizeRawPage extracts the item array and pagination metadata from a raw list
// response. It handles the standard {pageInfo,data}, the {pagination,data} variant,
// alternate data keys (recordings/batchCalls/records/…), and bare arrays.
func normalizeRawPage(raw json.RawMessage, dataKey string) ([]json.RawMessage, PageInfo, error) {
	trimmed := bytes.TrimLeft(raw, " \t\r\n")
	if len(trimmed) == 0 {
		return nil, PageInfo{CurrentPage: 1, LastPage: 1}, nil
	}
	if trimmed[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil {
			return nil, PageInfo{}, err
		}
		n := len(arr)
		return arr, PageInfo{CurrentPage: 1, PerPage: n, LastPage: 1, Total: n}, nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, PageInfo{}, err
	}

	var arr []json.RawMessage
	if d, ok := obj[dataKey]; ok {
		_ = json.Unmarshal(d, &arr)
	} else if d, ok := obj["data"]; ok {
		_ = json.Unmarshal(d, &arr)
	}
	n := len(arr)

	if pi, ok := obj["pageInfo"]; ok {
		m := numMap(pi)
		// Some endpoints (e.g. agent console-logs) key pageInfo with page/totalPages.
		return arr, PageInfo{
			CurrentPage: numOr(m, "currentPage", numOr(m, "page", 1)),
			PerPage:     numOr(m, "perPage", n),
			LastPage:    numOr(m, "lastPage", numOr(m, "totalPages", 1)),
			Total:       numOr(m, "total", n),
		}, nil
	}
	if pg, ok := obj["pagination"]; ok {
		m := numMap(pg)
		return arr, PageInfo{
			CurrentPage: numOr(m, "page", 1),
			PerPage:     numOr(m, "perPage", n),
			LastPage:    numOr(m, "totalPages", 1),
			Total:       numOr(m, "total", n),
		}, nil
	}
	return arr, PageInfo{CurrentPage: 1, PerPage: n, LastPage: 1, Total: n}, nil
}

func numMap(raw json.RawMessage) map[string]any {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	return m
}

func numOr(m map[string]any, key string, def int) int {
	if v, ok := m[key]; ok {
		if f, ok := v.(float64); ok {
			return int(f)
		}
	}
	return def
}

/* -------------------------------- cursors --------------------------------- */

type cursorState struct {
	Page    int `json:"page"`
	PerPage int `json:"perPage,omitempty"`
}

func encodeCursor(s cursorState) string {
	b, _ := json.Marshal(s)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(cursor string) cursorState {
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return cursorState{Page: 1}
	}
	var s cursorState
	if err := json.Unmarshal(b, &s); err != nil || s.Page < 1 {
		return cursorState{Page: 1}
	}
	return s
}

func resolvePageParams(p ListParams) (page, perPage *int) {
	if p.Cursor != "" {
		st := decodeCursor(p.Cursor)
		pg := st.Page
		page = &pg
		if st.PerPage > 0 {
			pp := st.PerPage
			perPage = &pp
		}
		return page, perPage
	}
	return p.Page, p.PerPage
}
