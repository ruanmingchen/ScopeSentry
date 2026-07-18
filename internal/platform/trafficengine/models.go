package trafficengine

// Result is the bounded response envelope returned by the traffic engine.
type Result struct {
	Code       int
	Message    string
	HTTPStatus int
}

// ReceiptOutcome distinguishes confirmed application, explicit rejection, and
// an execution result that still requires reconciliation.
type ReceiptOutcome string

const (
	ReceiptApplied ReceiptOutcome = "APPLIED"
	ReceiptFailed  ReceiptOutcome = "FAILED"
	ReceiptUnknown ReceiptOutcome = "UNKNOWN"
)

// BlockReceipt is the bounded response returned by block/unblock RPCs.
type BlockReceipt struct {
	Outcome    ReceiptOutcome
	EngineCode int
	Message    string
	ReceiptID  string
	HTTPStatus int
}

// BlockHostCommand is one cplane-compatible single-IP block item.
type BlockHostCommand struct {
	SourceIP              uint64 `json:"src_ip"`
	SourcePort            uint16 `json:"src_port"`
	HostIPBlockType       string `json:"host_ip_block_type"`
	BlockDestinationRange string `json:"block_dst_range"`
	DestinationPort       string `json:"dst_port"`
	SID                   uint64 `json:"sid"`
	PolicyName            string `json:"policy_name"`
}

type BlockHostRequest struct {
	BlockType string             `json:"block_type"`
	Data      []BlockHostCommand `json:"data"`
}

type UnblockHostRequest struct {
	IDs []uint64 `json:"id_list"`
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
