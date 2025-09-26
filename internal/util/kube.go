package util

import (
	corev1 "k8s.io/api/core/v1"
)

func UpperBoundedResourceList(resources corev1.ResourceRequirements) *corev1.ResourceList {
	rl := corev1.ResourceList{}

	if !resources.Limits.Cpu().IsZero() {
		rl[corev1.ResourceCPU] = *resources.Limits.Cpu()
	} else {
		rl[corev1.ResourceCPU] = *resources.Requests.Cpu()
	}

	if !resources.Limits.Memory().IsZero() {
		rl[corev1.ResourceMemory] = *resources.Limits.Memory()
	} else {
		rl[corev1.ResourceMemory] = *resources.Requests.Memory()
	}

	if !resources.Requests.Storage().IsZero() {
		rl[corev1.ResourceStorage] = *resources.Requests.Storage()
	}

	if !resources.Requests.StorageEphemeral().IsZero() {
		rl[corev1.ResourceEphemeralStorage] = *resources.Requests.StorageEphemeral()
	}

	return &rl
}
