package kv

import (
	"bytes"
	"testing"

	"github.com/OffchainLabs/prysm/v7/beacon-chain/db/iface"
	"github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	"github.com/OffchainLabs/prysm/v7/encoding/bytesutil"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/testing/require"
)

func TestStore_ExecutionPayloadEnvelope_GloasAndHezeSideBySide(t *testing.T) {
	db := setupDB(t)
	ctx := t.Context()

	gloas := testEnvelope(t)
	base := testEnvelope(t)
	heze := &ethpb.SignedExecutionPayloadEnvelopeHeze{
		Message: &ethpb.ExecutionPayloadEnvelopeHeze{
			Payload: base.Message.Payload,
			ExecutionRequests: &enginev1.ExecutionRequestsHeze{
				ValidatorPqRegistrations: []*enginev1.ValidatorPQRegistrationRequest{{
					SourceAddress:   bytes.Repeat([]byte{1}, 20),
					ValidatorPubkey: bytes.Repeat([]byte{2}, 48),
					PqData:          bytes.Repeat([]byte{3}, 64),
				}},
				BuilderPqRegistrations: []*enginev1.BuilderPQRegistrationRequest{{
					SourceAddress: bytes.Repeat([]byte{4}, 20),
					BuilderPubkey: bytes.Repeat([]byte{5}, 48),
					PqData:        bytes.Repeat([]byte{6}, 32),
				}},
			},
			BuilderIndex:          base.Message.BuilderIndex,
			BeaconBlockRoot:       bytesutil.PadTo([]byte("hezeroot"), 32),
			ParentBeaconBlockRoot: make([]byte, 32),
		},
		Signature: base.Signature,
	}
	heze.Message.Payload.BlockHash = bytesutil.PadTo([]byte("hezehash"), 32)

	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, wrapEnvelope(t, gloas)))
	hezeEnv, err := blocks.WrappedSignedExecutionPayloadEnvelope(heze)
	require.NoError(t, err)
	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, hezeEnv))

	got, err := db.ExecutionPayloadEnvelope(ctx, bytesutil.ToBytes32(gloas.Message.BeaconBlockRoot))
	require.NoError(t, err)
	_, ok := got.Proto().(*ethpb.SignedBlindedExecutionPayloadEnvelope)
	require.Equal(t, true, ok)

	got, err = db.ExecutionPayloadEnvelope(ctx, bytesutil.ToBytes32(heze.Message.BeaconBlockRoot))
	require.NoError(t, err)
	stored, ok := got.Proto().(*ethpb.SignedBlindedExecutionPayloadEnvelopeHeze)
	require.Equal(t, true, ok)
	require.Equal(t, 1, len(stored.Message.ExecutionRequests.ValidatorPqRegistrations))
	require.Equal(t, 1, len(stored.Message.ExecutionRequests.BuilderPqRegistrations))
	env, err := got.Envelope()
	require.NoError(t, err)
	want, err := heze.Message.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)
	gotRoot, err := env.ExecutionRequestsRoot()
	require.NoError(t, err)
	require.Equal(t, want, gotRoot)

	byHash, err := db.ExecutionPayloadEnvelopeByBlockHash(ctx, bytesutil.ToBytes32(heze.Message.Payload.BlockHash))
	require.NoError(t, err)
	_, ok = byHash.Proto().(*ethpb.SignedBlindedExecutionPayloadEnvelopeHeze)
	require.Equal(t, true, ok)

	blinded, err := blocks.BlindEnvelope(hezeEnv)
	require.NoError(t, err)
	outcome, err := db.SaveBlindedExecutionPayloadEnvelope(ctx, blinded)
	require.NoError(t, err)
	require.Equal(t, iface.EnvelopeSaveByteIdentical, outcome)
}
