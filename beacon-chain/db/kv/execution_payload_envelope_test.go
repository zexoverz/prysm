package kv

import (
	"bytes"
	"context"
	"testing"

	"github.com/OffchainLabs/prysm/v7/beacon-chain/db/iface"
	"github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	"github.com/OffchainLabs/prysm/v7/consensus-types/interfaces"
	"github.com/OffchainLabs/prysm/v7/consensus-types/primitives"
	"github.com/OffchainLabs/prysm/v7/encoding/bytesutil"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/testing/assert"
	"github.com/OffchainLabs/prysm/v7/testing/require"
)

func testEnvelope(t *testing.T) *ethpb.SignedExecutionPayloadEnvelope {
	t.Helper()
	return &ethpb.SignedExecutionPayloadEnvelope{
		Message: &ethpb.ExecutionPayloadEnvelope{
			Payload: &enginev1.ExecutionPayloadGloas{
				ParentHash:    bytesutil.PadTo([]byte("parent"), 32),
				FeeRecipient:  bytesutil.PadTo([]byte("fee"), 20),
				StateRoot:     bytesutil.PadTo([]byte("stateroot"), 32),
				ReceiptsRoot:  bytesutil.PadTo([]byte("receipts"), 32),
				LogsBloom:     bytesutil.PadTo([]byte{}, 256),
				PrevRandao:    bytesutil.PadTo([]byte("randao"), 32),
				BlockNumber:   100,
				GasLimit:      30000000,
				GasUsed:       21000,
				Timestamp:     1000,
				ExtraData:     []byte("extra"),
				BaseFeePerGas: bytesutil.PadTo([]byte{1}, 32),
				BlockHash:     bytesutil.PadTo([]byte("blockhash"), 32),
				Transactions:  txList(t, []byte("tx1"), []byte("tx2")),
				Withdrawals:   []*enginev1.Withdrawal{{Index: 1, ValidatorIndex: 2, Address: bytesutil.PadTo([]byte("addr"), 20), Amount: 100}},
				BlobGasUsed:   131072,
				ExcessBlobGas: 0,
				SlotNumber:    99,
			},
			ExecutionRequests:     &enginev1.ExecutionRequestsGloas{},
			BuilderIndex:          primitives.BuilderIndex(42),
			BeaconBlockRoot:       bytesutil.PadTo([]byte("beaconroot"), 32),
			ParentBeaconBlockRoot: make([]byte, 32),
		},
		Signature: bytesutil.PadTo([]byte("sig"), 96),
	}
}

func wrapEnvelope(t *testing.T, env *ethpb.SignedExecutionPayloadEnvelope) interfaces.ROSignedExecutionPayloadEnvelope {
	t.Helper()
	w, err := blocks.WrappedROSignedExecutionPayloadEnvelope(env)
	require.NoError(t, err)
	return w
}

func blindEnvelope(t *testing.T, env *ethpb.SignedExecutionPayloadEnvelope) interfaces.ROSignedBlindedExecutionPayloadEnvelope {
	t.Helper()
	b, err := blocks.BlindEnvelope(wrapEnvelope(t, env))
	require.NoError(t, err)
	return b
}

func blindedProto(t *testing.T, env interfaces.ROSignedBlindedExecutionPayloadEnvelope) *ethpb.SignedBlindedExecutionPayloadEnvelope {
	t.Helper()
	pb, ok := env.Proto().(*ethpb.SignedBlindedExecutionPayloadEnvelope)
	require.Equal(t, true, ok)
	return pb
}

