package media

import (
	json "encoding/json/v2"
	"fmt"
	"net/url"
	"strconv"
)

// SpecStream's search API is a GET that reads q, num and speed from the query
// string (api.specstream.ai/v1/web-search), so the gateway's /v1/search JSON
// body is rebuilt into query parameters here, the same way braveSearchParams
// does for Brave. The response is passed through unchanged: results sit under
// data.sources, and failures carry {"error":{"code","message"}} with 401 for a
// bad key, 402 for no credit and 429 with Retry-After when busy.

// specstreamSearchParams maps the gateway's /v1/search JSON body onto
// SpecStream's GET query parameters. num defaults to 10 and is capped at 20.
// speed=fast is always sent: it is the cheaper tier and returns the same
// sources shape as the default tier.
func specstreamSearchParams(targetURL string, body []byte) (string, error) {
	var req struct {
		Query      string `json:"query"`
		Prompt     string `json:"prompt"`
		MaxResults int    `json:"max_results"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", fmt.Errorf("invalid search request: %w", err)
	}
	q := sanitizeSearchQuery(req.Query)
	if q == "" {
		q = sanitizeSearchQuery(req.Prompt)
	}
	if q == "" {
		return "", fmt.Errorf("missing query in search request")
	}
	num := req.MaxResults
	if num <= 0 {
		num = 10
	}
	if num > 20 {
		num = 20
	}
	u, err := url.Parse(targetURL)
	if err != nil {
		return "", fmt.Errorf("invalid search URL: %w", err)
	}
	params := u.Query()
	params.Set("q", q)
	params.Set("num", strconv.Itoa(num))
	params.Set("speed", "fast")
	u.RawQuery = params.Encode()
	return u.String(), nil
}
