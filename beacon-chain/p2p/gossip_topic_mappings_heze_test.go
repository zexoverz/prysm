package p2p

import (
	"reflect"
	"testing"

	"github.com/OffchainLabs/prysm/v7/config/params"
	"github.com/OffchainLabs/prysm/v7/consensus-types/primitives"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/testing/assert"
	"google.golang.org/protobuf/proto"
)

func TestGossipTopicMappings_PayloadEnvelopeHeze(t *testing.T) {
	params.SetupTestConfigCleanup(t)
	cfg := params.BeaconConfig().Copy()
	cfg.GloasForkEpoch, cfg.HezeForkEpoch = 7, 8
	params.OverrideBeaconConfig(cfg)
	for _, tt := range []struct {
		epoch primitives.Epoch
		want  proto.Message
	}{
		{7, &ethpb.SignedExecutionPayloadEnvelope{}},
		{8, &ethpb.SignedExecutionPayloadEnvelopeHeze{}},
		{9, &ethpb.SignedExecutionPayloadEnvelopeHeze{}},
	} {
		assert.Equal(t, reflect.TypeOf(tt.want), reflect.TypeOf(GossipTopicMappings(ExecutionPayloadEnvelopeTopicFormat, tt.epoch)))
		assert.Equal(t, ExecutionPayloadEnvelopeTopicFormat, GossipTypeMapping[reflect.TypeOf(tt.want)])
	}
}
