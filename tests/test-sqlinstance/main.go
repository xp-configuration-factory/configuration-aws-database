// Package main generates the composition tests for SQLInstance.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	rdsv1beta1 "dev.upbound.io/models/io/upbound/m/aws/rds/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

const (
	compositionPath = "apis/sqlinstances/composition.yaml"
	xrdPath         = "apis/sqlinstances/definition.yaml"

	compositeLabel         = "crossplane.io/composite"
	resourceNameAnnotation = "crossplane.io/composition-resource-name"
	networkIDLabel         = "networks.aws.platform.upbound.io/network-id"
)

func main() {
	mariadb := database{
		name:                 "configuration-aws-database-mariadb",
		namespace:            "default",
		region:               "us-west-2",
		engine:               "mariadb",
		engineVersion:        "11.8.3",
		storageGB:            5,
		autoGeneratePassword: ptr.To(true),
		passwordSecretName:   "mariadbsecret",
		passwordSecretKey:    "password",
		networkID:            "configuration-aws-database",
		// Not in the XR: the API's default, and the function's.
		providerConfigName: "default",
		managementPolicies: []string{"*"},
	}
	postgres := database{
		name:                 "configuration-aws-database-postgres",
		namespace:            "default",
		region:               "us-west-2",
		engine:               "postgres",
		engineVersion:        "18",
		storageGB:            5,
		autoGeneratePassword: nil, // left out of the XR, so left out of the instance: not false
		passwordSecretName:   "psqlsecret",
		passwordSecretKey:    "password",
		networkID:            "configuration-aws-database",
		providerConfigName:   "default",
		managementPolicies:   []string{"*"},
	}
	// Every parameter at a value that is neither its default nor an example's, except engine: the
	// examples have both of its values. The name and the namespace differ from the examples' too.
	allParameters := database{
		name:                 "orders",
		namespace:            "team-a",
		region:               "eu-central-1",
		engine:               "mariadb",
		engineVersion:        "10.11.14",
		storageGB:            42,
		autoGeneratePassword: ptr.To(false),
		passwordSecretName:   "orders-credentials",
		passwordSecretKey:    "master",
		networkID:            "shared-network",
		providerConfigName:   "other",
		managementPolicies:   []string{"Observe"},
	}
	// Empty values the API accepts: an empty managementPolicies means the default, an empty
	// providerConfigName means no reference at all, and the others are passed on as they are.
	emptyValues := database{
		name:               "orders",
		namespace:          "team-a",
		region:             "us-west-2",
		engine:             "postgres",
		engineVersion:      "",
		storageGB:          0,
		passwordSecretName: "psqlsecret",
		passwordSecretKey:  "password",
		networkID:          "",
		providerConfigName: "",
		managementPolicies: []string{"*"},
	}

	tests := []metav1alpha1.CompositionTest{
		exampleTest("TestMariaDB", "examples/sqlinstance/mariadb-xr.yaml", mariadb),
		exampleTest("TestPostgres", "examples/sqlinstance/postgres-xr.yaml", postgres),
		inlineTest("TestAllParameters", map[string]any{
			"autoGeneratePassword": false,
			"engine":               "mariadb",
			"engineVersion":        "10.11.14",
			"managementPolicies":   []any{"Observe"},
			"networkRef":           map[string]any{"id": "shared-network"},
			"passwordSecretRef":    map[string]any{"key": "master", "name": "orders-credentials"},
			"providerConfigName":   "other",
			"region":               "eu-central-1",
			"storageGB":            42,
		}, allParameters),
		inlineTest("TestEmptyValues", map[string]any{
			"engine":             "postgres",
			"engineVersion":      "",
			"managementPolicies": []any{},
			"networkRef":         map[string]any{"id": ""},
			"passwordSecretRef":  map[string]any{"key": "password", "name": "psqlsecret"},
			"providerConfigName": "",
			"region":             "us-west-2",
			"storageGB":          0,
		}, emptyValues),
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// database is what a test expects of an SQLInstance and of the resources composed from it.
type database struct {
	name, namespace      string
	region               string
	engine               string
	engineVersion        string
	storageGB            int
	autoGeneratePassword *bool // nil: the instance doesn't have the field
	passwordSecretName   string
	passwordSecretKey    string
	networkID            string
	providerConfigName   string // empty: the resources have no providerConfigRef
	managementPolicies   []string
}

// expectations are the XR and everything it composes.
func (d database) expectations() []metav1alpha1.CompositionTestSpecAssertResourcesItem {
	return []metav1alpha1.CompositionTestSpecAssertResourcesItem{d.sqlInstance(), d.instance(), d.subnetGroup()}
}

// sqlInstance is the XR, with the API's defaults applied. The instance and the subnet group are all
// it composes: the references are counted and not listed, because Crossplane generates the names in
// them.
func (d database) sqlInstance() map[string]any {
	xr := toMap(platformawsv1alpha1.SQLInstance{
		APIVersion: ptr.To(platformawsv1alpha1.SQLInstanceAPIVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.SQLInstanceKindSQLInstance),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(d.name), Namespace: ptr.To(d.namespace)},
		Spec: &platformawsv1alpha1.SQLInstanceSpec{
			Parameters: &platformawsv1alpha1.SQLInstanceSpecParameters{
				Region:               ptr.To(d.region),
				Engine:               ptr.To(platformawsv1alpha1.SQLInstanceSpecParametersEngine(d.engine)),
				EngineVersion:        ptr.To(d.engineVersion),
				StorageGB:            ptr.To(d.storageGB),
				AutoGeneratePassword: d.autoGeneratePassword,
				PasswordSecretRef: &platformawsv1alpha1.SQLInstanceSpecParametersPasswordSecretRef{
					Name: ptr.To(d.passwordSecretName),
					Key:  ptr.To(d.passwordSecretKey),
				},
				NetworkRef:         &platformawsv1alpha1.SQLInstanceSpecParametersNetworkRef{ID: ptr.To(d.networkID)},
				ProviderConfigName: ptr.To(d.providerConfigName),
			},
		},
	})
	xr["spec"].(map[string]any)["crossplane"] = map[string]any{"(length(resourceRefs))": 2}
	return xr
}

func (d database) instance() map[string]any {
	spec := &rdsv1beta1.InstanceSpec{
		ManagementPolicies: policies[rdsv1beta1.InstanceSpecManagementPoliciesItem](d.managementPolicies),
		ForProvider: &rdsv1beta1.InstanceSpecForProvider{
			Region:                    ptr.To(d.region),
			Engine:                    ptr.To(d.engine),
			EngineVersion:             ptr.To(d.engineVersion),
			InstanceClass:             ptr.To("db.t3.micro"),
			AllocatedStorage:          ptr.To(float32(d.storageGB)),
			DBName:                    ptr.To("upbound"),
			Username:                  ptr.To("masteruser"),
			AutoGeneratePassword:      d.autoGeneratePassword,
			PubliclyAccessible:        ptr.To(false),
			SkipFinalSnapshot:         ptr.To(true),
			DBSubnetGroupNameSelector: &rdsv1beta1.InstanceSpecForProviderDBSubnetGroupNameSelector{MatchControllerRef: ptr.To(true)},
			PasswordSecretRef: &rdsv1beta1.InstanceSpecForProviderPasswordSecretRef{
				Name: ptr.To(d.passwordSecretName),
				Key:  ptr.To(d.passwordSecretKey),
			},
			VpcSecurityGroupIDSelector: &rdsv1beta1.InstanceSpecForProviderVpcSecurityGroupIDSelector{MatchLabels: d.networkLabels()},
		},
		WriteConnectionSecretToRef: &rdsv1beta1.InstanceSpecWriteConnectionSecretToRef{Name: ptr.To(d.name + "-sql")},
	}
	if d.providerConfigName != "" {
		spec.ProviderConfigRef = &rdsv1beta1.InstanceSpecProviderConfigRef{Kind: ptr.To("ProviderConfig"), Name: ptr.To(d.providerConfigName)}
	}
	want := d.composed(rdsv1beta1.Instance{
		APIVersion: ptr.To(rdsv1beta1.InstanceAPIVersionrdsAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(rdsv1beta1.InstanceKindInstance),
		Metadata:   d.composedMeta("RDSInstanceSmall"),
		Spec:       spec,
	})
	if d.autoGeneratePassword == nil {
		want["spec"].(map[string]any)["forProvider"].(map[string]any)["(autoGeneratePassword == null)"] = true
	}
	return want
}

func (d database) subnetGroup() map[string]any {
	spec := &rdsv1beta1.SubnetGroupSpec{
		ManagementPolicies: policies[rdsv1beta1.SubnetGroupSpecManagementPoliciesItem](d.managementPolicies),
		ForProvider: &rdsv1beta1.SubnetGroupSpecForProvider{
			Region:           ptr.To(d.region),
			Description:      ptr.To("An excellent formation of subnetworks."),
			SubnetIDSelector: &rdsv1beta1.SubnetGroupSpecForProviderSubnetIDSelector{MatchLabels: d.networkLabels()},
		},
	}
	if d.providerConfigName != "" {
		spec.ProviderConfigRef = &rdsv1beta1.SubnetGroupSpecProviderConfigRef{Kind: ptr.To("ProviderConfig"), Name: ptr.To(d.providerConfigName)}
	}
	return d.composed(rdsv1beta1.SubnetGroup{
		APIVersion: ptr.To(rdsv1beta1.SubnetGroupAPIVersionrdsAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(rdsv1beta1.SubnetGroupKindSubnetGroup),
		Metadata:   d.composedMeta("compositeSQLInstanceDbSubnetGroup"),
		Spec:       spec,
	})
}

func (d database) networkLabels() *map[string]string {
	return &map[string]string{networkIDLabel: d.networkID}
}

// composedMeta is the metadata of a resource composed under resourceName. Its name is Crossplane's
// to generate, so only the prefix is expected.
func (d database) composedMeta(resourceName string) *metav1.ObjectMeta {
	return &metav1.ObjectMeta{
		Annotations:  &map[string]string{resourceNameAnnotation: resourceName},
		GenerateName: ptr.To(d.name + "-"),
		Labels:       &map[string]string{compositeLabel: d.name},
		Namespace:    ptr.To(d.namespace), // Crossplane sets it, whatever the function returns
	}
}

// composed adds to a composed resource's model what must be absent from it. That takes expression
// keys, which a model can't carry, so the expectation is a map.
func (d database) composed(model any) map[string]any {
	want := toMap(model)
	// The external name is the provider's to set.
	want["metadata"].(map[string]any)[`(annotations."crossplane.io/external-name" == null)`] = true
	if d.providerConfigName == "" {
		want["spec"].(map[string]any)["(providerConfigRef == null)"] = true
	}
	return want
}

// policies converts management policies to a model's enum type.
func policies[T ~string](names []string) *[]T {
	out := make([]T, len(names))
	for i, n := range names {
		out[i] = T(n)
	}
	return &out
}

// exampleTest renders a shipped example.
func exampleTest(name, xrPath string, want database) metav1alpha1.CompositionTest {
	test := compositionTest(name, want)
	test.Spec.XrPath = ptr.To(xrPath)
	return test
}

// inlineTest renders an XR with these parameters, under the name and namespace want has.
func inlineTest(name string, parameters map[string]any, want database) metav1alpha1.CompositionTest {
	test := compositionTest(name, want)
	test.Spec.Xr = &metav1alpha1.CompositionTestSpecXr{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "SQLInstance",
		"metadata":   map[string]any{"name": want.name, "namespace": want.namespace},
		"spec":       map[string]any{"parameters": parameters},
	}
	return test
}

func compositionTest(name string, want database) metav1alpha1.CompositionTest {
	return metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(name)},
		Spec: &metav1alpha1.CompositionTestSpec{
			AssertResources: ptr.To(want.expectations()),
			CompositionPath: ptr.To(compositionPath),
			XrdPath:         ptr.To(xrdPath),
			TimeoutSeconds:  ptr.To(60),
			Validate:        ptr.To(false),
		},
	}
}

// toMap converts a model to a map through JSON, which leaves out the fields that aren't set.
func toMap(model any) map[string]any {
	var m map[string]any
	bs, err := json.Marshal(model)
	if err == nil {
		err = json.Unmarshal(bs, &m)
	}
	if err != nil {
		panic(fmt.Sprintf("converting %T: %v", model, err))
	}
	return m
}
