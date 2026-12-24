package main

import (
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// networkIDLabel selects the subnets and the security group of the Network with
// the same id.
const networkIDLabel = "networks.aws.platform.upbound.io/network-id"

// parameters are the XR's spec.parameters, validated and defaulted. A pointer
// is passed on as it is: nil leaves the field out, an empty value is set.
type parameters struct {
	region             string
	networkID          string
	providerConfigName string // empty: no reference, the provider's default
	managementPolicies []string

	engine               *string
	engineVersion        *string
	storageGB            *int
	passwordSecretName   string
	passwordSecretKey    string
	autoGeneratePassword *bool
}

func parseParameters(xr *platformawsv1alpha1.SQLInstance) (*parameters, error) {
	if xr.Spec == nil || xr.Spec.Parameters == nil {
		return nil, errors.New("required but not set: spec.parameters")
	}
	in := xr.Spec.Parameters
	network := ptr.Deref(in.NetworkRef, platformawsv1alpha1.SQLInstanceSpecParametersNetworkRef{})
	password := ptr.Deref(in.PasswordSecretRef, platformawsv1alpha1.SQLInstanceSpecParametersPasswordSecretRef{})

	var missing []string
	if in.Region == nil {
		missing = append(missing, "spec.parameters.region")
	}
	if network.ID == nil {
		missing = append(missing, "spec.parameters.networkRef.id")
	}
	if password.Name == nil {
		missing = append(missing, "spec.parameters.passwordSecretRef.name")
	}
	if password.Key == nil {
		missing = append(missing, "spec.parameters.passwordSecretRef.key")
	}
	if len(missing) > 0 {
		return nil, errors.Errorf("required but not set: %s", strings.Join(missing, ", "))
	}

	p := &parameters{
		region:               *in.Region,
		networkID:            *network.ID,
		providerConfigName:   ptr.Deref(in.ProviderConfigName, ""),
		engineVersion:        in.EngineVersion,
		storageGB:            in.StorageGB,
		passwordSecretName:   *password.Name,
		passwordSecretKey:    *password.Key,
		autoGeneratePassword: in.AutoGeneratePassword,
	}
	if in.Engine != nil {
		p.engine = ptr.To(string(*in.Engine))
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	return p, nil
}

func (p *parameters) networkLabels() *map[string]string {
	return &map[string]string{networkIDLabel: p.networkID}
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}

// providerConfigRef refers to the XR's ProviderConfig, in the type of the model
// it is used in.
func providerConfigRef[T ~struct {
	Kind *string `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
}](p *parameters) *T {
	if p.providerConfigName == "" {
		return nil
	}
	return &T{Kind: ptr.To("ProviderConfig"), Name: ptr.To(p.providerConfigName)}
}
