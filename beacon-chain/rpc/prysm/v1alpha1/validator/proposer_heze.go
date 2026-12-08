package validator

import (
	"context"

	"github.com/OffchainLabs/prysm/v7/config/params"
	"github.com/OffchainLabs/prysm/v7/consensus-types/interfaces"
	enginev1 "github.com/OffchainLabs/prysm/v7/proto/engine/v1"
	"github.com/OffchainLabs/prysm/v7/time/slots"
	"github.com/pkg/errors"
)

func (vs *Server) setParentExecutionRequestsHeze(ctx context.Context, sBlk interfaces.SignedBeaconBlock, parentFull bool) error {
	parentRoot := sBlk.Block().ParentRoot()
	parentSlot, err := vs.ForkchoiceFetcher.RecentBlockSlot(parentRoot)
	if err != nil {
		return errors.Wrap(err, "could not get parent block slot")
	}
	if slots.ToEpoch(parentSlot) < params.BeaconConfig().GloasForkEpoch || !parentFull {
		return sBlk.SetParentExecutionRequestsHeze(&enginev1.ExecutionRequestsHeze{})
	}
	signedEnvelope, err := vs.BeaconDB.ExecutionPayloadEnvelope(ctx, parentRoot)
	if err != nil {
		return errors.Wrap(err, "could not get parent execution payload envelope")
	}
	msg, err := signedEnvelope.Envelope()
	if err != nil {
		return errors.Wrap(err, "could not get parent execution payload envelope message")
	}
	return sBlk.SetParentExecutionRequestsHeze(msg.ExecutionRequestsHeze())
}
