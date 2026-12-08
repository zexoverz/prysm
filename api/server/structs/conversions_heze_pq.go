package structs

import (
	"fmt"

	"github.com/OffchainLabs/prysm/v7/api/server"
	fieldparams "github.com/OffchainLabs/prysm/v7/config/fieldparams"
	"github.com/OffchainLabs/prysm/v7/config/params"
	"github.com/OffchainLabs/prysm/v7/container/slice"
	"github.com/OffchainLabs/prysm/v7/encoding/bytesutil"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	eth "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type ValidatorPQRegistrationRequest struct {
	SourceAddress   string `json:"source_address"`
	ValidatorPubkey string `json:"validator_pubkey"`
	PQData          string `json:"pq_data"`
}

type BuilderPQRegistrationRequest struct {
	SourceAddress string `json:"source_address"`
	BuilderPubkey string `json:"builder_pubkey"`
	PQData        string `json:"pq_data"`
}

type ExecutionRequestsHeze struct {
	ExecutionRequestsGloas
	ValidatorPQRegistrations []*ValidatorPQRegistrationRequest `json:"validator_pq_registrations"`
	BuilderPQRegistrations   []*BuilderPQRegistrationRequest   `json:"builder_pq_registrations"`
}

type ValidatorPQRegistration struct {
	ValidatorIndex string `json:"validator_index"`
	PQData         string `json:"pq_data"`
}

type BuilderPQRegistration struct {
	BuilderPubkey string `json:"builder_pubkey"`
	PQData        string `json:"pq_data"`
}

type ExecutionPayloadEnvelopeHeze struct {
	Payload               *ExecutionPayloadGloas `json:"payload"`
	ExecutionRequests     *ExecutionRequestsHeze `json:"execution_requests"`
	BuilderIndex          string                 `json:"builder_index"`
	BeaconBlockRoot       string                 `json:"beacon_block_root"`
	ParentBeaconBlockRoot string                 `json:"parent_beacon_block_root"`
}

type SignedExecutionPayloadEnvelopeHeze struct {
	Message   *ExecutionPayloadEnvelopeHeze `json:"message"`
	Signature string                        `json:"signature"`
}

type GetExecutionPayloadEnvelopeHezeResponse struct {
	Version             string                              `json:"version"`
	ExecutionOptimistic bool                                `json:"execution_optimistic"`
	Finalized           bool                                `json:"finalized"`
	Data                *SignedExecutionPayloadEnvelopeHeze `json:"data"`
}

type GetValidatorExecutionPayloadEnvelopeHezeResponse struct {
	Version string                        `json:"version"`
	Data    *ExecutionPayloadEnvelopeHeze `json:"data"`
}

type SignedExecutionPayloadEnvelopeContentsHeze struct {
	SignedExecutionPayloadEnvelope *SignedExecutionPayloadEnvelopeHeze `json:"signed_execution_payload_envelope"`
	KzgProofs                      []string                            `json:"kzg_proofs"`
	Blobs                          []string                            `json:"blobs"`
}

func ExecutionRequestsHezeFromConsensus(er *enginev1.ExecutionRequestsHeze) *ExecutionRequestsHeze {
	vr := make([]*ValidatorPQRegistrationRequest, len(er.ValidatorPqRegistrations))
	for i, r := range er.ValidatorPqRegistrations {
		vr[i] = &ValidatorPQRegistrationRequest{
			SourceAddress:   hexutil.Encode(r.SourceAddress),
			ValidatorPubkey: hexutil.Encode(r.ValidatorPubkey),
			PQData:          hexutil.Encode(r.PqData),
		}
	}
	br := make([]*BuilderPQRegistrationRequest, len(er.BuilderPqRegistrations))
	for i, r := range er.BuilderPqRegistrations {
		br[i] = &BuilderPQRegistrationRequest{
			SourceAddress: hexutil.Encode(r.SourceAddress),
			BuilderPubkey: hexutil.Encode(r.BuilderPubkey),
			PQData:        hexutil.Encode(r.PqData),
		}
	}
	return &ExecutionRequestsHeze{
		ExecutionRequestsGloas:   *ExecutionRequestsGloasFromConsensus(er.Gloas()),
		ValidatorPQRegistrations: vr,
		BuilderPQRegistrations:   br,
	}
}

