package cache

import (
	"sync"

	consensusblocks "github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	"google.golang.org/protobuf/proto"
)

// ExecutionPayloadContents holds the producer's envelope with precomputed
// data column sidecars; raw blobs/proofs are derived from the columns at read
// time so the publish hot path skips the KZG cell extension.
type EnvelopeMessage interface {
	proto.Message
	HashTreeRoot() ([32]byte, error)
	GetPayload() *enginev1.ExecutionPayloadGloas
}

type ExecutionPayloadContents struct {
	Envelope       EnvelopeMessage
	DataColumns    []consensusblocks.RODataColumn
	PartialColumns []consensusblocks.PartialDataColumn
}

// ExecutionPayloadEnvelopeCache holds the most recent ExecutionPayloadContents
// produced by the proposer. Single-entry; Set replaces.
type ExecutionPayloadEnvelopeCache struct {
	mu       sync.RWMutex
	contents *ExecutionPayloadContents
}

func NewExecutionPayloadEnvelopeCache() *ExecutionPayloadEnvelopeCache {
	return &ExecutionPayloadEnvelopeCache{}
}

// Set replaces the cached contents. No-op on nil receiver/contents/envelope so
// readers can treat Envelope and Envelope.Payload as non-nil on a hit.
func (c *ExecutionPayloadEnvelopeCache) Set(contents *ExecutionPayloadContents) {
	if c == nil || contents == nil || contents.Envelope == nil || contents.Envelope.GetPayload() == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.contents = contents
}

// Contents returns a snapshot of the cached bundle. The struct is freshly
// allocated; inner slices alias the cache (safe — Set re-assigns whole).
func (c *ExecutionPayloadEnvelopeCache) Contents() (*ExecutionPayloadContents, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.contents == nil {
		return nil, false
	}
	snapshot := *c.contents
	return &snapshot, true
}
