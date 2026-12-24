package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	rdsv1beta1 "dev.upbound.io/models/io/upbound/m/aws/rds/v1beta1"
)

// instance is the RDS database instance.
type instance struct{ noValidate }

func (instance) Build(in *input) (built, error) {
	// The provider's model has a float here.
	var storage *float32
	if in.storageGB != nil {
		storage = ptr.To(float32(*in.storageGB))
	}
	resources, err := toComposedResources(map[resource.Name]any{
		keyInstance: &rdsv1beta1.Instance{
			APIVersion: ptr.To(rdsv1beta1.InstanceAPIVersionrdsAwsMUpboundIoV1Beta1),
			Kind:       ptr.To(rdsv1beta1.InstanceKindInstance),
			Spec: &rdsv1beta1.InstanceSpec{
				ManagementPolicies: policies[rdsv1beta1.InstanceSpecManagementPoliciesItem](in.parameters),
				ProviderConfigRef:  providerConfigRef[rdsv1beta1.InstanceSpecProviderConfigRef](in.parameters),
				ForProvider: &rdsv1beta1.InstanceSpecForProvider{
					Region:                    ptr.To(in.region),
					Engine:                    in.engine,
					EngineVersion:             in.engineVersion,
					InstanceClass:             ptr.To("db.t3.micro"),
					AllocatedStorage:          storage,
					DBName:                    ptr.To("upbound"),
					Username:                  ptr.To("masteruser"),
					AutoGeneratePassword:      in.autoGeneratePassword,
					PubliclyAccessible:        ptr.To(false),
					SkipFinalSnapshot:         ptr.To(true),
					DBSubnetGroupNameSelector: &rdsv1beta1.InstanceSpecForProviderDBSubnetGroupNameSelector{MatchControllerRef: ptr.To(true)},
					PasswordSecretRef: &rdsv1beta1.InstanceSpecForProviderPasswordSecretRef{
						Name: ptr.To(in.passwordSecretName),
						Key:  ptr.To(in.passwordSecretKey),
					},
					VpcSecurityGroupIDSelector: &rdsv1beta1.InstanceSpecForProviderVpcSecurityGroupIDSelector{MatchLabels: in.networkLabels()},
				},
				// This Secret is the supported way to consume a SQLInstance's
				// credentials, and its name is part of this configuration's
				// interface: "<SQLInstance name>-sql", in the SQLInstance's own
				// namespace. It carries endpoint, address, host, username, port and
				// password. Renaming it is a breaking change for consumers.
				WriteConnectionSecretToRef: &rdsv1beta1.InstanceSpecWriteConnectionSecretToRef{
					Name: ptr.To(in.name + "-sql"),
				},
			},
		},
	})
	return built{resources: resources}, err
}
