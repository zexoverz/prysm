package blocks_test

import (
	"bytes"
	"testing"

	"github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/runtime/version"
	"github.com/OffchainLabs/prysm/v7/testing/require"
)

func signedEnvelopeHeze() *ethpb.SignedExecutionPayloadEnvelopeHeze {
	gloas := validExecutionPayloadEnvelope()
	return &ethpb.SignedExecutionPayloadEnvelopeHeze{
		Message: &ethpb.ExecutionPayloadEnvelopeHeze{
			Payload: gloas.Payload,
			ExecutionRequests: &enginev1.ExecutionRequestsHeze{
				Deposits: gloas.ExecutionRequests.Deposits,
				ValidatorPqRegistrations: []*enginev1.ValidatorPQRegistrationRequest{{
					SourceAddress:   bytes.Repeat([]byte{0x01}, 20),
					ValidatorPubkey: bytes.Repeat([]byte{0x02}, 48),
					PqData:          bytes.Repeat([]byte{0x03}, 64),
				}},
				BuilderPqRegistrations: []*enginev1.BuilderPQRegistrationRequest{{
					SourceAddress: bytes.Repeat([]byte{0x04}, 20),
					BuilderPubkey: bytes.Repeat([]byte{0x05}, 48),
					PqData:        bytes.Repeat([]byte{0x06}, 32),
				}},
			},
			BuilderIndex:          gloas.BuilderIndex,
			BeaconBlockRoot:       gloas.BeaconBlockRoot,
			ParentBeaconBlockRoot: gloas.ParentBeaconBlockRoot,
		},
		Signature: bytes.Repeat([]byte{0x07}, 96),
	}
}

func TestWrappedSignedExecutionPayloadEnvelope_Heze(t *testing.T) {
	pb := signedEnvelopeHeze()
	signed, err := blocks.WrappedSignedExecutionPayloadEnvelope(pb)
	require.NoError(t, err)
	env, err := signed.Envelope()
	require.NoError(t, err)
	require.Equal(t, version.Heze, env.Version())

	want, err := pb.Message.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)
	got, err := env.ExecutionRequestsRoot()
	require.NoError(t, err)
	require.Equal(t, want, got)

	gloasRoot, err := pb.Message.ExecutionRequests.Gloas().HashTreeRoot()
	require.NoError(t, err)
	require.NotEqual(t, gloasRoot, got)
	require.Equal(t, 1, len(env.ExecutionRequestsHeze().ValidatorPqRegistrations))

	_, err = blocks.WrappedSignedExecutionPayloadEnvelope(&ethpb.SignedBeaconBlockHeze{})
	require.ErrorContains(t, "unsupported signed execution payload envelope type", err)
}

func TestBlindUnblindEnvelope_Heze(t *testing.T) {
	pb := signedEnvelopeHeze()
	signed, err := blocks.WrappedSignedExecutionPayloadEnvelope(pb)
	require.NoError(t, err)

	blinded, err := blocks.BlindEnvelope(signed)
	require.NoError(t, err)
	_, ok := blinded.Proto().(*ethpb.SignedBlindedExecutionPayloadEnvelopeHeze)
	require.Equal(t, true, ok)
	benv, err := blinded.Envelope()
	require.NoError(t, err)
	require.Equal(t, version.Heze, benv.Version())
	wantRoot, err := pb.Message.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)
	gotRoot, err := benv.ExecutionRequestsRoot()
	require.NoError(t, err)
	require.Equal(t, wantRoot, gotRoot)

	full, err := blocks.UnblindEnvelope(blinded, pb.Message.Payload)
	require.NoError(t, err)
	out, ok := full.Proto().(*ethpb.SignedExecutionPayloadEnvelopeHeze)
	require.Equal(t, true, ok)
	want, err := pb.Message.HashTreeRoot()
	require.NoError(t, err)
	got, err := out.Message.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.DeepEqual(t, pb.Signature, out.Signature)
}
