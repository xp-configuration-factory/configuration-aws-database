package main

import "github.com/crossplane/function-sdk-go/resource"

// The composition resource names. Renaming one deletes the live resource and
// creates another: for the instance, the database is lost without a final
// snapshot.
const (
	keySubnetGroup resource.Name = "compositeSQLInstanceDbSubnetGroup"
	keyInstance    resource.Name = "RDSInstanceSmall"
)
