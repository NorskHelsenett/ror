package optional_test

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/NorskHelsenett/ror/pkg/helpers/optional"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapAppliesPerKey(t *testing.T) {
	target := map[string]string{"keep": "me", "drop": "me", "change": "old"}

	patch := optional.Map[string, string]{}
	patch.Set("change", "new")
	patch.Set("add", "value")
	patch.Delete("drop")

	require.NoError(t, patch.ApplyTo(&target))

	assert.Equal(t, map[string]string{"keep": "me", "change": "new", "add": "value"}, target)
}

func TestMapAllocatesANilTarget(t *testing.T) {
	var target map[string]string
	require.NoError(t, optional.NewMap(map[string]string{"a": "b"}).ApplyTo(&target))
	assert.Equal(t, map[string]string{"a": "b"}, target)

	var untouched map[string]string
	deletePatch := optional.Map[string, string]{}
	deletePatch.Delete("a")
	require.NoError(t, deletePatch.ApplyTo(&untouched))
	assert.Nil(t, untouched, "deleting from a nil map must not allocate one")
}

// The zero value of Map is a nil map: Get reads it safely, but Set and Delete
// panic — the mutation methods need an initialized map, which is what NewMap
// and composite literals provide.
func TestMapZeroValueIsGetSafeButPanicsOnMutation(t *testing.T) {
	var m optional.Map[string, string]

	v, ok := m.Get("anything")
	assert.False(t, ok, "Get on the zero value is safe")
	assert.Equal(t, "", v)

	assert.Panics(t, func() { m.Set("a", "b") }, "Set on a nil map panics")
	assert.Panics(t, func() { m.Delete("a") }, "Delete on a nil map panics")
}

func TestMapWrappedInAnOptionalCarriesTheThreeStates(t *testing.T) {
	type doc struct {
		Labels optional.Optional[optional.Map[string, string]] `json:"labels,omitzero"`
	}

	original := map[string]string{"a": "1", "b": "2"}

	target := copyMaps(original)
	var untouched doc
	require.NoError(t, json.Unmarshal([]byte(`{}`), &untouched))
	require.NoError(t, optional.ApplyNested(untouched.Labels, &target))
	assert.Equal(t, original, target, "an unset map is left untouched")

	target = copyMaps(original)
	var cleared doc
	require.NoError(t, json.Unmarshal([]byte(`{"labels":null}`), &cleared))
	require.NoError(t, optional.ApplyNested(cleared.Labels, &target))
	assert.Empty(t, target, "a null map is cleared")

	target = copyMaps(original)
	var merged doc
	require.NoError(t, json.Unmarshal([]byte(`{"labels":{"a":null,"c":"3"}}`), &merged))
	require.NoError(t, optional.ApplyNested(merged.Labels, &target))
	assert.Equal(t, map[string]string{"b": "2", "c": "3"}, target, "a map value is merged per key")
}

func TestMapGetReportsOnlyKeysSetToAValue(t *testing.T) {
	patch := optional.Map[string, string]{}
	patch.Set("set", "value")
	patch.Delete("deleted")

	value, ok := patch.Get("set")
	assert.True(t, ok, "a key set to a value is reported")
	assert.Equal(t, "value", value)

	value, ok = patch.Get("deleted")
	assert.False(t, ok, "a key marked for deletion carries no value and must report false")
	assert.Equal(t, "", value)

	value, ok = patch.Get("absent")
	assert.False(t, ok, "an absent key reports false")
	assert.Equal(t, "", value)
}

func copyMaps(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	maps.Copy(out, in)
	return out
}
