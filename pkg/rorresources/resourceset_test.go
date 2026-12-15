package rorresources_test

import (
	"testing"

	"github.com/NorskHelsenett/ror/pkg/rorresources"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func newTestResourceSetMember(t *testing.T, uid string) *rorresources.Resource {
	t.Helper()

	res := rorresources.NewRorKubernetesClusterResource()
	res.Metadata = metav1.ObjectMeta{Name: "a-resource", UID: types.UID(uid)}
	return res
}

func TestResourceSetGetOnEmptySet(t *testing.T) {
	set := rorresources.NewResourceSet()
	assert.Nil(t, set.Get(), "Get on an empty set must return nil instead of panicking")
}

func TestResourceSetGetIterates(t *testing.T) {
	set := rorresources.NewResourceSet()
	first := newTestResourceSetMember(t, "uid-1")
	second := newTestResourceSetMember(t, "uid-2")
	set.Add(first)
	set.Add(second)

	assert.Same(t, first, set.Get(), "Get before Next returns the first resource")
	require.True(t, set.Next())
	assert.Same(t, first, set.Get())
	require.True(t, set.Next())
	assert.Same(t, second, set.Get())
	require.False(t, set.Next())
	assert.Same(t, first, set.Get(), "Get after exhaustion restarts at the first resource")
}

func TestResourceSetGetAfterShrink(t *testing.T) {
	set := rorresources.NewResourceSet()
	set.Add(newTestResourceSetMember(t, "uid-1"))
	set.Add(newTestResourceSetMember(t, "uid-2"))

	require.True(t, set.Next())
	require.True(t, set.Next())
	set.DeleteByUid("uid-1")

	assert.Nil(t, set.Get(), "a stale cursor past the shrunken set must return nil instead of panicking")
}

func TestResourceSetGetOnNilReceiver(t *testing.T) {
	var set *rorresources.ResourceSet
	assert.Nil(t, set.Get(), "Get on a nil set must return nil instead of panicking")
}

// GetByName matches the guarded GetByUid, and the trivial readers treat a nil
// set as empty.
func TestResourceSetNilReceiverGetByNameLenAndGetAll(t *testing.T) {
	var rs *rorresources.ResourceSet

	assert.Nil(t, rs.GetByName("x"), "GetByName guards nil like GetByUid")
	assert.Equal(t, 0, rs.Len())
	assert.Nil(t, rs.GetAll())
}

func TestResourceSetNilReceiverMutatorsStayPanicky(t *testing.T) {
	var rs *rorresources.ResourceSet

	assert.Panics(t, func() { rs.DeleteByUid("x") }, "a nil mutator receiver is a programming error, not a state")
}

func TestResourceSetGetByNameFinds(t *testing.T) {
	set := rorresources.NewResourceSet()
	set.Add(newTestResourceSetMember(t, "uid-1"))

	assert.NotNil(t, set.GetByName("a-resource"))
	assert.Nil(t, set.GetByName("nope"))
}
