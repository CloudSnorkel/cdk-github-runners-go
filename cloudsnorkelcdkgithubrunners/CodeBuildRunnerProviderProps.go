package cloudsnorkelcdkgithubrunners

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscodebuild"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
)

type CodeBuildRunnerProviderProps struct {
	// Add default labels based on OS and architecture of the runner.
	//
	// This will tell GitHub Runner to add default labels like `self-hosted`, `linux`, `x64`, and `arm64`.
	// Default: true.
	//
	DefaultLabels *bool `field:"optional" json:"defaultLabels" yaml:"defaultLabels"`
	// The number of days log events are kept in CloudWatch Logs.
	//
	// When updating
	// this property, unsetting it doesn't remove the log retention policy. To
	// remove the retention policy, set the value to `INFINITE`.
	// Default: logs.RetentionDays.ONE_MONTH
	//
	LogRetention awslogs.RetentionDays `field:"optional" json:"logRetention" yaml:"logRetention"`
	// The type of compute to use for this build. See the {@link ComputeType} enum for the possible values.
	//
	// The compute type determines CPU, memory, and disk space:
	// - SMALL: 2 vCPU, 3 GB RAM, 64 GB disk
	// - MEDIUM: 4 vCPU, 7 GB RAM, 128 GB disk
	// - LARGE: 8 vCPU, 15 GB RAM, 128 GB disk
	// - X2_LARGE: 72 vCPU, 145 GB RAM, 256 GB disk (Linux) or 824 GB disk (Windows)
	//
	// Use a larger compute type when you need more disk space for building larger Docker images.
	//
	// For more details, see https://docs.aws.amazon.com/codebuild/latest/userguide/build-env-ref-compute-types.html#environment.types
	// Default: {@link ComputeType#SMALL }.
	//
	ComputeType awscodebuild.ComputeType `field:"optional" json:"computeType" yaml:"computeType"`
	// Support building and running Docker images by enabling Docker-in-Docker (dind) and the required CodeBuild privileged mode.
	//
	// Disabling this can
	// speed up provisioning of CodeBuild runners. If you don't intend on running or building Docker images, disable this for faster start-up times.
	// Default: true.
	//
	DockerInDocker *bool `field:"optional" json:"dockerInDocker" yaml:"dockerInDocker"`
	// Use GPU compute for builds.
	//
	// When enabled, the default compute type is BUILD_GENERAL1_SMALL (4 vCPU, 16 GB RAM, 1 NVIDIA A10G GPU).
	//
	// You can override the compute type using the `computeType` property (for example, to use BUILD_GENERAL1_LARGE for more resources),
	// subject to the supported GPU compute types.
	//
	// When using GPU compute, ensure your runner image includes any required GPU libraries (for example, CUDA)
	// either by using a base image that has them preinstalled (such as an appropriate nvidia/cuda image) or by
	// adding image components that install them. The default image builder does not automatically switch to a
	// CUDA-enabled base image when GPU is enabled.
	//
	// GPU compute is only available for Linux x64 images. Not supported on Windows or ARM.
	// Default: false.
	//
	Gpu *bool `field:"optional" json:"gpu" yaml:"gpu"`
	// GitHub Actions runner group name.
	//
	// If specified, the runner will be registered with this group name. Setting a runner group can help managing access to self-hosted runners. It
	// requires a paid GitHub account and organization level runner registration.
	//
	// The group must exist or the runner will not start.
	//
	// Users will still be able to trigger this runner with the correct labels. But the runner will only be able to run jobs from repos allowed to use the group.
	// Default: undefined.
	//
	Group *string `field:"optional" json:"group" yaml:"group"`
	// Runner image builder used to build Docker images containing GitHub Runner and all requirements.
	//
	// The image builder must contain the {@link RunnerImageComponent.docker} component unless `dockerInDocker` is set to false.
	//
	// The image builder determines the OS and architecture of the runner.
	// Default: CodeBuildRunnerProvider.imageBuilder()
	//
	ImageBuilder IRunnerImageBuilder `field:"optional" json:"imageBuilder" yaml:"imageBuilder"`
	// GitHub Actions labels used for this provider.
	//
	// These labels are used to identify which provider should spawn a new on-demand runner. Every job sends a webhook with the labels it's looking for
	// based on runs-on. We match the labels from the webhook with the labels specified here. If all the labels specified here are present in the
	// job's labels, this provider will be chosen and spawn a new runner.
	// Default: ['codebuild'].
	//
	Labels *[]*string `field:"optional" json:"labels" yaml:"labels"`
	// Security groups to assign to this instance.
	// Default: a new security group, if {@link CodeBuildRunnerProviderProps.vpc } is used
	//
	SecurityGroups *[]awsec2.ISecurityGroup `field:"optional" json:"securityGroups" yaml:"securityGroups"`
	// Where to place the network interfaces within the VPC.
	// Default: no subnet.
	//
	SubnetSelection *awsec2.SubnetSelection `field:"optional" json:"subnetSelection" yaml:"subnetSelection"`
	// The number of minutes after which AWS CodeBuild stops the build if it's not complete.
	//
	// For valid values, see the timeoutInMinutes field in the AWS
	// CodeBuild User Guide.
	// Default: Duration.hours(1)
	//
	Timeout awscdk.Duration `field:"optional" json:"timeout" yaml:"timeout"`
	// VPC to launch the runners in.
	//
	// Runners need access to GitHub, CloudWatch Logs and ECR (with S3 for image layers). CodeBuild never gives them a public IP, so that's usually
	// through a NAT gateway, or VPC endpoints for the AWS services. The deployment launches a small instance in each subnet to check this, and fails if anything can't be reached.
	// Default: no VPC.
	//
	Vpc awsec2.IVpc `field:"optional" json:"vpc" yaml:"vpc"`
}

