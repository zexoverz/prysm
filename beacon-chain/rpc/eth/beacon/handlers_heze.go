package beacon

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/OffchainLabs/prysm/v7/api/server/structs"
	consensusblocks "github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	"github.com/OffchainLabs/prysm/v7/network/httputil"
	eth "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
)

func (s *Server) publishEnvelopeHeze(ctx context.Context, w http.ResponseWriter, r *http.Request, body []byte, blobDataIncluded bool) {
	signed, kzgProofs, blobs, err := decodeEnvelopeHeze(r, body, blobDataIncluded)
	if err != nil {
		httputil.HandleError(w, "could not decode envelope: "+err.Error(), http.StatusBadRequest)
		return
	}
	roSigned, err := consensusblocks.WrappedROSignedExecutionPayloadEnvelopeHeze(signed)
	if err != nil {
		httputil.HandleError(w, "invalid signed envelope: "+err.Error(), http.StatusBadRequest)
		return
	}
	if !s.validateEnvelopeBroadcast(ctx, w, r, roSigned) {
		return
	}
	generic := &eth.GenericSignedExecutionPayloadEnvelope{
		Envelope: &eth.GenericSignedExecutionPayloadEnvelope_SignedEnvelopeHeze{SignedEnvelopeHeze: signed},
	}
	if blobDataIncluded {
		generic.Envelope = &eth.GenericSignedExecutionPayloadEnvelope_ContentsHeze{
			ContentsHeze: &eth.SignedExecutionPayloadEnvelopeContentsHeze{
				SignedExecutionPayloadEnvelope: signed,
				KzgProofs:                      kzgProofs,
				Blobs:                          blobs,
			},
		}
	}
	if _, err := s.V1Alpha1ValidatorServer.PublishExecutionPayloadEnvelopeV2(ctx, generic); err != nil {
		writeEnvelopePublishError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func decodeEnvelopeHeze(r *http.Request, body []byte, blobDataIncluded bool) (*eth.SignedExecutionPayloadEnvelopeHeze, [][]byte, [][]byte, error) {
	isSSZ := httputil.IsRequestSsz(r)
	switch {
	case blobDataIncluded && isSSZ:
		contents := &eth.SignedExecutionPayloadEnvelopeContentsHeze{}
		if err := contents.UnmarshalSSZ(body); err != nil {
			return nil, nil, nil, err
		}
		return contents.SignedExecutionPayloadEnvelope, contents.KzgProofs, contents.Blobs, nil
	case blobDataIncluded:
		var contents structs.SignedExecutionPayloadEnvelopeContentsHeze
		if err := json.Unmarshal(body, &contents); err != nil {
			return nil, nil, nil, err
		}
		return contents.ToConsensus()
	case isSSZ:
		signed := &eth.SignedExecutionPayloadEnvelopeHeze{}
		if err := signed.UnmarshalSSZ(body); err != nil {
			return nil, nil, nil, err
		}
		return signed, nil, nil, nil
	default:
		var jsonEnvelope structs.SignedExecutionPayloadEnvelopeHeze
		if err := json.Unmarshal(body, &jsonEnvelope); err != nil {
			return nil, nil, nil, err
		}
		signed, err := jsonEnvelope.ToConsensus()
		return signed, nil, nil, err
	}
}
