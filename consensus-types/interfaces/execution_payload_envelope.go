package interfaces

import (
	field_params "github.com/OffchainLabs/prysm/v7/config/fieldparams"
	"github.com/OffchainLabs/prysm/v7/consensus-types/primitives"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	"google.golang.org/protobuf/proto"
)

type ROSignedExecutionPayloadEnvelope interface {
	Envelope() (ROExecutionPayloadEnvelope, error)
	Signature() [field_params.BLSSignatureLength]byte
	SigningRoot([]byte) ([32]byte, error)
	IsNil() bool
	Proto() proto.Message
}

type ROSignedBlindedExecutionPayloadEnvelope interface {
	Envelope() (ROBlindedExecutionPayloadEnvelope, error)
	Signature() [field_params.BLSSignatureLength]byte
	IsNil() bool
	Proto() proto.Message
}

// ROBlindedExecutionPayloadEnvelope contains the fields common to both
// full and blinded execution payload envelopes.
type ROBlindedExecutionPayloadEnvelope interface {
	// A Heze envelope returns its five Gloas lists here, the PQ lists are dropped.
	ExecutionRequests() *enginev1.ExecutionRequestsGloas
	// A Gloas envelope returns its five lists with empty PQ lists.
	ExecutionRequestsHeze() *enginev1.ExecutionRequestsHeze
	// Root and requester are over the envelope's own fork type.
	ExecutionRequestsRoot() ([32]byte, error)
	ExecutionRequester() enginev1.ExecutionRequester
	Version() int
	ParentBlockHash() [field_params.RootLength]byte
	BuilderIndex() primitives.BuilderIndex
	BeaconBlockRoot() [field_params.RootLength]byte
	ParentBeaconBlockRoot() [field_params.RootLength]byte
	Slot() primitives.Slot
	BlockHash() [field_params.RootLength]byte
	IsBlinded() bool
	IsNil() bool
}

type ROExecutionPayloadEnvelope interface {
	ROBlindedExecutionPayloadEnvelope
	Execution() (ExecutionData, error)
}
