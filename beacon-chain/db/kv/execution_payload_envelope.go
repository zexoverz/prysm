package kv

import (
	"bytes"
	"context"

	"github.com/OffchainLabs/prysm/v7/beacon-chain/db/iface"
	"github.com/OffchainLabs/prysm/v7/consensus-types/blocks"
	"github.com/OffchainLabs/prysm/v7/consensus-types/interfaces"
	"github.com/OffchainLabs/prysm/v7/monitoring/tracing/trace"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/golang/snappy"
	"github.com/pkg/errors"
	bolt "go.etcd.io/bbolt"
)

// SaveExecutionPayloadEnvelope blinds and saves a signed execution payload envelope keyed by
// beacon block root. The envelope is stored in blinded form: the full execution payload is replaced
// with its block hash. The full payload can later be retrieved from the EL via
// engine_getPayloadBodiesByHash.
// A secondary index from BlockHash → BeaconBlockRoot is maintained so that
// envelopes can be looked up by execution block hash.
func (s *Store) SaveExecutionPayloadEnvelope(ctx context.Context, env interfaces.ROSignedExecutionPayloadEnvelope) error {
	_, span := trace.StartSpan(ctx, "BeaconDB.SaveExecutionPayloadEnvelope")
	defer span.End()

	if env == nil || env.IsNil() {
		return errors.New("cannot save nil execution payload envelope")
	}
	blinded, err := blocks.BlindEnvelope(env)
	if err != nil {
		return err
	}
	msg, err := blinded.Envelope()
	if err != nil {
		return err
	}
	blockRoot := msg.BeaconBlockRoot()
	blockHash := msg.BlockHash()
	sszBytes, err := marshalBlindedEnvelope(blinded)
	if err != nil {
		return err
	}
	enc := snappy.Encode(nil, sszBytes)

	return s.db.Update(func(tx *bolt.Tx) error {
		if err := tx.Bucket(executionPayloadEnvelopesBucket).Put(blockRoot[:], enc); err != nil {
			return err
		}
		return tx.Bucket(executionPayloadEnvelopeBlockHashBucket).Put(blockHash[:], blockRoot[:])
	})
}

// SaveBlindedExecutionPayloadEnvelope saves an already-blinded signed execution payload envelope,
// performing the same primary and block-hash-index writes as SaveExecutionPayloadEnvelope.
// If an envelope is already stored for the same beacon block root, the existing entry is never
// overwritten: a byte-identical save is a no-op and a differing one reports a conflict.
func (s *Store) SaveBlindedExecutionPayloadEnvelope(ctx context.Context, env interfaces.ROSignedBlindedExecutionPayloadEnvelope) (iface.EnvelopeSaveOutcome, error) {
	_, span := trace.StartSpan(ctx, "BeaconDB.SaveBlindedExecutionPayloadEnvelope")
	defer span.End()

	if env == nil || env.IsNil() {
		return iface.EnvelopeSaveUnknown, errors.New("cannot save nil blinded execution payload envelope")
	}
	msg, err := env.Envelope()
	if err != nil {
		return iface.EnvelopeSaveUnknown, err
	}
	blockRoot := msg.BeaconBlockRoot()
	blockHash := msg.BlockHash()
	sszBytes, err := marshalBlindedEnvelope(env)
	if err != nil {
		return iface.EnvelopeSaveUnknown, err
	}

	outcome := iface.EnvelopeSaveUnknown
	err = s.db.Update(func(tx *bolt.Tx) error {
		bkt := tx.Bucket(executionPayloadEnvelopesBucket)
		if existing := bkt.Get(blockRoot[:]); existing != nil {
			// Compare decoded bytes rather than compressed bytes so the outcome does not
			// depend on the snappy encoder version that produced the stored entry.
			dec, err := snappy.Decode(nil, existing)
			if err != nil {
				return errors.Wrap(err, "could not snappy decode existing envelope")
			}
			if bytes.Equal(dec, sszBytes) {
				outcome = iface.EnvelopeSaveByteIdentical
			} else {
				outcome = iface.EnvelopeSaveConflict
			}
			return nil
		}
		if err := bkt.Put(blockRoot[:], snappy.Encode(nil, sszBytes)); err != nil {
			return err
		}
		if err := tx.Bucket(executionPayloadEnvelopeBlockHashBucket).Put(blockHash[:], blockRoot[:]); err != nil {
			return err
		}
		outcome = iface.EnvelopeSaveInserted
		return nil
	})
	if err != nil {
		// A failed transaction is rolled back, so no outcome describes what was stored.
		return iface.EnvelopeSaveUnknown, err
	}
	return outcome, nil
}

// ExecutionPayloadEnvelope retrieves the blinded signed execution payload envelope by beacon block root.
func (s *Store) ExecutionPayloadEnvelope(ctx context.Context, blockRoot [32]byte) (interfaces.ROSignedBlindedExecutionPayloadEnvelope, error) {
	_, span := trace.StartSpan(ctx, "BeaconDB.ExecutionPayloadEnvelope")
	defer span.End()

	var enc []byte
	if err := s.db.View(func(tx *bolt.Tx) error {
		bkt := tx.Bucket(executionPayloadEnvelopesBucket)
		enc = bkt.Get(blockRoot[:])
		return nil
	}); err != nil {
		return nil, err
	}
	if enc == nil {
		return nil, errors.Wrap(ErrNotFound, "execution payload envelope not found")
	}
	return decodeBlindedEnvelope(enc)
}

