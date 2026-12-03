### specstream provider: web search

Register the specstream provider (`specstream`) with `SearchURL` (`GET https://api.specstream.ai/v1/web-search`), bearer API key auth, and registry metadata (API key category, `webSearch` service kind). Opt-in only: no default or existing provider changes.

- `/v1/search` lane rebuilds the JSON body into query parameters (`specstreamSearchParams` in `internal/handlers/media/specstream_search.go`), on both the single-connection and combo paths, the same way the Brave lane does: `q` from `query` (or `prompt`), `num` from `max_results` (default 10, capped at 20), and `speed=fast`. No request body is sent.
- The response is passed through unchanged; results are under `data.sources`. Errors keep SpecStream's status (401 bad key, 402 out of credit, 429 busy) and its `error.message`.