func TestStore_SaveAndRetrieveExecutionPayloadEnvelope(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	env := testEnvelope(t)

	// Keyed by beacon block root.
	blockRoot := bytesutil.ToBytes32(env.Message.BeaconBlockRoot)

	// Initially should not exist.
	assert.Equal(t, false, db.HasExecutionPayloadEnvelope(ctx, blockRoot))

	// Save (always blinds internally).
	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, wrapEnvelope(t, env)))

	// Should exist now.
	assert.Equal(t, true, db.HasExecutionPayloadEnvelope(ctx, blockRoot))

	// Load and verify it's blinded.
	loadedEnv, err := db.ExecutionPayloadEnvelope(ctx, blockRoot)
	require.NoError(t, err)
	loaded := blindedProto(t, loadedEnv)

	// Verify metadata is preserved.
	assert.Equal(t, primitives.Slot(env.Message.Payload.SlotNumber), loaded.Message.Slot)
	assert.Equal(t, env.Message.BuilderIndex, loaded.Message.BuilderIndex)
	assert.DeepEqual(t, env.Message.BeaconBlockRoot, loaded.Message.BeaconBlockRoot)
	assert.DeepEqual(t, env.Signature, loaded.Signature)

	// BlockHash should be the payload's block hash (not a hash tree root).
	assert.DeepEqual(t, env.Message.Payload.BlockHash, loaded.Message.BlockHash)
	assert.Equal(t, true, bytes.Equal(env.Message.Payload.ParentHash, loaded.Message.ParentBlockHash))
}

func TestStore_DeleteExecutionPayloadEnvelope(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	env := testEnvelope(t)
	blockRoot := bytesutil.ToBytes32(env.Message.BeaconBlockRoot)

	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, wrapEnvelope(t, env)))
	assert.Equal(t, true, db.HasExecutionPayloadEnvelope(ctx, blockRoot))

	require.NoError(t, db.DeleteExecutionPayloadEnvelope(ctx, blockRoot))
	assert.Equal(t, false, db.HasExecutionPayloadEnvelope(ctx, blockRoot))
}

func TestStore_ExecutionPayloadEnvelope_NotFound(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	nonExistent := bytesutil.ToBytes32([]byte("nonexistent"))

	_, err := db.ExecutionPayloadEnvelope(ctx, nonExistent)
	require.ErrorContains(t, "not found", err)
}

func TestStore_SaveExecutionPayloadEnvelope_NilRejected(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	err := db.SaveExecutionPayloadEnvelope(ctx, nil)
	require.ErrorContains(t, "nil", err)
}

func TestStore_ExecutionPayloadEnvelopeByBlockHash(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	env := testEnvelope(t)
	blockHash := bytesutil.ToBytes32(env.Message.Payload.BlockHash)

	// Save envelope — should populate both primary and BlockHash index.
	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, wrapEnvelope(t, env)))

	// Look up by block hash.
	loadedEnv, err := db.ExecutionPayloadEnvelopeByBlockHash(ctx, blockHash)
	require.NoError(t, err)
	loaded := blindedProto(t, loadedEnv)
	assert.Equal(t, primitives.Slot(env.Message.Payload.SlotNumber), loaded.Message.Slot)
	assert.DeepEqual(t, env.Message.Payload.BlockHash, loaded.Message.BlockHash)
	assert.Equal(t, true, bytes.Equal(env.Message.Payload.ParentHash, loaded.Message.ParentBlockHash))
}

func TestStore_ExecutionPayloadEnvelopeByBlockHash_NotFound(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	nonExistent := bytesutil.ToBytes32([]byte("nonexistent"))

	_, err := db.ExecutionPayloadEnvelopeByBlockHash(ctx, nonExistent)
	require.ErrorContains(t, "not found", err)
}

func TestStore_DeleteExecutionPayloadEnvelope_CleansBlockHashIndex(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	env := testEnvelope(t)
	blockRoot := bytesutil.ToBytes32(env.Message.BeaconBlockRoot)
	blockHash := bytesutil.ToBytes32(env.Message.Payload.BlockHash)

	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, wrapEnvelope(t, env)))

	// Verify BlockHash lookup works before delete.
	_, err := db.ExecutionPayloadEnvelopeByBlockHash(ctx, blockHash)
	require.NoError(t, err)

	// Delete should clean up both buckets.
	require.NoError(t, db.DeleteExecutionPayloadEnvelope(ctx, blockRoot))

	_, err = db.ExecutionPayloadEnvelopeByBlockHash(ctx, blockHash)
	require.ErrorContains(t, "not found", err)
}

