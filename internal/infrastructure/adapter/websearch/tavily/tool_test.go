package tavily

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestToolInvokableRun(t *testing.T) {
	var gotPayload payload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"query": "hello",
			"results": [
				{"title": "First", "url": "https://example.com/1", "content": "first content", "score": 0.9, "id": "1"}
			],
			"response_time": 0.1,
			"request_id": "req-1"
		}`))
	}))
	defer server.Close()

	searcher := New(Config{Host: server.URL, APIKey: "test-key"}).(*impl)
	tool := searcher.Tool()

	info, err := tool.Info(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != WebSearchToolName {
		t.Fatalf("unexpected tool name: %q", info.Name)
	}

	output, err := tool.InvokableRun(t.Context(), `{
		"query": "hello",
		"max_results": 5,
		"search_depth": "advanced",
		"topic": "news",
		"include_answer": true,
		"include_domains": ["example.com"]
	}`)
	if err != nil {
		t.Fatal(err)
	}

	if gotPayload.Query != "hello" || gotPayload.MaxResults != 5 || gotPayload.SearchDepth != "advanced" ||
		gotPayload.Topic != "news" || !gotPayload.IncludeAnswer ||
		len(gotPayload.IncludeDomains) != 1 || gotPayload.IncludeDomains[0] != "example.com" {
		t.Fatalf("unexpected payload: %+v", gotPayload)
	}

	var items []webSearchToolResultItem
	if err := json.Unmarshal([]byte(output), &items); err != nil {
		t.Fatalf("decode tool output: %v", err)
	}
	if len(items) != 1 || items[0].Title != "First" || items[0].Url != "https://example.com/1" {
		t.Fatalf("unexpected items: %+v", items)
	}
}