func (e *ExecutionRequestsHeze) ToConsensus() (*enginev1.ExecutionRequestsHeze, error) {
	if e == nil {
		return nil, server.NewDecodeError(errNilValue, "ExecutionRequestsHeze")
	}
	g, err := e.ExecutionRequestsGloas.ToConsensus()
	if err != nil {
		return nil, err
	}
	if err = slice.VerifyMaxLength(e.ValidatorPQRegistrations, params.BeaconConfig().MaxValidatorPQRegistrationRequestsPerPayload); err != nil {
		return nil, err
	}
	if err = slice.VerifyMaxLength(e.BuilderPQRegistrations, params.BeaconConfig().MaxBuilderPQRegistrationRequestsPerPayload); err != nil {
		return nil, err
	}
	vr := make([]*enginev1.ValidatorPQRegistrationRequest, len(e.ValidatorPQRegistrations))
	for i, r := range e.ValidatorPQRegistrations {
		if r == nil {
			return nil, server.NewDecodeError(errNilValue, fmt.Sprintf("ExecutionRequests.ValidatorPQRegistrations[%d]", i))
		}
		vr[i] = &enginev1.ValidatorPQRegistrationRequest{}
		if vr[i].SourceAddress, err = bytesutil.DecodeHexWithLength(r.SourceAddress, common.AddressLength); err != nil {
			return nil, server.NewDecodeError(err, fmt.Sprintf("ExecutionRequests.ValidatorPQRegistrations[%d].SourceAddress", i))
		}
		if vr[i].ValidatorPubkey, err = bytesutil.DecodeHexWithLength(r.ValidatorPubkey, fieldparams.BLSPubkeyLength); err != nil {
			return nil, server.NewDecodeError(err, fmt.Sprintf("ExecutionRequests.ValidatorPQRegistrations[%d].ValidatorPubkey", i))
		}
		if vr[i].PqData, err = bytesutil.DecodeHexWithLength(r.PQData, 64); err != nil {
			return nil, server.NewDecodeError(err, fmt.Sprintf("ExecutionRequests.ValidatorPQRegistrations[%d].PQData", i))
		}
	}
	br := make([]*enginev1.BuilderPQRegistrationRequest, len(e.BuilderPQRegistrations))
	for i, r := range e.BuilderPQRegistrations {
		if r == nil {
			return nil, server.NewDecodeError(errNilValue, fmt.Sprintf("ExecutionRequests.BuilderPQRegistrations[%d]", i))
		}
		br[i] = &enginev1.BuilderPQRegistrationRequest{}
		if br[i].SourceAddress, err = bytesutil.DecodeHexWithLength(r.SourceAddress, common.AddressLength); err != nil {
			return nil, server.NewDecodeError(err, fmt.Sprintf("ExecutionRequests.BuilderPQRegistrations[%d].SourceAddress", i))
		}
		if br[i].BuilderPubkey, err = bytesutil.DecodeHexWithLength(r.BuilderPubkey, fieldparams.BLSPubkeyLength); err != nil {
			return nil, server.NewDecodeError(err, fmt.Sprintf("ExecutionRequests.BuilderPQRegistrations[%d].BuilderPubkey", i))
		}
		if br[i].PqData, err = bytesutil.DecodeHexWithLength(r.PQData, 32); err != nil {
			return nil, server.NewDecodeError(err, fmt.Sprintf("ExecutionRequests.BuilderPQRegistrations[%d].PQData", i))
		}
	}
	h := g.Heze()
	h.ValidatorPqRegistrations = vr
	h.BuilderPqRegistrations = br
	return h, nil
}

func ValidatorPQRegistrationsFromConsensus(regs []*eth.ValidatorPQRegistration) []*ValidatorPQRegistration {
	out := make([]*ValidatorPQRegistration, len(regs))
	for i, r := range regs {
		out[i] = &ValidatorPQRegistration{ValidatorIndex: fmt.Sprintf("%d", r.ValidatorIndex), PQData: hexutil.Encode(r.PqData)}
	}
	return out
}

func BuilderPQRegistrationsFromConsensus(regs []*eth.BuilderPQRegistration) []*BuilderPQRegistration {
	out := make([]*BuilderPQRegistration, len(regs))
	for i, r := range regs {
		out[i] = &BuilderPQRegistration{BuilderPubkey: hexutil.Encode(r.BuilderPubkey), PQData: hexutil.Encode(r.PqData)}
	}
	return out
}

func ExecutionPayloadEnvelopeHezeFromConsensus(e *eth.ExecutionPayloadEnvelopeHeze) (*ExecutionPayloadEnvelopeHeze, error) {
	payload, err := ExecutionPayloadGloasFromConsensus(e.Payload)
	if err != nil {
		return nil, err
	}
	var requests *ExecutionRequestsHeze
	if e.ExecutionRequests != nil {
		requests = ExecutionRequestsHezeFromConsensus(e.ExecutionRequests)
	}
	return &ExecutionPayloadEnvelopeHeze{
		Payload:               payload,
		ExecutionRequests:     requests,
		BuilderIndex:          fmt.Sprintf("%d", e.BuilderIndex),
		BeaconBlockRoot:       hexutil.Encode(e.BeaconBlockRoot),
		ParentBeaconBlockRoot: hexutil.Encode(e.ParentBeaconBlockRoot),
	}, nil
}

