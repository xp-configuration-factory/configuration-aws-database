package main

import (
	"github.com/crossplane/function-sdk-go/errors"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// input is everything a run needs, read once from the request and never
// changed. The resources depend on nothing but the XR.
type input struct {
	*parameters

	name string // the XR's
}

func newInput(req *fnv1.RunFunctionRequest) (*input, error) {
	oxr, err := request.GetObservedCompositeResource(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composite resource")
	}
	var xr platformawsv1alpha1.SQLInstance
	if err := convertViaJSON(&xr, oxr.Resource); err != nil {
		return nil, errors.Wrap(err, "cannot convert composite resource")
	}
	p, err := parseParameters(&xr)
	if err != nil {
		return nil, err
	}
	return &input{parameters: p, name: oxr.Resource.GetName()}, nil
}
