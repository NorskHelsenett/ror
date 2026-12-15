package rorresources

import (
	"github.com/NorskHelsenett/ror/pkg/helpers/optional"
	"github.com/NorskHelsenett/ror/pkg/models/aclmodels/rorresourceowner"
	"github.com/NorskHelsenett/ror/pkg/rorresources/rortypes"
)

// This file holds helpers for the common part of a patch like labels, annotations, tags.
//
// Example:
//
//	patch := rorresources.NewResourcePatchKubernetesCluster(uid).
//	    SetLabel("team", "platform").
//	    RemoveTag("deprecated").
//	    SetKubernetesCluster(clusterPatch)

// getLabels returns the label map, if the labels are unset it initializes an
// empty label map, wires it into the patch and returns it, so callers can
// mutate the returned map and have the change land on the patch.
func (p *ResourcePatch) getLabels() optional.Map[string, string] {
	meta, _ := p.Metadata.Value()
	labels, ok := meta.Labels.Value()
	if !ok {
		labels = optional.Map[string, string]{}
		meta.Labels.Set(labels)
	}
	p.Metadata.Set(meta)
	return labels
}

// SetLabel adds a label to the patch.
func (p *ResourcePatch) SetLabel(key string, value string) *ResourcePatch {
	p.getLabels().Set(key, value)
	return p
}

// RemoveLabel removes a label.
func (p *ResourcePatch) RemoveLabel(key string) *ResourcePatch {
	p.getLabels().Delete(key)
	return p
}

// patchedLabels returns the labels the patch carries, without changing any
// state. An unset or null labels field returns nil: a patch that does not set
// label values has nothing for a label filter to match on, and reading the
// labels must not initialize or overwrite the metadata of the patch.
func (p *ResourcePatch) patchedLabels() optional.Map[string, string] {
	meta, ok := p.Metadata.Value()
	if !ok {
		return nil
	}
	labels, ok := meta.Labels.Value()
	if !ok {
		return nil
	}
	return labels
}

// getAnnotations returns the annotations map, if the annotations are unset it
// initializes an empty annotations map, wires it into the patch and returns
// it, so callers can mutate the returned map and have the change land on the
// patch.
func (p *ResourcePatch) getAnnotations() optional.Map[string, string] {
	meta, _ := p.Metadata.Value()
	annotations, ok := meta.Annotations.Value()
	if !ok {
		annotations = optional.Map[string, string]{}
		meta.Annotations.Set(annotations)
	}
	p.Metadata.Set(meta)
	return annotations
}

// SetAnnotation adds an annotation to the patch.
func (p *ResourcePatch) SetAnnotation(key string, value string) *ResourcePatch {
	p.getAnnotations().Set(key, value)
	return p
}

// RemoveAnnotation removes an annotation.
func (p *ResourcePatch) RemoveAnnotation(key string) *ResourcePatch {
	p.getAnnotations().Delete(key)
	return p
}

// getTags returns the tags map, if the tags are unset it initializes an empty
// tags map, wires it into the patch and returns it, so callers can mutate the
// returned map and have the change land on the patch.
func (p *ResourcePatch) getTags() rortypes.ResourcePatchTags {
	meta, _ := p.RorMeta.Value()
	tags, ok := meta.Tags.Value()
	if !ok {
		tags = rortypes.ResourcePatchTags{}
		meta.Tags.Set(tags)
	}
	p.RorMeta.Set(meta)
	return tags
}

// SetTag adds or updates a tag by key.
func (p *ResourcePatch) SetTag(key string, value string) *ResourcePatch {
	p.getTags()[key] = optional.NewOptional(rortypes.ResourcePatchTag{
		Value: optional.NewOptional(value),
	})
	return p
}

// RemoveTag removes a tag by key.
func (p *ResourcePatch) RemoveTag(key string) *ResourcePatch {
	p.getTags()[key] = optional.Null[rortypes.ResourcePatchTag]()
	return p
}

// SetOwnerref sets the owner reference of the resource.
func (p *ResourcePatch) SetOwnerref(ownerref rorresourceowner.RorResourceOwnerReference) *ResourcePatch {
	meta, _ := p.RorMeta.Value()
	meta.Ownerref.Set(ownerref)
	p.RorMeta.Set(meta)
	return p
}

// GetAPIVersion returns the API version of the resource
func (p *ResourcePatch) GetAPIVersion() string {
	if p == nil {
		return ""
	}
	return p.APIVersion
}

func (p *ResourcePatch) GetKind() string {
	if p == nil {
		return ""
	}
	return p.Kind
}

// GetRorMeta returns the RorMeta of the resource. A nil patch reports an
// unset RorMeta, like the guarded getters in this family.
func (p *ResourcePatch) GetRorMeta() optional.Optional[rortypes.ResourcePatchRorMeta] {
	if p == nil {
		return optional.Unset[rortypes.ResourcePatchRorMeta]()
	}
	return p.RorMeta
}
