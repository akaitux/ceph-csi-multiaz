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
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var volumeSnapshotContentGVR = schema.GroupVersionResource{
	Group:    "snapshot.storage.k8s.io",
	Version:  "v1",
	Resource: "volumesnapshotcontents",
}

var volumeSnapshotClassGVR = schema.GroupVersionResource{
	Group:    "snapshot.storage.k8s.io",
	Version:  "v1",
	Resource: "volumesnapshotclasses",
}

var volumeSnapshotGVR = schema.GroupVersionResource{
	Group:    "snapshot.storage.k8s.io",
	Version:  "v1",
	Resource: "volumesnapshots",
}

var volumeGroupSnapshotContentGVR = schema.GroupVersionResource{
	Group:    "groupsnapshot.storage.k8s.io",
	Version:  "v1beta2",
	Resource: "volumegroupsnapshotcontents",
}

var newDynamicK8sClient = NewDynamicK8sClient

// GetVolumeHandleFromSnapshotHandle returns the source CSI volume handle for a snapshot handle
// by resolving the corresponding VolumeSnapshotContent.
func GetVolumeHandleFromSnapshotHandle(snapshotHandle string) (string, error) {
	client, err := newDynamicK8sClient()
	if err != nil {
		return "", fmt.Errorf("failed to connect to Kubernetes: %w", err)
	}

	snapshotContents, err := client.Resource(volumeSnapshotContentGVR).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list volumesnapshotcontents: %w", err)
	}

	for i := range snapshotContents.Items {
		item := &snapshotContents.Items[i]
		if matchesSnapshotHandle(item, snapshotHandle) {
			volumeHandle, found, nestedErr := unstructured.NestedString(item.Object, "spec", "source", "volumeHandle")
			if nestedErr != nil {
				return "", fmt.Errorf("failed to read volumeHandle from volumesnapshotcontent %s: %w", item.GetName(), nestedErr)
			}
			if !found || volumeHandle == "" {
				return "", fmt.Errorf("volumesnapshotcontent %s does not contain spec.source.volumeHandle", item.GetName())
			}

			return volumeHandle, nil
		}
	}

	return "", fmt.Errorf("failed to find volumesnapshotcontent for snapshot handle %s", snapshotHandle)
}

// GetVolumeSnapshotClassParamsFromSnapshotHandle returns the parameters of the
// VolumeSnapshotClass associated with a snapshot, identified by its handle.
// Returns an empty map (not an error) when the VolumeSnapshotContent has no
// volumeSnapshotClassName or when the class has no parameters.
func GetVolumeSnapshotClassParamsFromSnapshotHandle(snapshotHandle string) (map[string]string, error) {
	client, err := newDynamicK8sClient()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Kubernetes: %w", err)
	}

	snapshotContents, err := client.Resource(volumeSnapshotContentGVR).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list volumesnapshotcontents: %w", err)
	}

	className := ""
	for i := range snapshotContents.Items {
		item := &snapshotContents.Items[i]
		if !matchesSnapshotHandle(item, snapshotHandle) {
			continue
		}
		className, _, err = unstructured.NestedString(item.Object, "spec", "volumeSnapshotClassName")
		if err != nil {
			return nil, fmt.Errorf("failed to read volumeSnapshotClassName from volumesnapshotcontent %s: %w",
				item.GetName(), err)
		}
		break
	}
	if className == "" {
		return nil, fmt.Errorf("no volumeSnapshotClass found for snapshot handle %s", snapshotHandle)
	}

	vsc, err := client.Resource(volumeSnapshotClassGVR).Get(context.TODO(), className, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get volumesnapshotclass %s: %w", className, err)
	}

	params, _, err := unstructured.NestedStringMap(vsc.Object, "parameters")
	if err != nil {
		return nil, fmt.Errorf("failed to read parameters from volumesnapshotclass %s: %w", className, err)
	}
	if params == nil {
		params = map[string]string{}
	}
	return params, nil
}

func matchesSnapshotHandle(snapshotContent *unstructured.Unstructured, snapshotHandle string) bool {
	statusHandle, _, err := unstructured.NestedString(snapshotContent.Object, "status", "snapshotHandle")
	if err == nil && statusHandle == snapshotHandle {
		return true
	}

	specHandle, _, err := unstructured.NestedString(snapshotContent.Object, "spec", "source", "snapshotHandle")
	return err == nil && specHandle == snapshotHandle
}

// GetVolumeHandlesFromGroupSnapshotHandle returns the source CSI volume handles for a group snapshot handle
// by resolving the corresponding VolumeGroupSnapshotContent.
func GetVolumeHandlesFromGroupSnapshotHandle(groupSnapshotHandle string) ([]string, error) {
	client, err := newDynamicK8sClient()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Kubernetes: %w", err)
	}

	snapshotContents, err := client.Resource(volumeGroupSnapshotContentGVR).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list volumegroupsnapshotcontents: %w", err)
	}

	for i := range snapshotContents.Items {
		item := &snapshotContents.Items[i]
		if !matchesGroupSnapshotHandle(item, groupSnapshotHandle) {
			continue
		}

		volumeHandles, handlesErr := extractVolumeHandlesFromGroupSnapshotContent(item)
		if handlesErr != nil {
			return nil, fmt.Errorf("failed to extract volume handles from volumegroupsnapshotcontent %s: %w",
				item.GetName(), handlesErr)
		}
		if len(volumeHandles) == 0 {
			return nil, fmt.Errorf("volumegroupsnapshotcontent %s does not contain source volume handles", item.GetName())
		}

		return volumeHandles, nil
	}

	return nil, fmt.Errorf("failed to find volumegroupsnapshotcontent for group snapshot handle %s", groupSnapshotHandle)
}

func matchesGroupSnapshotHandle(snapshotContent *unstructured.Unstructured, groupSnapshotHandle string) bool {
	statusHandle, _, err := unstructured.NestedString(snapshotContent.Object, "status", "volumeGroupSnapshotHandle")
	if err == nil && statusHandle == groupSnapshotHandle {
		return true
	}

	specHandle, _, err := unstructured.NestedString(
		snapshotContent.Object, "spec", "source", "groupSnapshotHandles", "volumeGroupSnapshotHandle")

	return err == nil && specHandle == groupSnapshotHandle
}

func extractVolumeHandlesFromGroupSnapshotContent(snapshotContent *unstructured.Unstructured) ([]string, error) {
	if volumeHandles, found, err := unstructured.NestedStringSlice(snapshotContent.Object, "spec", "source", "volumeHandles"); err != nil {
		return nil, err
	} else if found && len(volumeHandles) > 0 {
		return volumeHandles, nil
	}

	if volumeHandles, err := extractVolumeHandlesFromStatusList(snapshotContent.Object, "volumeSnapshotInfoList"); err != nil {
		return nil, err
	} else if len(volumeHandles) > 0 {
		return volumeHandles, nil
	}

	return extractVolumeHandlesFromStatusList(snapshotContent.Object, "volumeSnapshotHandlePairList")
}

func extractVolumeHandlesFromStatusList(obj map[string]interface{}, field string) ([]string, error) {
	items, found, err := unstructured.NestedSlice(obj, "status", field)
	if err != nil || !found {
		return nil, err
	}

	volumeHandles := make([]string, 0, len(items))
	for _, item := range items {
		entry, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("unexpected entry type in status.%s", field)
		}
		volumeHandle, found, err := unstructured.NestedString(entry, "volumeHandle")
		if err != nil {
			return nil, err
		}
		if found && volumeHandle != "" {
			volumeHandles = append(volumeHandles, volumeHandle)
		}
	}

	return volumeHandles, nil
}
