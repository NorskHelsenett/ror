// Package rortypes delivers apicontracts for resources
package rortypes

import (
	"errors"

	"github.com/NorskHelsenett/ror/pkg/models/aclmodels/aclscope"
	"github.com/NorskHelsenett/ror/pkg/models/aclmodels/rorresourceowner"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ResourceAction string

const (
	K8sActionAdd      ResourceAction = "Add"
	K8sActionDelete   ResourceAction = "Delete"
	K8sActionUpdate   ResourceAction = "Update"
	TAG_SLACK_CHANNEL string         = "SlackChannelId"
)

var (
	// aclmodels.ErrInvalidScope is returned when the scope is invalid
	ErrInvalidScope   = errors.New("invalid scope")
	ErrInvalidSubject = errors.New("invalid subject")
	ErrPatchNilTarget = errors.New("patch target is nil")
)

type ResourceTagProperties string

const (
	TagPropertiesColor ResourceTagProperties = "color"
)

var AllResourceTagProperties = []ResourceTagProperties{
	TagPropertiesColor,
}

func (p ResourceTagProperties) TSName() string {
	switch p {
	case TagPropertiesColor:
		return "color"
	default:
		return "unknown"
	}
}

// CommonResource defines the minimum resource definition.
type CommonResource struct {
	metav1.TypeMeta `json:",inline"`
	Metadata        metav1.ObjectMeta `json:"metadata" protobuf:"bytes,1,opt,name=metadata"`
	RorMeta         ResourceRorMeta   `json:"rormeta"`
}

// ResourceRorMeta represents the metadata stored by ror
type ResourceRorMeta struct {
	Version      string                                     `json:"version,omitempty"`
	LastReported string                                     `json:"lastReported,omitempty"`
	Internal     bool                                       `json:"internal,omitempty"`
	Hash         string                                     `json:"hash,omitempty"`
	Ownerref     rorresourceowner.RorResourceOwnerReference `json:"ownerref"`
	Action       ResourceAction                             `json:"action,omitempty"`
	Tags         []ResourceTag                              `json:"tags,omitempty"`
}

// NewResourceRorMeta builds a ResourceRorMeta with an initialized, empty tag
// slice and the given action. A nil ownerref is allowed and leaves a zero
// owner reference.
func NewResourceRorMeta(ownerref *rorresourceowner.RorResourceOwnerReference, action ResourceAction) *ResourceRorMeta {
	meta := &ResourceRorMeta{
		Tags:   make([]ResourceTag, 0),
		Action: action,
	}
	if ownerref != nil {
		meta.Ownerref = *ownerref
	}
	return meta
}

type ResourceTag struct {
	Properties map[ResourceTagProperties]string `json:"properties" ts_type:"{ [key: string]: string }"`
	Key        string                           `json:"key"`
	Value      string                           `json:"value"`
}

func (t ResourceRorMeta) GetTagValueByKey(key string) (string, bool) {
	for _, tag := range t.Tags {
		if tag.Key == key {
			return tag.Value, true
		}
	}
	return "", false
}

func (t ResourceRorMeta) GetTagByKey(key string) (ResourceTag, bool) {
	for _, tag := range t.Tags {
		if tag.Key == key {
			return tag, true
		}
	}
	return ResourceTag{}, false
}

// The RorResourceOwnerReference or ownereref references the owner og a resource.
// Its used to chek acl and select resources for valid Scopes.
type RorResourceOwnerReference struct {
	Scope   aclscope.Scope   `json:"scope"`   // cluster, workspace,...
	Subject aclscope.Subject `json:"subject"` // ror id eg clusterId or workspaceName
}

// Validate validates the ResourceOwnerReference
func (r *RorResourceOwnerReference) Validate() (bool, error) {
	if r.Scope == "" {
		return false, ErrInvalidScope
	}
	if r.Subject == "" {
		return false, ErrInvalidSubject
	}
	if !r.Scope.IsValid() {
		return false, ErrInvalidScope
	}
	if !r.Subject.HasValidScope(r.Scope) {
		return false, ErrInvalidScope
	}
	return true, nil
}

func (r RorResourceOwnerReference) String() string {
	return string(r.Scope) + ":" + string(r.Subject)
}

func (r RorResourceOwnerReference) GetQueryParams() map[string]string {
	response := make(map[string]string)
	response["ownerScope"] = string(r.Scope)
	response["ownerSubject"] = string(r.Subject)
	return response
}

// GetName returns the name of the resource
func (r *CommonResource) GetName() string {
	return r.Metadata.Name
}

// GetUID returns the UID of the resource
func (r CommonResource) GetUID() string {
	return string(r.Metadata.UID)
}

// GetKind returns the kind of the resource
func (r CommonResource) GetKind() string {
	return r.TypeMeta.Kind
}

// GetAPIVersion returns the API version of the resource
func (r CommonResource) GetAPIVersion() string {
	return r.TypeMeta.APIVersion
}

// GetMetadata returns the metadata of the resource
func (r CommonResource) GetMetadata() metav1.ObjectMeta {
	return r.Metadata
}

// GetRorMeta returns the RorMeta of the resource
func (r CommonResource) GetRorMeta() ResourceRorMeta {
	return r.RorMeta
}

// SetMetadata sets the metadata of the resource
func (r *CommonResource) SetMetadata(meta metav1.ObjectMeta) {
	r.Metadata = meta
}

// SetRorMeta sets the RorMeta of the resource
func (r *CommonResource) SetRorMeta(meta ResourceRorMeta) error {
	r.RorMeta = meta
	return nil
}
