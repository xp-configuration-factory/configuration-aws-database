package main

// statusOf is the XR's status by field path. A SQLInstance has none of its own:
// Crossplane sets its conditions, and what a consumer needs to connect is in
// the connection Secret.
func statusOf(*input) map[string]any { return nil }
