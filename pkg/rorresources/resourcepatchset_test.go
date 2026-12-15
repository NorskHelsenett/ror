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
