package main

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

func mustResource(t *testing.T, v any) *fnv1.Resource {
	t.Helper()
	bs, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}
}

func xr(t *testing.T, spec map[string]any) *fnv1.Resource {
	t.Helper()
	return mustResource(t, map[string]any{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "SQLInstance",
		"metadata":   map[string]any{"name": "orders", "namespace": "team-a"},
		"spec":       spec,
	})
}

// required are the parameters the API requires.
func required() map[string]any {
	return map[string]any{
		"region":            "eu-central-1",
		"engine":            "mariadb",
		"engineVersion":     "10.11.14",
		"storageGB":         42,
		"networkRef":        map[string]any{"id": "shared-network"},
		"passwordSecretRef": map[string]any{"name": "orders-credentials", "key": "master"},
	}
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func fatals(rsp *fnv1.RunFunctionResponse) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		if r.GetSeverity() == fnv1.Severity_SEVERITY_FATAL {
			msgs = append(msgs, r.GetMessage())
		}
	}
	return msgs
}

// wantResources are the complete resources of an XR with only the required
// parameters.
func wantResources() map[string]map[string]any {
	labels := func() map[string]any {
		return map[string]any{"matchLabels": map[string]any{"networks.aws.platform.upbound.io/network-id": "shared-network"}}
	}
	return map[string]map[string]any{
		"compositeSQLInstanceDbSubnetGroup": {
			"apiVersion": "rds.aws.m.upbound.io/v1beta1",
			"kind":       "SubnetGroup",
			"spec": map[string]any{
				"managementPolicies": []any{"*"},
				"forProvider": map[string]any{
					"region":           "eu-central-1",
					"description":      "An excellent formation of subnetworks.",
					"subnetIdSelector": labels(),
				},
			},
		},
		"RDSInstanceSmall": {
			"apiVersion": "rds.aws.m.upbound.io/v1beta1",
			"kind":       "Instance",
			"spec": map[string]any{
				"managementPolicies": []any{"*"},
				"forProvider": map[string]any{
					"region":                     "eu-central-1",
					"engine":                     "mariadb",
					"engineVersion":              "10.11.14",
					"instanceClass":              "db.t3.micro",
					"allocatedStorage":           float64(42),
					"dbName":                     "upbound",
					"username":                   "masteruser",
					"publiclyAccessible":         false,
					"skipFinalSnapshot":          true,
					"dbSubnetGroupNameSelector":  map[string]any{"matchControllerRef": true},
					"vpcSecurityGroupIdSelector": labels(),
					"passwordSecretRef":          map[string]any{"name": "orders-credentials", "key": "master"},
				},
				"writeConnectionSecretToRef": map[string]any{"name": "orders-sql"},
			},
		},
	}
}

func TestResources(t *testing.T) {
	// An edit changes the instance's forProvider, or the spec of both resources.
	type edit func(forProvider map[string]any, both []map[string]any)
	cases := map[string]struct {
		parameters map[string]any
		want       edit
	}{
		"OnlyRequired": {nil, func(map[string]any, []map[string]any) {}},
		"ProviderConfig": {
			map[string]any{"providerConfigName": "other"},
			func(_ map[string]any, both []map[string]any) {
				for _, spec := range both {
					spec["providerConfigRef"] = map[string]any{"kind": "ProviderConfig", "name": "other"}
				}
			},
		},
		"ManagementPolicies": {
			map[string]any{"managementPolicies": []any{"Create", "Observe"}},
			func(_ map[string]any, both []map[string]any) {
				for _, spec := range both {
					spec["managementPolicies"] = []any{"Create", "Observe"}
				}
			},
		},
		"EmptyProviderConfigAndPolicies": {
			map[string]any{"providerConfigName": "", "managementPolicies": []any{}},
			func(map[string]any, []map[string]any) {},
		},
		"GeneratePassword": {
			map[string]any{"autoGeneratePassword": true},
			func(fp map[string]any, _ []map[string]any) { fp["autoGeneratePassword"] = true },
		},
		"DoNotGeneratePassword": {
			map[string]any{"autoGeneratePassword": false},
			func(fp map[string]any, _ []map[string]any) { fp["autoGeneratePassword"] = false },
		},
		"ZeroValues": {
			map[string]any{"engineVersion": "", "storageGB": 0, "passwordSecretRef": map[string]any{"name": "", "key": ""}},
			func(fp map[string]any, _ []map[string]any) {
				fp["engineVersion"] = ""
				fp["allocatedStorage"] = float64(0)
				fp["passwordSecretRef"] = map[string]any{"name": "", "key": ""}
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			parameters := required()
			maps.Copy(parameters, tc.parameters)
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, map[string]any{"parameters": parameters})}})
			if r := rsp.GetResults(); len(r) != 0 {
				t.Fatalf("results: want none, got %v", r)
			}

			want := wantResources()
			instance := want["RDSInstanceSmall"]["spec"].(map[string]any)
			subnetGroup := want["compositeSQLInstanceDbSubnetGroup"]["spec"].(map[string]any)
			tc.want(instance["forProvider"].(map[string]any), []map[string]any{instance, subnetGroup})

			got := map[string]map[string]any{}
			for n, r := range rsp.GetDesired().GetResources() {
				got[n] = r.GetResource().AsMap()
				if r.GetReady() != fnv1.Ready_READY_UNSPECIFIED {
					t.Errorf("%s: readiness is set, want it left to a later step", n)
				}
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
			if s := rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]; s != nil {
				t.Errorf("status: want none, got %v", s)
			}
		})
	}
}

