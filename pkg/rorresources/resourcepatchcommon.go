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

// labels returns the label map, if the labels are empty or nil, it returns an empty label map.
func (p *ResourcePatch) getLabels() optional.Map[string, string] {
	meta, ok := p.Metadata.Value()
	if !ok {
		return optional.Map[string, string]{}
	}
	labels, ok := meta.Labels.Value()
	if !ok {
		return optional.Map[string, string]{}
	}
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

// annotations returns the annotations map, if the annotations are empty or nil, it returns an empty annotation map.
func (p *ResourcePatch) getAnnotations() optional.Map[string, string] {
	meta, ok := p.Metadata.Value()
	if !ok {
		return optional.Map[string, string]{}
	}

	annotations, ok := meta.Annotations.Value()
	if !ok {
		return optional.Map[string, string]{}
	}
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

// tags returns the tags map. If the tags are empty or nil, it returns an empty tag map.
func (p *ResourcePatch) getTags() rortypes.ResourcePatchTags {
	meta, ok := p.RorMeta.Value()
	if !ok {
		return rortypes.ResourcePatchTags{}
	}
	tags, ok := meta.Tags.Value()
	if !ok {
		return rortypes.ResourcePatchTags{}
	}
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
	return p.APIVersion
}

func (p *ResourcePatch) GetKind() string {
	return p.Kind
}

// GetRorMeta returns the RorMeta of the resource
func (p ResourcePatch) GetRorMeta() optional.Optional[rortypes.ResourcePatchRorMeta] {
	return p.RorMeta
}
