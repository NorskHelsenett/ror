package rorresources_test

import (
	"testing"

	"github.com/NorskHelsenett/ror/pkg/rorresources"
	"github.com/NorskHelsenett/ror/pkg/rorresources/rortypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterByLabelsLeavesUntouchedPatchesAlone(t *testing.T) {
	set := rorresources.NewResourcePatchSet()
	patch := rorresources.NewResourcePatchKubernetesCluster("uid-1")
	require.NoError(t, set.Add(patch))

	filtered := set.FilterByLabels(map[string]string{"team": "infra"})

	assert.False(t, patch.Metadata.IsSet(), "filtering a patch without metadata must not write metadata into it")
	assert.True(t, patch.IsEmpty(), "filtering must not turn an empty patch into a non-empty one")
	assert.Equal(t, 0, filtered.Len(), "a patch without labels matches no label filter")
}

func TestFilterByLabelsKeepsTheClearAllLabelsIntent(t *testing.T) {
	set := rorresources.NewResourcePatchSet()
	patch := rorresources.NewResourcePatchKubernetesCluster("uid-1")
	meta := rortypes.ResourcePatchObjectMeta{}
	meta.Labels.SetNull()
	patch.Metadata.Set(meta)
	require.NoError(t, set.Add(patch))

	filtered := set.FilterByLabels(map[string]string{"team": "infra"})

	meta, ok := patch.Metadata.Value()
	require.True(t, ok, "the metadata part of the patch must survive filtering")
	assert.True(t, meta.Labels.IsNull(), "labels set to null must stay null, filtering must not overwrite the clear-all intent")
	assert.Equal(t, 0, filtered.Len(), "a patch that clears all labels matches no label filter")
}

func TestFilterByLabelsSelectsMatchingPatches(t *testing.T) {
	set := rorresources.NewResourcePatchSet()
	match := rorresources.NewResourcePatchKubernetesCluster("uid-1")
	match.SetLabel("team", "infra")
	other := rorresources.NewResourcePatchKubernetesCluster("uid-2")
	other.SetLabel("team", "platform")
	require.NoError(t, set.Add(match))
	require.NoError(t, set.Add(other))

	filtered := set.FilterByLabels(map[string]string{"team": "infra"})

	require.Equal(t, 1, filtered.Len())
	assert.Same(t, match, filtered.GetByUID("uid-1"))
}

func TestResourcePatchSetGetOnEmptySet(t *testing.T) {
	set := rorresources.NewResourcePatchSet()
	assert.Nil(t, set.Get(), "Get on an empty set must return nil instead of panicking")
}

func TestResourcePatchSetGetIterates(t *testing.T) {
	set := rorresources.NewResourcePatchSet()
	first := rorresources.NewResourcePatchKubernetesCluster("uid-1")
	second := rorresources.NewResourcePatchKubernetesCluster("uid-2")
	require.NoError(t, set.Add(first))
	require.NoError(t, set.Add(second))

	assert.Same(t, first, set.Get(), "Get before Next returns the first patch")
	require.True(t, set.Next())
	assert.Same(t, first, set.Get())
	require.True(t, set.Next())
	assert.Same(t, second, set.Get())
	require.False(t, set.Next())
	assert.Same(t, first, set.Get(), "Get after exhaustion restarts at the first patch")
}

func TestResourcePatchSetGetAfterShrink(t *testing.T) {
	set := rorresources.NewResourcePatchSet()
	require.NoError(t, set.Add(rorresources.NewResourcePatchKubernetesCluster("uid-1")))
	require.NoError(t, set.Add(rorresources.NewResourcePatchKubernetesCluster("uid-2")))

	require.True(t, set.Next())
	require.True(t, set.Next())
	set.DeleteByUID("uid-1")

	assert.Nil(t, set.Get(), "a stale cursor past the shrunken set must return nil instead of panicking")
}

func TestResourcePatchSetGetOnNilReceiver(t *testing.T) {
	var set *rorresources.ResourcePatchSet
	assert.Nil(t, set.Get(), "Get on a nil set must return nil instead of panicking")
}

// The trivial readers treat a nil set as empty, matching the guarded Get and
// GetByUID.
func TestResourcePatchSetNilReceiverLenAndGetAll(t *testing.T) {
	var rs *rorresources.ResourcePatchSet

	assert.Equal(t, 0, rs.Len())
	assert.Nil(t, rs.GetAll())
}

// Mutators keep panicking on a nil receiver: that is a programming error, not
// a state. Pinned so the boundary stays deliberate.
func TestResourcePatchSetNilReceiverMutatorsStayPanicky(t *testing.T) {
	var rs *rorresources.ResourcePatchSet

	assert.Panics(t, func() { _ = rs.Add(rorresources.NewResourcePatchKubernetesCluster("x")) })
	assert.Panics(t, func() { _ = rs.Next() })
}
