package aks

import (
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v9"
	aksv1 "github.com/rancher/aks-operator/pkg/apis/aks.cattle.io/v1"
)

// IsEntraAuthMode reports whether the auth mode uses managed Microsoft Entra ID integration.
func IsEntraAuthMode(authMode string) bool {
	return authMode == aksv1.AuthModeEntraKubernetesRBAC || authMode == aksv1.AuthModeEntraAzureRBAC
}

// ValidateAuthSpec checks that the auth mode is supported. It applies to create, update and import.
func ValidateAuthSpec(spec *aksv1.AKSClusterConfigSpec) error {
	switch String(spec.AuthMode) {
	case "", aksv1.AuthModeLocal, aksv1.AuthModeEntraKubernetesRBAC, aksv1.AuthModeEntraAzureRBAC:
		return nil
	default:
		return fmt.Errorf("authMode '%s' is not supported, must be one of %s, %s, %s", String(spec.AuthMode),
			aksv1.AuthModeLocal, aksv1.AuthModeEntraKubernetesRBAC, aksv1.AuthModeEntraAzureRBAC)
	}
}

// ValidateCreateAuthSpec adds the checks that only apply when a new cluster is created. Entra ID with Kubernetes
// RBAC needs admin groups when local accounts are disabled, so the service principal and administrators can reach
// the cluster. Imported clusters are not checked here, because they already exist in Azure.
func ValidateCreateAuthSpec(spec *aksv1.AKSClusterConfigSpec) error {
	if err := ValidateAuthSpec(spec); err != nil {
		return err
	}
	if String(spec.AuthMode) == aksv1.AuthModeEntraKubernetesRBAC && !entraLocalAccountsEnabled(spec) &&
		len(spec.AADAdminGroupObjectIDs) == 0 {
		return fmt.Errorf("aadAdminGroupObjectIds must be set when authMode is %s and local accounts are disabled", aksv1.AuthModeEntraKubernetesRBAC)
	}
	return nil
}

// validateUpdateAuthSpec checks an update against the cluster in Azure. Entra ID with Kubernetes RBAC needs admin groups
// while local accounts are disabled. Local accounts are disabled in Azure unless the spec sets enableLocalAccounts, so
// this is checked against the cluster state when the spec does not set it.
func validateUpdateAuthSpec(spec *aksv1.AKSClusterConfigSpec, actual armcontainerservice.ManagedCluster) error {
	if String(spec.AuthMode) != aksv1.AuthModeEntraKubernetesRBAC || len(spec.AADAdminGroupObjectIDs) > 0 {
		return nil
	}
	localAccountsDisabled := actual.Properties != nil && Bool(actual.Properties.DisableLocalAccounts)
	if spec.EnableLocalAccounts != nil {
		localAccountsDisabled = !Bool(spec.EnableLocalAccounts)
	}
	if localAccountsDisabled {
		return fmt.Errorf("aadAdminGroupObjectIds must be set when authMode is %s and local accounts are disabled", aksv1.AuthModeEntraKubernetesRBAC)
	}
	return nil
}

// entraLocalAccountsEnabled returns whether local accounts are enabled for an Entra ID auth mode. They are disabled
// unless the spec sets enableLocalAccounts to true.
func entraLocalAccountsEnabled(spec *aksv1.AKSClusterConfigSpec) bool {
	return Bool(spec.EnableLocalAccounts)
}
