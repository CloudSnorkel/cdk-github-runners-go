package cloudsnorkelcdkgithubrunners

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/CloudSnorkel/cdk-github-runners-go/cloudsnorkelcdkgithubrunners/jsii"

	"github.com/aws/constructs-go/constructs/v10"
)

// Deployment check that runners and management functions in a VPC can reach the AWS services they need.
//
// Every stack with such resources gets a custom resource that launches a small instance for each subnet and security group combination, with the
// same network settings, and fails the deployment with a list of anything unreachable. It catches missing VPC endpoints, routes, firewalls and DNS
// the same way runners would hit them.
//
// The scope can be an app, a stage, a stack, or a single construct like a runner provider.
//
// ```typescript
// NetworkCheck.of(stack).skip();
// ```.
type NetworkCheck interface {
	// Skip the check for everything in this scope.
	//
	// Use it when the check fails, but you know for sure the network is actually reachable. This can be
	// useful when you have strict SCP blocking our network check instances, or when the checks take too long, and you know the network is fine.
	Skip()
}

// The jsii proxy struct for NetworkCheck
type jsiiProxy_NetworkCheck struct {
	_ byte // padding
}

// Network check settings for everything this library creates in the given scope.
func NetworkCheck_Of(scope constructs.IConstruct) NetworkCheck {
	_init_.Initialize()

	if err := validateNetworkCheck_OfParameters(scope); err != nil {
		panic(err)
	}
	var returns NetworkCheck

	_jsii_.StaticInvoke(
		"@cloudsnorkel/cdk-github-runners.NetworkCheck",
		"of",
		[]interface{}{scope},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetworkCheck) Skip() {
	_jsii_.InvokeVoid(
		n,
		"skip",
		nil, // no parameters
	)
}

