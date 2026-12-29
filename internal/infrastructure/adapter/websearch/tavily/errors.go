package tavily

import (
	"encoding/json"
	"fmt"
	"strings"
)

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
