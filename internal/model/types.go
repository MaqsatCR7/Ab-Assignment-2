package model

// KeyValue represents a single key-value pair for POST /data and GET /data/{key}.
type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ErrorResponse represents a standard JSON error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// StatsResponse represents the JSON body returned by GET /stats.
type StatsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}
