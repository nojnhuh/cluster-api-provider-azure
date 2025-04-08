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
func (w *AzureASOClusterWebhook) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &infrav1alphaexp.AzureASOCluster{}).
		WithValidator(w).
		Complete()
}

// +kubebuilder:webhook:verbs=create;update,path=/validate-infrastructure-cluster-x-k8s-io-v1alpha1-azureasocluster,mutating=false,failurePolicy=fail,groups=infrastructure.cluster.x-k8s.io,resources=azureasoclusters,versions=v1alpha1,name=validation.azureasocluster.infrastructure.cluster.x-k8s.io,sideEffects=None,admissionReviewVersions=v1;v1beta1

// AzureASOClusterWebhook implements a validating and defaulting webhook for AzureASOCluster.
type AzureASOClusterWebhook struct{}

// ValidateCreate implements webhook.Validator so a webhook will be registered for the type.
func (*AzureASOClusterWebhook) ValidateCreate(_ context.Context, asoCluster *infrav1alphaexp.AzureASOCluster) (admission.Warnings, error) {
	var allErrs field.ErrorList

	if asoCluster == nil {
		return nil, nil
	}

	allErrs = append(allErrs, validateAzureASOClusterSpec(field.NewPath("spec"), asoCluster.Spec)...)

	return nil, allErrs.ToAggregate()
}

// ValidateUpdate implements webhook.Validator so a webhook will be registered for the type.
func (w *AzureASOClusterWebhook) ValidateUpdate(ctx context.Context, _, asoCluster *infrav1alphaexp.AzureASOCluster) (admission.Warnings, error) {
	return w.ValidateCreate(ctx, asoCluster)
}

// ValidateDelete implements webhook.Validator so a webhook will be registered for the type.
func (*AzureASOClusterWebhook) ValidateDelete(_ context.Context, _ *infrav1alphaexp.AzureASOCluster) (admission.Warnings, error) {
	return nil, nil
}

func validateAzureASOClusterSpec(path *field.Path, spec infrav1alphaexp.AzureASOClusterSpec) field.ErrorList {
	var allErrs field.ErrorList
	allErrs = append(allErrs, validateAzureASOClusterTemplateResourceSpec(path, spec.AzureASOClusterTemplateResourceSpec)...)
	return allErrs
}
