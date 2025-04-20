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
	runtime "k8s.io/apimachinery/pkg/runtime"
)

// AzureASOClusterTemplateSpec defines the desired state of AzureASOClusterTemplate.
type AzureASOClusterTemplateSpec struct {
	Template AzureASOClusterTemplateResource `json:"template"`
}

// AzureASOClusterTemplateResource defines the templated resource.
type AzureASOClusterTemplateResource struct {
	Spec AzureASOClusterTemplateResourceSpec `json:"spec,omitempty"`
}

// AzureASOClusterTemplateResourceSpec defines the desired state of the templated resource.
type AzureASOClusterTemplateResourceSpec struct {
	// Resources are embedded ASO resources to be managed by this resource.
	//
	// +optional
	// +kubebuilder:validation:MaxItems:=32
	Resources []runtime.RawExtension `json:"resources,omitempty"`
}

//+kubebuilder:object:root=true

// AzureASOClusterTemplate is the Schema for the azureasoclustertemplates API.
type AzureASOClusterTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec AzureASOClusterTemplateSpec `json:"spec,omitempty"`
}

//+kubebuilder:object:root=true

// AzureASOClusterTemplateList contains a list of AzureASOClusterTemplate.
type AzureASOClusterTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AzureASOClusterTemplate `json:"items"`
}

func init() {
	objectTypes = append(objectTypes, &AzureASOClusterTemplate{}, &AzureASOClusterTemplateList{})
}
