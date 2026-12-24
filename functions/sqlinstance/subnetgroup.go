package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	rdsv1beta1 "dev.upbound.io/models/io/upbound/m/aws/rds/v1beta1"
)

// subnetGroup places the instance in the subnets of the XR's network.
type subnetGroup struct{ noValidate }

func (subnetGroup) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keySubnetGroup: &rdsv1beta1.SubnetGroup{
			APIVersion: ptr.To(rdsv1beta1.SubnetGroupAPIVersionrdsAwsMUpboundIoV1Beta1),
			Kind:       ptr.To(rdsv1beta1.SubnetGroupKindSubnetGroup),
			Spec: &rdsv1beta1.SubnetGroupSpec{
				ManagementPolicies: policies[rdsv1beta1.SubnetGroupSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[rdsv1beta1.SubnetGroupSpecProviderConfigRef](in.parameters),
				ForProvider: &rdsv1beta1.SubnetGroupSpecForProvider{
					Region:           ptr.To(in.region),
					Description:      ptr.To("An excellent formation of subnetworks."),
					SubnetIDSelector: &rdsv1beta1.SubnetGroupSpecForProviderSubnetIDSelector{MatchLabels: in.networkLabels()},
				},
			},
		},
	})
	return built{resources: resources}, err
}