func SignedExecutionPayloadEnvelopeHezeFromConsensus(e *eth.SignedExecutionPayloadEnvelopeHeze) (*SignedExecutionPayloadEnvelopeHeze, error) {
	envelope, err := ExecutionPayloadEnvelopeHezeFromConsensus(e.Message)
	if err != nil {
		return nil, err
	}
	return &SignedExecutionPayloadEnvelopeHeze{Message: envelope, Signature: hexutil.Encode(e.Signature)}, nil
}

func (e *ExecutionPayloadEnvelopeHeze) ToConsensus() (*eth.ExecutionPayloadEnvelopeHeze, error) {
	if e == nil {
		return nil, server.NewDecodeError(errNilValue, "ExecutionPayloadEnvelope")
	}
	g, err := (&ExecutionPayloadEnvelope{
		Payload:               e.Payload,
		BuilderIndex:          e.BuilderIndex,
		BeaconBlockRoot:       e.BeaconBlockRoot,
		ParentBeaconBlockRoot: e.ParentBeaconBlockRoot,
	}).ToConsensus()
	if err != nil {
		return nil, err
	}
	var requests *enginev1.ExecutionRequestsHeze
	if e.ExecutionRequests != nil {
		requests, err = e.ExecutionRequests.ToConsensus()
		if err != nil {
			return nil, server.NewDecodeError(err, "ExecutionRequests")
		}
	}
	return &eth.ExecutionPayloadEnvelopeHeze{
		Payload:               g.Payload,
		ExecutionRequests:     requests,
		BuilderIndex:          g.BuilderIndex,
		BeaconBlockRoot:       g.BeaconBlockRoot,
		ParentBeaconBlockRoot: g.ParentBeaconBlockRoot,
	}, nil
}

func (e *SignedExecutionPayloadEnvelopeHeze) ToConsensus() (*eth.SignedExecutionPayloadEnvelopeHeze, error) {
	if e == nil {
		return nil, server.NewDecodeError(errNilValue, "SignedExecutionPayloadEnvelope")
	}
	msg, err := e.Message.ToConsensus()
	if err != nil {
		return nil, server.NewDecodeError(err, "Message")
	}
	sig, err := bytesutil.DecodeHexWithLength(e.Signature, fieldparams.BLSSignatureLength)
	if err != nil {
		return nil, server.NewDecodeError(err, "Signature")
	}
	return &eth.SignedExecutionPayloadEnvelopeHeze{Message: msg, Signature: sig}, nil
}

func SignedExecutionPayloadEnvelopeContentsHezeFromConsensus(signed *eth.SignedExecutionPayloadEnvelopeHeze, kzgProofs [][]byte, blobs [][]byte) (*SignedExecutionPayloadEnvelopeContentsHeze, error) {
	signedJSON, err := SignedExecutionPayloadEnvelopeHezeFromConsensus(signed)
	if err != nil {
		return nil, err
	}
	encodedProofs := make([]string, len(kzgProofs))
	for i, p := range kzgProofs {
		encodedProofs[i] = hexutil.Encode(p)
	}
	encodedBlobs := make([]string, len(blobs))
	for i, b := range blobs {
		encodedBlobs[i] = hexutil.Encode(b)
	}
	return &SignedExecutionPayloadEnvelopeContentsHeze{SignedExecutionPayloadEnvelope: signedJSON, KzgProofs: encodedProofs, Blobs: encodedBlobs}, nil
}

func (c *SignedExecutionPayloadEnvelopeContentsHeze) ToConsensus() (*eth.SignedExecutionPayloadEnvelopeHeze, [][]byte, [][]byte, error) {
	if c == nil {
		return nil, nil, nil, server.NewDecodeError(errNilValue, "SignedExecutionPayloadEnvelopeContents")
	}
	signed, err := c.SignedExecutionPayloadEnvelope.ToConsensus()
	if err != nil {
		return nil, nil, nil, server.NewDecodeError(err, "SignedExecutionPayloadEnvelope")
	}
	proofs := make([][]byte, len(c.KzgProofs))
	for i, p := range c.KzgProofs {
		if proofs[i], err = bytesutil.DecodeHexWithLength(p, 48); err != nil {
			return nil, nil, nil, server.NewDecodeError(err, fmt.Sprintf("KzgProofs[%d]", i))
		}
	}
	blobs := make([][]byte, len(c.Blobs))
	for i, b := range c.Blobs {
		if blobs[i], err = bytesutil.DecodeHexWithLength(b, fieldparams.BlobSize); err != nil {
			return nil, nil, nil, server.NewDecodeError(err, fmt.Sprintf("Blobs[%d]", i))
		}
	}
	return signed, proofs, blobs, nil
}
