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

package webhooks

import (
	"testing"

	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	"k8s.io/apimachinery/pkg/util/validation/field"

	infrav1alphaexp "sigs.k8s.io/cluster-api-provider-azure/exp/api/v1alpha1"
)

func TestAzureASOMachineTemplateWebhookValidateCreate(t *testing.T) {
	tests := []struct {
		name               string
		asoMachineTemplate *infrav1alphaexp.AzureASOMachineTemplate
		matchErrs          types.GomegaMatcher
	}{
		{
			name:               "empty",
			asoMachineTemplate: &infrav1alphaexp.AzureASOMachineTemplate{},
			matchErrs:          Not(HaveOccurred()),
		},
		{
			name: "missing JSON patch fields",
			asoMachineTemplate: &infrav1alphaexp.AzureASOMachineTemplate{
				Spec: infrav1alphaexp.AzureASOMachineTemplateSpec{
					Template: infrav1alphaexp.AzureASOMachineTemplateResource{
						Spec: infrav1alphaexp.AzureASOMachineTemplateResourceSpec{
							Patches: []infrav1alphaexp.ResourcesPatch{
								{
									JSONPatches: []infrav1alphaexp.JSONPatch{
										{Op: infrav1alphaexp.JSONPatchOpCopy, Path: "/", From: "/"},
										{Op: infrav1alphaexp.JSONPatchOpCopy, Path: "/"},
									},
								},
							},
						},
					},
				},
			},
			matchErrs: ConsistOf(
				MatchError(field.Required(field.NewPath("spec", "template", "spec", "patches").Index(0).Child("jsonPatches").Index(1).Child("from"), "required for \"copy\" operations")),
			),
		},
		{
			name: "valid providerIDSource",
			asoMachineTemplate: &infrav1alphaexp.AzureASOMachineTemplate{
				Spec: infrav1alphaexp.AzureASOMachineTemplateSpec{
					Template: infrav1alphaexp.AzureASOMachineTemplateResource{
						Spec: infrav1alphaexp.AzureASOMachineTemplateResourceSpec{
							ProviderIDSource: &infrav1alphaexp.StringSource{
								ConfigMap: &infrav1alphaexp.ConfigMapReference{
									Name: infrav1alphaexp.StringValue{
										Value: new("provider-id-configmap"),
									},
									Key: infrav1alphaexp.StringValue{
										Value: new("provider-id"),
									},
								},
							},
						},
					},
				},
			},
			matchErrs: Not(HaveOccurred()),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			g := NewGomegaWithT(t)
			a := &AzureASOMachineTemplateWebhook{}

			if test.matchErrs == nil {
				test.matchErrs = BeEmpty()
			}

			actualWarnings, actualErrs := a.ValidateCreate(ctx, test.asoMachineTemplate)
			g.Expect(actualWarnings).To(BeEmpty())
			g.Expect(actualErrs).To(test.matchErrs)
		})
	}
}
