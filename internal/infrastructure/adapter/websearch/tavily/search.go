package tavily

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/port"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/httpclient"
)

const (
	defaultHost = "https://api.tavily.com"
)

type Config struct {
	Host   string
	APIKey string
}

func (c *Config) applyDefaults() {
	if c.Host == "" {
		c.Host = defaultHost
	}
}

type impl struct {
	c  Config
	hc *http.Client
}

func New(c Config) port.WebSearcher {
	c.applyDefaults()
	builder := httpclient.NewBuilder(nil)

	return &impl{
		hc: builder.Build(),
		c:  c,
	}
}

// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F
type payload struct {
	Query                    string   `json:"query"`                      // required
	SearchDepth              string   `json:"search_depth"`               // advanced | basic | fast | ultra-fast, default is basic
	ChunksPerSource          int      `json:"chunks_per_source,omitzero"` // 1<=x<=3 default 3
	MaxResults               int      `json:"max_results"`                // 0<=x<=20 default 10
	Topic                    string   `json:"topic"`                      // general | news | finance, default is general
	TimeRange                string   `json:"time_range,omitempty"`       // day | week | month | year | d | w | m | y
	StartDate                string   `json:"start_date,omitempty"`       // Example: 2025-02-09
	EndDate                  string   `json:"end_date,omitempty"`         // Example: 2025-12-29
	IncludePublishedDate     bool     `json:"include_published_date"`
	FilterByPublishedDate    bool     `json:"filter_by_published_date"`
	MaxAgeHours              *int     `json:"max_age_hours,omitempty"` // unset |  1 to 720 | 0 | -1
	IncludeAnswer            bool     `json:"include_answer"`
	IncludeRawContent        bool     `json:"include_raw_content"`
	IncludeImages            bool     `json:"include_images"`
	IncludeImageDescriptions bool     `json:"include_image_descriptions"`
	IncludeFavicon           bool     `json:"include_favicon"`
	IncludeDomains           []string `json:"include_domains,omitempty"`
	ExcludeDomains           []string `json:"exclude_domains,omitempty"`
	IncludeDomainsMode       string   `json:"include_domains_mode,omitempty"` // restrict | prefer
	// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F#body-country
	Country string `json:"country,omitempty"`
	// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F#body-language
	// ISO 639-1 code
	Language         string `json:"language,omitempty"`
	FilterByLanguage bool   `json:"filter_by_language,omitempty"`
	AutoParameters   bool   `json:"auto_parameters,omitempty"`
	ExactMatch       bool   `json:"exact_match,omitempty"`
	IncludeUsage     bool   `json:"include_usage,omitempty"`
	SafeSearch       bool   `json:"safe_search,omitempty"`
}

// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F
type response struct {
	Query          string         `json:"query"`
	Answer         string         `json:"answer,omitempty"`
	Images         []image        `json:"images"`
	Results        []result       `json:"results"`
	AutoParameters map[string]any `json:"auto_parameters,omitempty"`
	ResponseTime   float64        `json:"response_time"`
	Usage          *usage         `json:"usage,omitempty"`
	RequestId      string         `json:"request_id"`
}

type image struct {
	Url         string `json:"url"`
	Description string `json:"description,omitempty"`
}

type result struct {
	Title         string  `json:"title"`
	Url           string  `json:"url"`
	Content       string  `json:"content"`
	Score         float64 `json:"score"`
	RawContent    *string `json:"raw_content,omitempty"`
	PublishedDate *string `json:"published_date,omitempty"`
	Favicon       string  `json:"favicon,omitempty"`
	Images        []image `json:"images,omitempty"`
	Id            string  `json:"id"`
}

type usage struct {
	Credits int `json:"credits"`
}

// https://docs.tavily.com/documentation/api-reference/endpoint/search?landing=docs.tavily.com%2F
type errorResponse struct {
	Detail errorDetail `json:"detail"`
}

type errorDetail struct {
	Error string `json:"error"`
}

// validationErrorResponse 对应 422 响应：detail 是字段级校验错误列表
type validationErrorResponse struct {
	Detail []validationError `json:"detail"`
}

type validationError struct {
	Loc   []any          `json:"loc"`
	Msg   string         `json:"msg"`
	Type  string         `json:"type"`
	Input any            `json:"input,omitempty"`
	Ctx   map[string]any `json:"ctx,omitempty"`
}

func (m *impl) FastSearch(ctx context.Context, q *port.WebSearchQuery) (*port.WebSearchResult, error) {
	if q == nil || strings.TrimSpace(q.Query) == "" {
		return nil, errors.ErrParams.Msg("tavily: search query is required")
	}
	if m.c.APIKey == "" {
		return nil, errors.New("tavily: api key is required")
	}

	if q.Count <= 0 {
		q.Count = 10
	}

	p := &payload{
		Query:       q.Query,
		SearchDepth: "fast",
		MaxResults:  q.Count,
		Topic:       "general",
	}
	body, err := json.Marshal(p)
	if err != nil {
		return nil, errors.Wrap(err, "marshal tavily search request failed")
	}

	url := strings.TrimRight(m.c.Host, "/") + "/search"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, errors.Wrap(err, "build tavily search request failed")
	}
	req.Header.Set("Authorization", "Bearer "+m.c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := m.hc.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "call tavily search failed")
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "read tavily search response failed")
	}
	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return nil, errors.Errorf("tavily search failed: status=%d, error=%s",
			httpResp.StatusCode, tavilyErrorMessage(respBody))
	}

	var resp response
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, errors.Wrap(err, "decode tavily search response failed")
	}

	items := make([]*port.WebSearchResultItem, 0, len(resp.Results))
	for _, r := range resp.Results {
		items = append(items, &port.WebSearchResultItem{
			Url:     r.Url,
			Title:   r.Title,
			Content: r.Content,
		})
	}

	return &port.WebSearchResult{Items: items}, nil
}

func tavilyErrorMessage(body []byte) string {
	var validation validationErrorResponse
	if err := json.Unmarshal(body, &validation); err == nil && len(validation.Detail) > 0 {
		msgs := make([]string, 0, len(validation.Detail))
		for _, d := range validation.Detail {
			msgs = append(msgs, fmt.Sprintf("%s: %s", d.Loc, d.Msg))
		}
		return strings.Join(msgs, "; ")
	}

	var apiErr errorResponse
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Detail.Error != "" {
		return apiErr.Detail.Error
	}

	return strings.TrimSpace(string(body))
}
