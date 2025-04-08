/*
Copyright 2025 The Kubernetes Authors.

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

const (
	// AzureASOClusterKind is the kind for AzureASOCluster.
	AzureASOClusterKind = "AzureASOCluster"

	// AzureASOClusterFinalizer is the finalizer added to AzureASOClusters.
	AzureASOClusterFinalizer = "azureasocluster.infrastructure.cluster.x-k8s.io"
)

// AzureASOClusterSpec defines the desired state of AzureASOCluster.
type AzureASOClusterSpec struct {
	AzureASOClusterTemplateResourceSpec `json:",inline"`
}

// AzureASOClusterStatus defines the observed state of AzureASOCluster.
type AzureASOClusterStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=azureasoclusters,scope=Namespaced,categories=cluster-api
// +kubebuilder:storageversion

// AzureASOCluster implements the azureasocluster API.
type AzureASOCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AzureASOClusterSpec   `json:"spec,omitempty"`
	Status AzureASOClusterStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// AzureASOClusterList contains a list of AzureASOClusters.
type AzureASOClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AzureASOCluster `json:"items"`
}

func init() {
	objectTypes = append(objectTypes, &AzureASOCluster{}, &AzureASOClusterList{})
}
