package grpc_api

import (
	"context"

	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/golang/protobuf/ptypes/empty"
)

func (c *grpcValidatorClient) publishExecutionPayloadEnvelopeHeze(ctx context.Context, in *ethpb.SignedExecutionPayloadEnvelopeHeze) (*empty.Empty, error) {
	var blobs, kzgProofs [][]byte
	cached := false
	if in.GetMessage().GetPayload() != nil {
		var cachedEnv any
		cachedEnv, blobs, kzgProofs = c.envelopeCache.Take(in.Message.Payload.SlotNumber)
		cached = cachedEnv != nil
	}
	generic := &ethpb.GenericSignedExecutionPayloadEnvelope{
		Envelope: &ethpb.GenericSignedExecutionPayloadEnvelope_SignedEnvelopeHeze{SignedEnvelopeHeze: in},
	}
	if cached {
		generic.Envelope = &ethpb.GenericSignedExecutionPayloadEnvelope_ContentsHeze{
			ContentsHeze: &ethpb.SignedExecutionPayloadEnvelopeContentsHeze{
				SignedExecutionPayloadEnvelope: in,
				KzgProofs:                      kzgProofs,
				Blobs:                          blobs,
			},
		}
	}
	return c.getClient().PublishExecutionPayloadEnvelopeV2(ctx, generic)
}
