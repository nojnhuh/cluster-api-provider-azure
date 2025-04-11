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
	"context"

	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	infrav1alphaexp "sigs.k8s.io/cluster-api-provider-azure/exp/api/v1alpha1"
)

// SetupWebhookWithManager sets up and registers the webhook with the manager.
func (w *AzureASOMachineTemplateWebhook) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &infrav1alphaexp.AzureASOMachineTemplate{}).
		WithValidator(w).
		Complete()
}

// +kubebuilder:webhook:verbs=create,path=/validate-infrastructure-cluster-x-k8s-io-v1alpha1-azureasomachinetemplate,mutating=false,failurePolicy=fail,groups=infrastructure.cluster.x-k8s.io,resources=azureasomachinetemplates,versions=v1alpha1,name=validation.azureasomachinetemplate.infrastructure.cluster.x-k8s.io,sideEffects=None,admissionReviewVersions=v1;v1beta1

// AzureASOMachineTemplateWebhook implements a validating and defaulting webhook for AzureASOMachineTemplate.
type AzureASOMachineTemplateWebhook struct{}

// ValidateCreate implements webhook.Validator so a webhook will be registered for the type.
func (w *AzureASOMachineTemplateWebhook) ValidateCreate(_ context.Context, asoMachineTemplate *infrav1alphaexp.AzureASOMachineTemplate) (admission.Warnings, error) {
	var allErrs field.ErrorList

	if asoMachineTemplate == nil {
		return nil, nil
	}

	allErrs = append(allErrs, validateAzureASOMachineTemplateSpec(field.NewPath("spec"), asoMachineTemplate.Spec)...)

	return nil, allErrs.ToAggregate()
}

// ValidateUpdate implements webhook.Validator so a webhook will be registered for the type.
func (w *AzureASOMachineTemplateWebhook) ValidateUpdate(ctx context.Context, _, asoMachineTemplate *infrav1alphaexp.AzureASOMachineTemplate) (admission.Warnings, error) {
	return w.ValidateCreate(ctx, asoMachineTemplate)
}

// ValidateDelete implements webhook.Validator so a webhook will be registered for the type.
func (*AzureASOMachineTemplateWebhook) ValidateDelete(_ context.Context, _ *infrav1alphaexp.AzureASOMachineTemplate) (admission.Warnings, error) {
	return nil, nil
}

func validateAzureASOMachineTemplateSpec(path *field.Path, spec infrav1alphaexp.AzureASOMachineTemplateSpec) field.ErrorList {
	var allErrs field.ErrorList
	allErrs = append(allErrs, validateAzureASOMachineTemplateResource(path.Child("template"), spec.Template)...)
	return allErrs
}

func validateAzureASOMachineTemplateResource(path *field.Path, template infrav1alphaexp.AzureASOMachineTemplateResource) field.ErrorList {
	var allErrs field.ErrorList
	allErrs = append(allErrs, validateAzureASOMachineTemplateResourceSpec(path.Child("spec"), template.Spec)...)
	return allErrs
}

func validateAzureASOMachineTemplateResourceSpec(path *field.Path, spec infrav1alphaexp.AzureASOMachineTemplateResourceSpec) field.ErrorList {
	var allErrs field.ErrorList
	allErrs = append(allErrs, validateResourcesPatches(path.Child("patches"), spec.Patches)...)
	if spec.ProviderIDSource != nil {
		allErrs = append(allErrs, validateStringSource(path.Child("providerIDSource"), *spec.ProviderIDSource)...)
	}
	return allErrs
}
