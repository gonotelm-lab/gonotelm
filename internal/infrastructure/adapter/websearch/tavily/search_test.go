package tavily

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/port"
)

func TestFastSearchSuccess(t *testing.T) {
	var gotPayload payload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/search" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"query": "hello",
			"answer": "",
			"images": [],
			"results": [
				{"title": "First", "url": "https://example.com/1", "content": "first content", "score": 0.9, "id": "1"},
				{"title": "Second", "url": "https://example.com/2", "content": "second content", "score": 0.8, "id": "2"}
			],
			"response_time": 0.42,
			"usage": {"credits": 1},
			"request_id": "req-1"
		}`))
	}))
	defer server.Close()

	searcher := New(Config{Host: server.URL + "/", APIKey: "test-key"})
	result, err := searcher.Search(t.Context(), &port.WebSearchQuery{Query: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if gotPayload.Query != "hello" || gotPayload.SearchDepth != "basic" ||
		gotPayload.MaxResults != 10 || gotPayload.Topic != "general" {
		t.Fatalf("unexpected payload: %+v", gotPayload)
	}
	if len(result.Items) != 2 {
		t.Fatalf("want 2 items, got %d", len(result.Items))
	}
	if result.Items[0].Title != "First" || result.Items[0].Url != "https://example.com/1" ||
		result.Items[0].Content != "first content" {
		t.Fatalf("unexpected first item: %+v", result.Items[0])
	}
}

func TestSearchWithOptions(t *testing.T) {
	var gotPayload payload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":"hello","results":[],"response_time":0.1,"request_id":"req-1"}`))
	}))
	defer server.Close()

	searcher := New(Config{Host: server.URL, APIKey: "test-key"})
	_, err := searcher.Search(t.Context(), &port.WebSearchQuery{Query: "hello"},
		WithTopic("news"),
		WithChunksPerSource(2),
		WithTimeRange("week"),
		WithMaxAgeHours(24),
		WithIncludeAnswer(true),
		WithIncludeDomains("example.com", "example.org"),
		WithExcludeDomains("spam.com"),
		WithCountry("us"),
		WithLanguage("en"),
		WithSafeSearch(true),
	)
	if err != nil {
		t.Fatal(err)
	}
	if gotPayload.Topic != "news" || gotPayload.ChunksPerSource != 2 || gotPayload.TimeRange != "week" ||
		gotPayload.MaxAgeHours == nil || *gotPayload.MaxAgeHours != 24 || !gotPayload.IncludeAnswer ||
		len(gotPayload.IncludeDomains) != 2 || len(gotPayload.ExcludeDomains) != 1 ||
		gotPayload.Country != "us" || gotPayload.Language != "en" || !gotPayload.SafeSearch {
		t.Fatalf("unexpected payload: %+v", gotPayload)
	}
}

func TestFastSearchAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":{"error":"Unauthorized: missing or invalid API key."}}`))
	}))
	defer server.Close()

	searcher := New(Config{Host: server.URL, APIKey: "bad-key"})
	_, err := searcher.Search(t.Context(), &port.WebSearchQuery{Query: "hello"})
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), "status=401") ||
		!strings.Contains(err.Error(), "Unauthorized: missing or invalid API key.") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFastSearchValidationError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail":[{"loc":["body","query"],"msg":"Input should be a valid string","type":"string_type"}]}`))
	}))
	defer server.Close()

	searcher := New(Config{Host: server.URL, APIKey: "test-key"})
	_, err := searcher.Search(t.Context(), &port.WebSearchQuery{Query: "hello"})
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), "Input should be a valid string") {
		t.Fatalf("unexpected error: %v", err)
	}
}
