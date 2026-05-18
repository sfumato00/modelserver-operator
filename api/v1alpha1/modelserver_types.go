/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ModelServerSpec defines the desired state of ModelServer
type ModelServerSpec struct {
    // Image is the container image to run (e.g., nginx for Phase 1)
    // +kubebuilder:validation:Required
    Image string `json:"image"`

    // Replicas is the desired number of pods
    // +kubebuilder:default=1
    // +kubebuilder:validation:Minimum=0
    Replicas int32 `json:"replicas,omitempty"`
}

// ModelServerStatus defines the observed state of ModelServer.
type ModelServerStatus struct {
    // ReadyReplicas is the count of ready pods
    ReadyReplicas int32 `json:"readyReplicas,omitempty"`

    // Conditions for standard Kubernetes condition reporting
    Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// ModelServer is the Schema for the modelservers API
type ModelServer struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of ModelServer
	// +required
	Spec ModelServerSpec `json:"spec"`

	// status defines the observed state of ModelServer
	// +optional
	Status ModelServerStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ModelServerList contains a list of ModelServer
type ModelServerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ModelServer `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ModelServer{}, &ModelServerList{})
}