// ExecutionPayloadEnvelopeByBlockHash retrieves the blinded signed execution payload envelope
// by execution block hash. It uses the secondary BlockHash → BeaconBlockRoot index and then
// fetches the envelope from the primary bucket.
func (s *Store) ExecutionPayloadEnvelopeByBlockHash(ctx context.Context, blockHash [32]byte) (interfaces.ROSignedBlindedExecutionPayloadEnvelope, error) {
	_, span := trace.StartSpan(ctx, "BeaconDB.ExecutionPayloadEnvelopeByBlockHash")
	defer span.End()

	var enc []byte
	if err := s.db.View(func(tx *bolt.Tx) error {
		blockRoot := tx.Bucket(executionPayloadEnvelopeBlockHashBucket).Get(blockHash[:])
		if blockRoot == nil {
			return nil
		}
		enc = tx.Bucket(executionPayloadEnvelopesBucket).Get(blockRoot)
		return nil
	}); err != nil {
		return nil, err
	}
	if enc == nil {
		return nil, errors.Wrap(ErrNotFound, "execution payload envelope not found for block hash")
	}
	return decodeBlindedEnvelope(enc)
}

// HasExecutionPayloadEnvelope checks whether an execution payload envelope exists for the given beacon block root.
func (s *Store) HasExecutionPayloadEnvelope(ctx context.Context, blockRoot [32]byte) bool {
	_, span := trace.StartSpan(ctx, "BeaconDB.HasExecutionPayloadEnvelope")
	defer span.End()

	var exists bool
	if err := s.db.View(func(tx *bolt.Tx) error {
		bkt := tx.Bucket(executionPayloadEnvelopesBucket)
		exists = bkt.Get(blockRoot[:]) != nil
		return nil
	}); err != nil {
		return false
	}
	return exists
}

// DeleteExecutionPayloadEnvelope removes a signed execution payload envelope by beacon block root
// and cleans up the BlockHash index entry.
func (s *Store) DeleteExecutionPayloadEnvelope(ctx context.Context, blockRoot [32]byte) error {
	_, span := trace.StartSpan(ctx, "BeaconDB.DeleteExecutionPayloadEnvelope")
	defer span.End()

	return s.db.Update(func(tx *bolt.Tx) error {
		bkt := tx.Bucket(executionPayloadEnvelopesBucket)
		// Read the existing entry to find the BlockHash for index cleanup.
		enc := bkt.Get(blockRoot[:])
		if enc != nil {
			if blinded, err := decodeBlindedEnvelope(enc); err == nil {
				if msg, err := blinded.Envelope(); err == nil {
					blockHash := msg.BlockHash()
					if err := tx.Bucket(executionPayloadEnvelopeBlockHashBucket).Delete(blockHash[:]); err != nil {
						return err
					}
				}
			}
		}
		return bkt.Delete(blockRoot[:])
	})
}

// A Heze envelope is stored as hezeKey plus SSZ, a Gloas envelope as bare SSZ.
func marshalBlindedEnvelope(env interfaces.ROSignedBlindedExecutionPayloadEnvelope) ([]byte, error) {
	switch e := env.Proto().(type) {
	case *ethpb.SignedBlindedExecutionPayloadEnvelope:
		b, err := e.MarshalSSZ()
		return b, errors.Wrap(err, "could not marshal blinded envelope")
	case *ethpb.SignedBlindedExecutionPayloadEnvelopeHeze:
		b, err := e.MarshalSSZTo(bytes.Clone(hezeKey))
		return b, errors.Wrap(err, "could not marshal blinded envelope")
	default:
		return nil, errors.Errorf("unsupported blinded envelope type %T", e)
	}
}

func decodeBlindedEnvelope(enc []byte) (interfaces.ROSignedBlindedExecutionPayloadEnvelope, error) {
	dec, err := snappy.Decode(nil, enc)
	if err != nil {
		return nil, errors.Wrap(err, "could not snappy decode envelope")
	}
	if bytes.HasPrefix(dec, hezeKey) {
		blinded := &ethpb.SignedBlindedExecutionPayloadEnvelopeHeze{}
		if err := blinded.UnmarshalSSZ(dec[len(hezeKey):]); err != nil {
			return nil, errors.Wrap(err, "could not unmarshal blinded envelope")
		}
		return blocks.WrappedROSignedBlindedExecutionPayloadEnvelopeHeze(blinded)
	}
	blinded := &ethpb.SignedBlindedExecutionPayloadEnvelope{}
	if err := blinded.UnmarshalSSZ(dec); err != nil {
		return nil, errors.Wrap(err, "could not unmarshal blinded envelope")
	}
	return blocks.WrappedROSignedBlindedExecutionPayloadEnvelope(blinded)
}
