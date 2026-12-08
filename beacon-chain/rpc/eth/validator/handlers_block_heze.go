package validator

import (
	"bytes"
	"net/http"

	"github.com/OffchainLabs/prysm/v7/api"
	"github.com/OffchainLabs/prysm/v7/api/server/structs"
	"github.com/OffchainLabs/prysm/v7/network/httputil"
	eth "github.com/OffchainLabs/prysm/v7/proto/prysm/v1alpha1"
	"github.com/OffchainLabs/prysm/v7/runtime/version"
)

func writeExecutionPayloadEnvelopeHeze(w http.ResponseWriter, r *http.Request, envelope *eth.ExecutionPayloadEnvelopeHeze, beaconBlockRoot []byte) {
	if !bytes.Equal(envelope.BeaconBlockRoot, beaconBlockRoot) {
		httputil.HandleError(w, "cached envelope beacon_block_root does not match request", http.StatusNotFound)
		return
	}
	w.Header().Set(api.VersionHeader, version.String(version.Heze))
	if httputil.RespondWithSsz(r) {
		sszBytes, err := envelope.MarshalSSZ()
		if err != nil {
			httputil.HandleError(w, "could not marshal envelope to SSZ: "+err.Error(), http.StatusInternalServerError)
			return
		}
		httputil.WriteSsz(w, sszBytes)
		return
	}
	jsonEnvelope, err := structs.ExecutionPayloadEnvelopeHezeFromConsensus(envelope)
	if err != nil {
		httputil.HandleError(w, "could not convert envelope to JSON: "+err.Error(), http.StatusInternalServerError)
		return
	}
	httputil.WriteJson(w, &structs.GetValidatorExecutionPayloadEnvelopeHezeResponse{
		Version: version.String(version.Heze),
		Data:    jsonEnvelope,
	})
}