func TestBlindEnvelope_PreservesBlockHash(t *testing.T) {
	env := testEnvelope(t)

	blinded := blindedProto(t, blindEnvelope(t, env))

	// Should contain the block hash from the payload, not a hash tree root.
	assert.DeepEqual(t, env.Message.Payload.BlockHash, blinded.Message.BlockHash)
	assert.Equal(t, true, bytes.Equal(env.Message.Payload.ParentHash, blinded.Message.ParentBlockHash))

	// Metadata should be preserved.
	assert.Equal(t, env.Message.BuilderIndex, blinded.Message.BuilderIndex)
	assert.Equal(t, primitives.Slot(env.Message.Payload.SlotNumber), blinded.Message.Slot)
	assert.DeepEqual(t, env.Message.BeaconBlockRoot, blinded.Message.BeaconBlockRoot)
	assert.DeepEqual(t, env.Signature, blinded.Signature)
}

func TestStore_SaveBlindedExecutionPayloadEnvelope_Outcomes(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	env := testEnvelope(t)
	blindedEnv := blindEnvelope(t, env)
	blinded := blindedProto(t, blindedEnv)
	blockRoot := bytesutil.ToBytes32(env.Message.BeaconBlockRoot)
	blockHash := bytesutil.ToBytes32(env.Message.Payload.BlockHash)

	// First save inserts and writes both the primary entry and the block hash index.
	outcome, err := db.SaveBlindedExecutionPayloadEnvelope(ctx, blindedEnv)
	require.NoError(t, err)
	require.Equal(t, iface.EnvelopeSaveInserted, outcome)
	require.Equal(t, true, db.HasExecutionPayloadEnvelope(ctx, blockRoot))
	byHash, err := db.ExecutionPayloadEnvelopeByBlockHash(ctx, blockHash)
	require.NoError(t, err)
	require.DeepEqual(t, blinded.Message.BlockHash, blindedProto(t, byHash).Message.BlockHash)

	// Saving the identical envelope again is a no-op.
	outcome, err = db.SaveBlindedExecutionPayloadEnvelope(ctx, blindedEnv)
	require.NoError(t, err)
	require.Equal(t, iface.EnvelopeSaveByteIdentical, outcome)

	// A differing envelope for the same block root reports a conflict and keeps the original.
	conflictingEnv := testEnvelope(t)
	conflictingEnv.Message.BuilderIndex++
	conflicting := blindEnvelope(t, conflictingEnv)
	outcome, err = db.SaveBlindedExecutionPayloadEnvelope(ctx, conflicting)
	require.NoError(t, err)
	require.Equal(t, iface.EnvelopeSaveConflict, outcome)
	stored, err := db.ExecutionPayloadEnvelope(ctx, blockRoot)
	require.NoError(t, err)
	require.Equal(t, blinded.Message.BuilderIndex, blindedProto(t, stored).Message.BuilderIndex)

	// A failed save never reports an outcome that reads as success.
	outcome, err = db.SaveBlindedExecutionPayloadEnvelope(ctx, nil)
	require.NotNil(t, err)
	require.Equal(t, iface.EnvelopeSaveUnknown, outcome)
}

func TestStore_SaveBlindedExecutionPayloadEnvelope_MatchesFullSavePath(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()
	env := testEnvelope(t)
	blockRoot := bytesutil.ToBytes32(env.Message.BeaconBlockRoot)

	// Blinding and saving must be byte-identical to the full-envelope save path.
	require.NoError(t, db.SaveExecutionPayloadEnvelope(ctx, wrapEnvelope(t, env)))
	outcome, err := db.SaveBlindedExecutionPayloadEnvelope(ctx, blindEnvelope(t, env))
	require.NoError(t, err)
	require.Equal(t, iface.EnvelopeSaveByteIdentical, outcome)
	require.Equal(t, true, db.HasExecutionPayloadEnvelope(ctx, blockRoot))
}

// txList builds a serialized transaction list from fixture transactions.
func txList(t *testing.T, txs ...[]byte) *enginev1.ProgressiveTransactionList {
	t.Helper()
	l, err := enginev1.NewProgressiveTransactionList(txs)
	require.NoError(t, err)
	return l
}
