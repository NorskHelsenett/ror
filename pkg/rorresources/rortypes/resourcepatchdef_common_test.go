package rortypes_test

import (
	"encoding/json"
	"testing"

	"github.com/NorskHelsenett/ror/pkg/rorresources/rortypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func newPatchableResource() rortypes.CommonResource {
	return rortypes.CommonResource{
		Metadata: metav1.ObjectMeta{
			Name:            "a-cluster",
			Namespace:       "default",
			UID:             types.UID("uid-1"),
			ResourceVersion: "17",
			Labels:          map[string]string{"team": "infra"},
		},
		RorMeta: rortypes.ResourceRorMeta{
			Hash:         "derived-hash",
			Version:      "3",
			LastReported: "2026-01-01T00:00:00Z",
		},
	}
}

// A top-level null on metadata must not rewrite identity the patch mirror
// deliberately does not carry (name, uid, namespace, resourceVersion).
func TestResourcePatchCommonRejectsNullMetadata(t *testing.T) {
	var patch rortypes.ResourcePatchCommon
	require.NoError(t, json.Unmarshal([]byte(`{"metadata": null}`), &patch))
	require.True(t, patch.Metadata.IsNull())

	target := newPatchableResource()
	err := patch.ApplyTo(&target)

	require.ErrorIs(t, err, rortypes.ErrPatchNullMetadata)
	assert.Equal(t, "a-cluster", target.Metadata.Name, "a rejected patch must not touch the target")
	assert.Equal(t, types.UID("uid-1"), target.Metadata.UID, "a rejected patch must not touch the target")
	assert.Equal(t, "default", target.Metadata.Namespace, "a rejected patch must not touch the target")
	assert.Equal(t, "17", target.Metadata.ResourceVersion, "a rejected patch must not touch the target")
	assert.Equal(t, map[string]string{"team": "infra"}, target.Metadata.Labels)
}

// A top-level null on rormeta must not wipe the derived Hash.
func TestResourcePatchCommonRejectsNullRormeta(t *testing.T) {
	var patch rortypes.ResourcePatchCommon
	require.NoError(t, json.Unmarshal([]byte(`{"rormeta": null}`), &patch))
	require.True(t, patch.RorMeta.IsNull())

	target := newPatchableResource()
	err := patch.ApplyTo(&target)

	require.ErrorIs(t, err, rortypes.ErrPatchNullRormeta)
	assert.Equal(t, "derived-hash", target.RorMeta.Hash, "a rejected patch must not touch the target")
	assert.Equal(t, "3", target.RorMeta.Version, "a rejected patch must not touch the target")
}

// The fine-grained null documented on ResourcePatchObjectMeta keeps working:
// it clears only the field it is set on.
func TestResourcePatchCommonLabelsNullClearsOnlyLabels(t *testing.T) {
	var patch rortypes.ResourcePatchCommon
	require.NoError(t, json.Unmarshal([]byte(`{"metadata": {"labels": null}}`), &patch))

	target := newPatchableResource()
	require.NoError(t, patch.ApplyTo(&target))

	assert.Empty(t, target.Metadata.Labels, "labels:null clears labels as documented")
	assert.Equal(t, "a-cluster", target.Metadata.Name, "labels:null keeps name")
	assert.Equal(t, types.UID("uid-1"), target.Metadata.UID, "labels:null keeps uid")
	assert.Equal(t, "derived-hash", target.RorMeta.Hash, "labels:null keeps rormeta")
}

// The value path applies labels per key and leaves identity untouched.
func TestResourcePatchCommonMetadataValueKeepsIdentity(t *testing.T) {
	var patch rortypes.ResourcePatchCommon
	require.NoError(t, json.Unmarshal([]byte(`{"metadata": {"labels": {"team": "platform"}}}`), &patch))

	target := newPatchableResource()
	require.NoError(t, patch.ApplyTo(&target))

	assert.Equal(t, map[string]string{"team": "platform"}, target.Metadata.Labels)
	assert.Equal(t, "a-cluster", target.Metadata.Name)
	assert.Equal(t, types.UID("uid-1"), target.Metadata.UID)
	assert.Equal(t, "17", target.Metadata.ResourceVersion)
}

// An unset common patch leaves the target completely untouched.
func TestResourcePatchCommonUnsetLeavesTargetUntouched(t *testing.T) {
	var patch rortypes.ResourcePatchCommon
	require.NoError(t, json.Unmarshal([]byte(`{}`), &patch))

	target := newPatchableResource()
	require.NoError(t, patch.ApplyTo(&target))

	assert.Equal(t, newPatchableResource(), target)
}
