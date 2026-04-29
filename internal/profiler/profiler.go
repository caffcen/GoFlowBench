package profiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// ObjectMeta describes a data artifact flowing between services.
type ObjectMeta struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Bytes int    `json:"bytes"`
}

// SideEffects indicates what kind of I/O occurred.
type SideEffects struct {
	ExternalRead bool `json:"external_read"`
	FileWrite    bool `json:"file_write"`
	NetworkCall  bool `json:"network_call"`
}

// ExecOPRecord is a JSONL profiling record for one tool invocation.
type ExecOPRecord struct {
	Kind            string                 `json:"kind"`
	TraceID         string                 `json:"trace_id"`
	NodeID          string                 `json:"node_id"`
	Op              string                 `json:"op"`
	TStartMs        int64                  `json:"t_start_ms"`
	TEndMs          int64                  `json:"t_end_ms"`
	LatencyMs       int64                  `json:"latency_ms"`
	PayloadInBytes  int                    `json:"payload_in_bytes"`
	PayloadOutBytes int                    `json:"payload_out_bytes"`
	InputsMeta      map[string]ObjectMeta  `json:"inputs_meta"`
	OutputsMeta     map[string]ObjectMeta  `json:"outputs_meta"`
	Error           *string                `json:"error"`
	SideEffects     SideEffects            `json:"side_effects"`
	Extra           map[string]interface{} `json:"extra,omitempty"`
}

// Recorder writes EXEC_OP records to a JSONL file.
type Recorder struct {
	mu   sync.Mutex
	file *os.File
	enc  *json.Encoder
}

// NewRecorder creates a new Recorder writing to the given path.
func NewRecorder(logPath string) (*Recorder, error) {
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open profiler log: %w", err)
	}
	return &Recorder{
		file: f,
		enc:  json.NewEncoder(f),
	}, nil
}

// Record appends one EXEC_OP record as a JSON line.
func (r *Recorder) Record(rec ExecOPRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.enc.Encode(rec)
}

// Close closes the underlying file.
func (r *Recorder) Close() error {
	return r.file.Close()
}

// ObjectID computes a content-addressable ID from raw bytes.
// Format: "obj:<contentType>:<first 16 hex chars of SHA-256>"
func ObjectID(data []byte, contentType string) string {
	h := sha256.Sum256(data)
	return fmt.Sprintf("obj:%s:%x", contentType, h[:8])
}
