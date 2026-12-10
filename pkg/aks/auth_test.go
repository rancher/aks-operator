package aks

import (
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	aksv1 "github.com/rancher/aks-operator/pkg/apis/aks.cattle.io/v1"
)

var _ = Describe("ValidateAuthSpec", func() {
	DescribeTable("accepts only supported auth modes",
		func(authMode *string, valid bool) {
			err := ValidateAuthSpec(&aksv1.AKSClusterConfigSpec{AuthMode: authMode})
			if valid {
				Expect(err).ToNot(HaveOccurred())
			} else {
				Expect(err).To(HaveOccurred())
			}
		},
		Entry("omitted", nil, true),
		Entry("local", to.Ptr(aksv1.AuthModeLocal), true),
		Entry("Entra Kubernetes RBAC", to.Ptr(aksv1.AuthModeEntraKubernetesRBAC), true),
		Entry("Entra Azure RBAC", to.Ptr(aksv1.AuthModeEntraAzureRBAC), true),
		Entry("unknown", to.Ptr("unknown"), false),
	)
})

var _ = Describe("ValidateCreateAuthSpec", func() {
	It("requires admin groups for Entra ID with Kubernetes RBAC only when local accounts stay disabled", func() {
		spec := &aksv1.AKSClusterConfigSpec{AuthMode: to.Ptr(aksv1.AuthModeEntraKubernetesRBAC)}
		Expect(ValidateCreateAuthSpec(spec)).To(HaveOccurred())

		spec.EnableLocalAccounts = to.Ptr(true)
		Expect(ValidateCreateAuthSpec(spec)).To(Succeed())
	})
})
