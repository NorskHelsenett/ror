package rortypes_test

import (
	"testing"

	"github.com/NorskHelsenett/ror/pkg/models/aclmodels/aclscope"
	"github.com/NorskHelsenett/ror/pkg/models/aclmodels/rorresourceowner"
	"github.com/NorskHelsenett/ror/pkg/rorresources/rortypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewResourceRorMetaNilOwnerref(t *testing.T) {
	meta := rortypes.NewResourceRorMeta(nil, rortypes.K8sActionUpdate)

	require.NotNil(t, meta, "a nil ownerref must not panic")
	assert.Equal(t, rorresourceowner.RorResourceOwnerReference{}, meta.Ownerref, "a nil ownerref leaves a zero owner reference")
	assert.Equal(t, rortypes.K8sActionUpdate, meta.Action)
	assert.NotNil(t, meta.Tags)
	assert.Empty(t, meta.Tags)
}

func TestNewResourceRorMetaCopiesOwnerref(t *testing.T) {
	ref := rorresourceowner.NewRorResourceOwnerReference(aclscope.Scope("cluster"), aclscope.Subject("subject-1"))

	meta := rortypes.NewResourceRorMeta(ref, rortypes.K8sActionAdd)

	require.NotNil(t, meta)
	assert.Equal(t, *ref, meta.Ownerref, "the owner reference is copied by value")
	assert.Equal(t, rortypes.K8sActionAdd, meta.Action)
	assert.NotNil(t, meta.Tags)
	assert.Empty(t, meta.Tags)
}