// The API server never lets such an XR through. If one arrives, nothing is
// composed from it, and what earlier steps desire stays as it was.
func TestMissingParameters(t *testing.T) {
	without := func(path ...string) map[string]any {
		p := required()
		at := p
		for _, k := range path[:len(path)-1] {
			at = at[k].(map[string]any)
		}
		delete(at, path[len(path)-1])
		return map[string]any{"parameters": p}
	}
	cases := map[string]struct {
		spec map[string]any
		want string
	}{
		"Parameters": {map[string]any{}, "required but not set: spec.parameters"},
		"Everything": {
			map[string]any{"parameters": map[string]any{}},
			"required but not set: spec.parameters.region, spec.parameters.networkRef.id, spec.parameters.passwordSecretRef.name, spec.parameters.passwordSecretRef.key",
		},
		"Region":       {without("region"), "required but not set: spec.parameters.region"},
		"NetworkID":    {without("networkRef", "id"), "required but not set: spec.parameters.networkRef.id"},
		"PasswordName": {without("passwordSecretRef", "name"), "required but not set: spec.parameters.passwordSecretRef.name"},
		"PasswordKey":  {without("passwordSecretRef", "key"), "required but not set: spec.parameters.passwordSecretRef.key"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			earlier := &fnv1.State{Resources: map[string]*fnv1.Resource{
				"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"}),
			}}
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, tc.spec)}, Desired: earlier})
			if diff := cmp.Diff([]string{tc.want}, fatals(rsp)); diff != "" {
				t.Errorf("fatal results (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(earlier, rsp.GetDesired(), protocmp.Transform()); diff != "" {
				t.Errorf("desired state (-want +got):\n%s", diff)
			}
		})
	}
}

// What earlier pipeline steps desire is added to, never replaced.
func TestEarlierStepsAreKept(t *testing.T) {
	rsp := run(t, &fnv1.RunFunctionRequest{
		Observed: &fnv1.State{Composite: xr(t, map[string]any{"parameters": required()})},
		Desired: &fnv1.State{
			Composite: mustResource(t, map[string]any{"status": map[string]any{"earlier": "kept"}}),
			Resources: map[string]*fnv1.Resource{"earlier": mustResource(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"})},
		},
	})
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	for _, n := range []string{"earlier", "RDSInstanceSmall", "compositeSQLInstanceDbSubnetGroup"} {
		if _, ok := rsp.GetDesired().GetResources()[n]; !ok {
			t.Errorf("%s isn't desired", n)
		}
	}
	want := map[string]any{"earlier": "kept"}
	if diff := cmp.Diff(want, rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]); diff != "" {
		t.Errorf("status (-want +got):\n%s", diff)
	}
}

func TestSameResourceTwiceIsAnError(t *testing.T) {
	in := &input{parameters: &parameters{managementPolicies: []string{"*"}}}
	_, err := compose(in, []component{instance{}, instance{}}, nil)
	want := "more than one component builds the resource RDSInstanceSmall"
	if err == nil || err.Error() != want {
		t.Errorf("error: want %q, got %v", want, err)
	}
}
