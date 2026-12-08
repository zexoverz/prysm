package beacon_api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/OffchainLabs/prysm/v7/api"
	"github.com/OffchainLabs/prysm/v7/api/server/structs"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/runtime/version"
	"github.com/golang/protobuf/ptypes/empty"
	"github.com/pkg/errors"
)

func decodeExecutionPayloadEnvelopeHeze(body []byte, header http.Header) (*ethpb.ExecutionPayloadEnvelopeHeze, error) {
	if strings.Contains(header.Get("Content-Type"), api.OctetStreamMediaType) {
		envelope := &ethpb.ExecutionPayloadEnvelopeHeze{}
		if err := envelope.UnmarshalSSZ(body); err != nil {
			return nil, errors.Wrap(err, "could not unmarshal envelope SSZ")
		}
		return envelope, nil
	}
	var resp structs.GetValidatorExecutionPayloadEnvelopeHezeResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, errors.Wrap(err, "could not decode envelope JSON")
	}
	if resp.Data == nil {
		return nil, errors.New("execution payload envelope data is nil")
	}
	envelope, err := resp.Data.ToConsensus()
	if err != nil {
		return nil, errors.Wrap(err, "could not convert envelope")
	}
	return envelope, nil
}

func (c *beaconApiValidatorClient) publishExecutionPayloadEnvelopeHeze(ctx context.Context, envelope *ethpb.SignedExecutionPayloadEnvelopeHeze) (*empty.Empty, error) {
	if envelope == nil || envelope.Message == nil || envelope.Message.Payload == nil {
		return nil, errors.New("nil signed envelope or payload")
	}
	cachedEnv, blobs, kzgProofs := c.envelopeCache.Take(envelope.Message.Payload.SlotNumber)
	headers := map[string]string{
		api.VersionHeader:          version.String(version.Heze),
		api.BlobDataIncludedHeader: strconv.FormatBool(cachedEnv != nil),
	}
	if cachedEnv == nil {
		jsonFn := func() ([]byte, error) {
			j, err := structs.SignedExecutionPayloadEnvelopeHezeFromConsensus(envelope)
			if err != nil {
				return nil, err
			}
			return json.Marshal(j)
		}
		if err := c.handler.PostSSZWithFallback(ctx, envelopesEndpoint, headers, envelope.MarshalSSZ, jsonFn); err != nil {
			return nil, errors.Wrap(err, "could not publish execution payload envelope")
		}
		return &empty.Empty{}, nil
	}
	contents := &ethpb.SignedExecutionPayloadEnvelopeContentsHeze{
		SignedExecutionPayloadEnvelope: envelope,
		KzgProofs:                      kzgProofs,
		Blobs:                          blobs,
	}
	jsonFn := func() ([]byte, error) {
		j, err := structs.SignedExecutionPayloadEnvelopeContentsHezeFromConsensus(envelope, kzgProofs, blobs)
		if err != nil {
			return nil, err
		}
		return json.Marshal(j)
	}
	if err := c.handler.PostSSZWithFallback(ctx, envelopesEndpoint, headers, contents.MarshalSSZ, jsonFn); err != nil {
		return nil, errors.Wrap(err, "could not publish execution payload envelope contents")
	}
	return &empty.Empty{}, nil
}
