package sync

import (
	"reflect"
	"testing"

	"github.com/OffchainLabs/prysm/v7/beacon-chain/p2p"
	"github.com/OffchainLabs/prysm/v7/beacon-chain/p2p/types"
	"github.com/OffchainLabs/prysm/v7/config/params"
	"github.com/OffchainLabs/prysm/v7/consensus-types/primitives"
	ethpb "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/testing/require"
	"google.golang.org/protobuf/proto"
)

func TestExtractValidDataTypeFromTopic_PayloadEnvelope(t *testing.T) {
	params.SetupTestConfigCleanup(t)
	cfg := params.BeaconConfig()
	cfg.FuluForkEpoch = cfg.ElectraForkEpoch + 4096*2
	cfg.GloasForkEpoch = cfg.FuluForkEpoch + 4096*2
	cfg.HezeForkEpoch = cfg.GloasForkEpoch + 4096*2
	cfg.InitializeForkSchedule()
	types.InitializeDataMaps()

	for _, tt := range []struct {
		name  string
		epoch primitives.Epoch
		want  proto.Message
	}{
		{"gloas", cfg.GloasForkEpoch, &ethpb.SignedExecutionPayloadEnvelope{}},
		{"heze", cfg.HezeForkEpoch, &ethpb.SignedExecutionPayloadEnvelopeHeze{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			digest := params.ForkDigest(tt.epoch)
			got, err := extractValidDataTypeFromTopic(p2p.ExecutionPayloadEnvelopeTopicFormat, digest[:], nil)
			require.NoError(t, err)
			require.Equal(t, reflect.TypeOf(tt.want), reflect.TypeOf(got))
		})
	}
}
