package blocks

import (
	"github.com/OffchainLabs/prysm/v7/beacon-chain/core/signing"
	field_params "github.com/OffchainLabs/prysm/v7/config/fieldparams"
	consensus_types "github.com/OffchainLabs/prysm/v7/consensus-types"
	"github.com/OffchainLabs/prysm/v7/consensus-types/interfaces"
	"github.com/OffchainLabs/prysm/v7/consensus-types/primitives"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/runtime/version"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
)

// The embedded Gloas wrappers serve every field but the requests.
type executionPayloadEnvelopeHeze struct {
	executionPayloadEnvelope
	r *enginev1.ExecutionRequestsHeze
}

type blindedExecutionPayloadEnvelopeHeze struct {
	blindedExecutionPayloadEnvelope
	r *enginev1.ExecutionRequestsHeze
}

type signedExecutionPayloadEnvelopeHeze struct {
	s *ethpb.SignedExecutionPayloadEnvelopeHeze
}

type signedBlindedExecutionPayloadEnvelope struct {
	s *ethpb.SignedBlindedExecutionPayloadEnvelope
}

type signedBlindedExecutionPayloadEnvelopeHeze struct {
	s *ethpb.SignedBlindedExecutionPayloadEnvelopeHeze
}

func WrappedROExecutionPayloadEnvelopeHeze(p *ethpb.ExecutionPayloadEnvelopeHeze) (interfaces.ROExecutionPayloadEnvelope, error) {
	if p == nil {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	w := &executionPayloadEnvelopeHeze{
		executionPayloadEnvelope: executionPayloadEnvelope{p: &ethpb.ExecutionPayloadEnvelope{
			Payload:               p.Payload,
			ExecutionRequests:     p.ExecutionRequests.Gloas(),
			BuilderIndex:          p.BuilderIndex,
			BeaconBlockRoot:       p.BeaconBlockRoot,
			ParentBeaconBlockRoot: p.ParentBeaconBlockRoot,
		}},
		r: p.ExecutionRequests,
	}
	if w.IsNil() {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	return w, nil
}

func (p *executionPayloadEnvelopeHeze) ExecutionRequestsHeze() *enginev1.ExecutionRequestsHeze {
	return ethpb.CopyExecutionRequestsHeze(p.r)
}

func (p *executionPayloadEnvelopeHeze) ExecutionRequestsRoot() ([32]byte, error) {
	return p.r.HashTreeRoot()
}

func (p *executionPayloadEnvelopeHeze) ExecutionRequester() enginev1.ExecutionRequester {
	return p.r
}

func (p *executionPayloadEnvelopeHeze) Version() int {
	return version.Heze
}

func WrappedROBlindedExecutionPayloadEnvelopeHeze(p *ethpb.BlindedExecutionPayloadEnvelopeHeze) (interfaces.ROBlindedExecutionPayloadEnvelope, error) {
	if p == nil {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	w := &blindedExecutionPayloadEnvelopeHeze{
		blindedExecutionPayloadEnvelope: blindedExecutionPayloadEnvelope{p: &ethpb.BlindedExecutionPayloadEnvelope{
			BlockHash:             p.BlockHash,
			ExecutionRequests:     p.ExecutionRequests.Gloas(),
			BuilderIndex:          p.BuilderIndex,
			BeaconBlockRoot:       p.BeaconBlockRoot,
			Slot:                  p.Slot,
			ParentBlockHash:       p.ParentBlockHash,
			ParentBeaconBlockRoot: p.ParentBeaconBlockRoot,
		}},
		r: p.ExecutionRequests,
	}
	if w.IsNil() {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	return w, nil
}

func (p *blindedExecutionPayloadEnvelopeHeze) ExecutionRequestsHeze() *enginev1.ExecutionRequestsHeze {
	return ethpb.CopyExecutionRequestsHeze(p.r)
}

func (p *blindedExecutionPayloadEnvelopeHeze) ExecutionRequestsRoot() ([32]byte, error) {
	return p.r.HashTreeRoot()
}

func (p *blindedExecutionPayloadEnvelopeHeze) ExecutionRequester() enginev1.ExecutionRequester {
	return p.r
}

func (p *blindedExecutionPayloadEnvelopeHeze) Version() int {
	return version.Heze
}

func WrappedROSignedExecutionPayloadEnvelopeHeze(s *ethpb.SignedExecutionPayloadEnvelopeHeze) (interfaces.ROSignedExecutionPayloadEnvelope, error) {
	w := signedExecutionPayloadEnvelopeHeze{s: s}
	if w.IsNil() {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	return w, nil
}

func (s signedExecutionPayloadEnvelopeHeze) Envelope() (interfaces.ROExecutionPayloadEnvelope, error) {
	return WrappedROExecutionPayloadEnvelopeHeze(s.s.Message)
}

func (s signedExecutionPayloadEnvelopeHeze) Signature() [field_params.BLSSignatureLength]byte {
	return [field_params.BLSSignatureLength]byte(s.s.Signature)
}

func (s signedExecutionPayloadEnvelopeHeze) IsNil() bool {
	if s.s == nil || len(s.s.Signature) != field_params.BLSSignatureLength || s.s.Message == nil {
		return true
	}
	m := s.s.Message
	return m.Payload == nil || m.ExecutionRequests == nil || len(m.BeaconBlockRoot) != field_params.RootLength || len(m.ParentBeaconBlockRoot) != field_params.RootLength
}

func (s signedExecutionPayloadEnvelopeHeze) SigningRoot(domain []byte) ([32]byte, error) {
	return signing.ComputeSigningRoot(s.s.Message, domain)
}

func (s signedExecutionPayloadEnvelopeHeze) Proto() proto.Message {
	return s.s
}

func WrappedROSignedBlindedExecutionPayloadEnvelope(s *ethpb.SignedBlindedExecutionPayloadEnvelope) (interfaces.ROSignedBlindedExecutionPayloadEnvelope, error) {
	w := signedBlindedExecutionPayloadEnvelope{s: s}
	if w.IsNil() {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	return w, nil
}

func (s signedBlindedExecutionPayloadEnvelope) Envelope() (interfaces.ROBlindedExecutionPayloadEnvelope, error) {
	return WrappedROBlindedExecutionPayloadEnvelope(s.s.Message)
}

func (s signedBlindedExecutionPayloadEnvelope) Signature() [field_params.BLSSignatureLength]byte {
	return [field_params.BLSSignatureLength]byte(s.s.Signature)
}

func (s signedBlindedExecutionPayloadEnvelope) IsNil() bool {
	return s.s == nil || s.s.Message == nil || len(s.s.Signature) != field_params.BLSSignatureLength
}

func (s signedBlindedExecutionPayloadEnvelope) Proto() proto.Message {
	return s.s
}

func WrappedROSignedBlindedExecutionPayloadEnvelopeHeze(s *ethpb.SignedBlindedExecutionPayloadEnvelopeHeze) (interfaces.ROSignedBlindedExecutionPayloadEnvelope, error) {
	w := signedBlindedExecutionPayloadEnvelopeHeze{s: s}
	if w.IsNil() {
		return nil, consensus_types.ErrNilObjectWrapped
	}
	return w, nil
}

func (s signedBlindedExecutionPayloadEnvelopeHeze) Envelope() (interfaces.ROBlindedExecutionPayloadEnvelope, error) {
	return WrappedROBlindedExecutionPayloadEnvelopeHeze(s.s.Message)
}

func (s signedBlindedExecutionPayloadEnvelopeHeze) Signature() [field_params.BLSSignatureLength]byte {
	return [field_params.BLSSignatureLength]byte(s.s.Signature)
}

func (s signedBlindedExecutionPayloadEnvelopeHeze) IsNil() bool {
	return s.s == nil || s.s.Message == nil || len(s.s.Signature) != field_params.BLSSignatureLength
}

func (s signedBlindedExecutionPayloadEnvelopeHeze) Proto() proto.Message {
	return s.s
}

// WrappedSignedExecutionPayloadEnvelope wraps either fork's signed envelope proto.
func WrappedSignedExecutionPayloadEnvelope(m proto.Message) (interfaces.ROSignedExecutionPayloadEnvelope, error) {
	switch e := m.(type) {
	case *ethpb.SignedExecutionPayloadEnvelope:
		return WrappedROSignedExecutionPayloadEnvelope(e)
	case *ethpb.SignedExecutionPayloadEnvelopeHeze:
		return WrappedROSignedExecutionPayloadEnvelopeHeze(e)
	default:
		return nil, errors.Errorf("unsupported signed execution payload envelope type %T", m)
	}
}

func BlindEnvelope(env interfaces.ROSignedExecutionPayloadEnvelope) (interfaces.ROSignedBlindedExecutionPayloadEnvelope, error) {
	switch e := env.Proto().(type) {
	case *ethpb.SignedExecutionPayloadEnvelope:
		return WrappedROSignedBlindedExecutionPayloadEnvelope(&ethpb.SignedBlindedExecutionPayloadEnvelope{
			Message: &ethpb.BlindedExecutionPayloadEnvelope{
				BlockHash:             e.Message.Payload.BlockHash,
				ExecutionRequests:     e.Message.ExecutionRequests,
				BuilderIndex:          e.Message.BuilderIndex,
				BeaconBlockRoot:       e.Message.BeaconBlockRoot,
				Slot:                  primitives.Slot(e.Message.Payload.SlotNumber),
				ParentBlockHash:       e.Message.Payload.ParentHash,
				ParentBeaconBlockRoot: e.Message.ParentBeaconBlockRoot,
			},
			Signature: e.Signature,
		})
	case *ethpb.SignedExecutionPayloadEnvelopeHeze:
		return WrappedROSignedBlindedExecutionPayloadEnvelopeHeze(&ethpb.SignedBlindedExecutionPayloadEnvelopeHeze{
			Message: &ethpb.BlindedExecutionPayloadEnvelopeHeze{
				BlockHash:             e.Message.Payload.BlockHash,
				ExecutionRequests:     e.Message.ExecutionRequests,
				BuilderIndex:          e.Message.BuilderIndex,
				BeaconBlockRoot:       e.Message.BeaconBlockRoot,
				Slot:                  primitives.Slot(e.Message.Payload.SlotNumber),
				ParentBlockHash:       e.Message.Payload.ParentHash,
				ParentBeaconBlockRoot: e.Message.ParentBeaconBlockRoot,
			},
			Signature: e.Signature,
		})
	default:
		return nil, errors.Errorf("unsupported signed execution payload envelope type %T", e)
	}
}

func UnblindEnvelope(env interfaces.ROSignedBlindedExecutionPayloadEnvelope, payload *enginev1.ExecutionPayloadGloas) (interfaces.ROSignedExecutionPayloadEnvelope, error) {
	switch e := env.Proto().(type) {
	case *ethpb.SignedBlindedExecutionPayloadEnvelope:
		return WrappedROSignedExecutionPayloadEnvelope(&ethpb.SignedExecutionPayloadEnvelope{
			Message: &ethpb.ExecutionPayloadEnvelope{
				Payload:               payload,
				ExecutionRequests:     e.Message.ExecutionRequests,
				BuilderIndex:          e.Message.BuilderIndex,
				BeaconBlockRoot:       e.Message.BeaconBlockRoot,
				ParentBeaconBlockRoot: e.Message.ParentBeaconBlockRoot,
			},
			Signature: e.Signature,
		})
	case *ethpb.SignedBlindedExecutionPayloadEnvelopeHeze:
		return WrappedROSignedExecutionPayloadEnvelopeHeze(&ethpb.SignedExecutionPayloadEnvelopeHeze{
			Message: &ethpb.ExecutionPayloadEnvelopeHeze{
				Payload:               payload,
				ExecutionRequests:     e.Message.ExecutionRequests,
				BuilderIndex:          e.Message.BuilderIndex,
				BeaconBlockRoot:       e.Message.BeaconBlockRoot,
				ParentBeaconBlockRoot: e.Message.ParentBeaconBlockRoot,
			},
			Signature: e.Signature,
		})
	default:
		return nil, errors.Errorf("unsupported signed blinded execution payload envelope type %T", e)
	}
}
