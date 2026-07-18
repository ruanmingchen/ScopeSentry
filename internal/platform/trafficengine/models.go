package trafficengine

// Result is the bounded response envelope returned by the traffic engine.
type Result struct {
	Code       int
	Message    string
	HTTPStatus int
}

// ProtocolSwitchRequest controls one protocol parser.
type ProtocolSwitchRequest struct {
	Key   string `json:"key"`
	Value int    `json:"value"`
}

// SnifferStatusRequest controls one engine module/service pair.
type SnifferStatusRequest struct {
	Module  int `json:"module"`
	Service int `json:"service"`
	Flag    int `json:"flag"`
}

// AccusedSwitchRequest controls the accused self-response engine.
type AccusedSwitchRequest struct {
	Enabled int `json:"is_accused_open"`
}
