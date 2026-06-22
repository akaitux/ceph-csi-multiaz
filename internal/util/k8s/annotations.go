/*
Copyright 2026 The CephCSI Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package k8s

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func buildAnnotationPatch(annotations map[string]string) ([]byte, error) {
	patch := map[string]interface{}{
		"metadata": map[string]interface{}{
			"annotations": annotations,
		},
	}
	return json.Marshal(patch)
}

// AddAnnotationsToVolumeSnapshotContent merges annotations into the named VolumeSnapshotContent.
func AddAnnotationsToVolumeSnapshotContent(name string, annotations map[string]string) error {
	if name == "" || len(annotations) == 0 {
		return nil
	}
	client, err := NewDynamicK8sClient()
	if err != nil {
		return fmt.Errorf("failed to connect to Kubernetes: %w", err)
	}
	data, err := buildAnnotationPatch(annotations)
	if err != nil {
		return fmt.Errorf("failed to marshal annotation patch: %w", err)
	}
	_, err = client.Resource(volumeSnapshotContentGVR).Patch(
		context.TODO(), name, types.MergePatchType, data, metav1.PatchOptions{})
	return err
}

// AddAnnotationsToVolumeSnapshot merges annotations into the named VolumeSnapshot.
func AddAnnotationsToVolumeSnapshot(namespace, name string, annotations map[string]string) error {
	if namespace == "" || name == "" || len(annotations) == 0 {
		return nil
	}
	client, err := NewDynamicK8sClient()
	if err != nil {
		return fmt.Errorf("failed to connect to Kubernetes: %w", err)
	}
	data, err := buildAnnotationPatch(annotations)
	if err != nil {
		return fmt.Errorf("failed to marshal annotation patch: %w", err)
	}
	_, err = client.Resource(volumeSnapshotGVR).Namespace(namespace).Patch(
		context.TODO(), name, types.MergePatchType, data, metav1.PatchOptions{})
	return err
}
