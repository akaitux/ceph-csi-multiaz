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
	"errors"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
)

func TestGetVolumeHandleFromSnapshotHandle(t *testing.T) {
	tests := []struct {
		name           string
		items          []runtime.Object
		snapshotHandle string
		want           string
		wantErr        bool
	}{
		{
			name: "matches status snapshot handle",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "snapshot.storage.k8s.io/v1",
						"kind":       "VolumeSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "snapcontent-1",
						},
						"spec": map[string]interface{}{
							"source": map[string]interface{}{
								"volumeHandle": "vol-1",
							},
						},
						"status": map[string]interface{}{
							"snapshotHandle": "snap-1",
						},
					},
				},
			},
			snapshotHandle: "snap-1",
			want:           "vol-1",
		},
		{
			name: "matches spec snapshot handle",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "snapshot.storage.k8s.io/v1",
						"kind":       "VolumeSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "snapcontent-2",
						},
						"spec": map[string]interface{}{
							"source": map[string]interface{}{
								"snapshotHandle": "snap-2",
								"volumeHandle":   "vol-2",
							},
						},
					},
				},
			},
			snapshotHandle: "snap-2",
			want:           "vol-2",
		},
		{
			name: "missing volume handle returns error",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "snapshot.storage.k8s.io/v1",
						"kind":       "VolumeSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "snapcontent-3",
						},
						"status": map[string]interface{}{
							"snapshotHandle": "snap-3",
						},
					},
				},
			},
			snapshotHandle: "snap-3",
			wantErr:        true,
		},
		{
			name:           "snapshot content not found",
			items:          nil,
			snapshotHandle: "snap-missing",
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldFactory := newDynamicK8sClient
			t.Cleanup(func() {
				newDynamicK8sClient = oldFactory
			})

			newDynamicK8sClient = func() (dynamic.Interface, error) {
				return fakeDynamicClient{items: tt.items}, nil
			}

			got, err := GetVolumeHandleFromSnapshotHandle(tt.snapshotHandle)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetVolumeHandleFromSnapshotHandle() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("GetVolumeHandleFromSnapshotHandle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetVolumeHandleFromSnapshotHandleClientError(t *testing.T) {
	oldFactory := newDynamicK8sClient
	t.Cleanup(func() {
		newDynamicK8sClient = oldFactory
	})

	newDynamicK8sClient = func() (dynamic.Interface, error) {
		return nil, errors.New("boom")
	}

	_, err := GetVolumeHandleFromSnapshotHandle("snap-1")
	if err == nil {
		t.Fatal("GetVolumeHandleFromSnapshotHandle() error = nil, want non-nil")
	}
}

func TestGetVolumeHandlesFromGroupSnapshotHandle(t *testing.T) {
	tests := []struct {
		name                string
		items               []runtime.Object
		groupSnapshotHandle string
		want                []string
		wantErr             bool
	}{
		{
			name: "matches status handle and spec volume handles",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "groupsnapshot.storage.k8s.io/v1beta2",
						"kind":       "VolumeGroupSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "groupcontent-1",
						},
						"spec": map[string]interface{}{
							"source": map[string]interface{}{
								"volumeHandles": []interface{}{"vol-1", "vol-2"},
							},
						},
						"status": map[string]interface{}{
							"volumeGroupSnapshotHandle": "group-1",
						},
					},
				},
			},
			groupSnapshotHandle: "group-1",
			want:                []string{"vol-1", "vol-2"},
		},
		{
			name: "matches spec group snapshot handle and status volume snapshot info list",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "groupsnapshot.storage.k8s.io/v1beta2",
						"kind":       "VolumeGroupSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "groupcontent-2",
						},
						"spec": map[string]interface{}{
							"source": map[string]interface{}{
								"groupSnapshotHandles": map[string]interface{}{
									"volumeGroupSnapshotHandle": "group-2",
								},
							},
						},
						"status": map[string]interface{}{
							"volumeSnapshotInfoList": []interface{}{
								map[string]interface{}{"volumeHandle": "vol-a"},
								map[string]interface{}{"volumeHandle": "vol-b"},
							},
						},
					},
				},
			},
			groupSnapshotHandle: "group-2",
			want:                []string{"vol-a", "vol-b"},
		},
		{
			name: "falls back to volume snapshot handle pair list",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "groupsnapshot.storage.k8s.io/v1beta2",
						"kind":       "VolumeGroupSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "groupcontent-3",
						},
						"status": map[string]interface{}{
							"volumeGroupSnapshotHandle": "group-3",
							"volumeSnapshotHandlePairList": []interface{}{
								map[string]interface{}{"volumeHandle": "vol-x"},
							},
						},
					},
				},
			},
			groupSnapshotHandle: "group-3",
			want:                []string{"vol-x"},
		},
		{
			name: "missing volume handles returns error",
			items: []runtime.Object{
				&unstructured.Unstructured{
					Object: map[string]interface{}{
						"apiVersion": "groupsnapshot.storage.k8s.io/v1beta2",
						"kind":       "VolumeGroupSnapshotContent",
						"metadata": map[string]interface{}{
							"name": "groupcontent-4",
						},
						"status": map[string]interface{}{
							"volumeGroupSnapshotHandle": "group-4",
						},
					},
				},
			},
			groupSnapshotHandle: "group-4",
			wantErr:             true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldFactory := newDynamicK8sClient
			t.Cleanup(func() {
				newDynamicK8sClient = oldFactory
			})

			newDynamicK8sClient = func() (dynamic.Interface, error) {
				return fakeDynamicClient{items: tt.items}, nil
			}

			got, err := GetVolumeHandlesFromGroupSnapshotHandle(tt.groupSnapshotHandle)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetVolumeHandlesFromGroupSnapshotHandle() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !stringSlicesEqual(got, tt.want) {
				t.Fatalf("GetVolumeHandlesFromGroupSnapshotHandle() = %v, want %v", got, tt.want)
			}
		})
	}
}

type fakeDynamicClient struct {
	items []runtime.Object
}

func (f fakeDynamicClient) Resource(schema.GroupVersionResource) dynamic.NamespaceableResourceInterface {
	return fakeDynamicResource{items: f.items}
}

type fakeDynamicResource struct {
	items []runtime.Object
}

func (f fakeDynamicResource) Namespace(string) dynamic.ResourceInterface {
	return f
}

func (f fakeDynamicResource) Create(context.Context, *unstructured.Unstructured, metav1.CreateOptions, ...string) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) Update(context.Context, *unstructured.Unstructured, metav1.UpdateOptions, ...string) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) UpdateStatus(context.Context, *unstructured.Unstructured, metav1.UpdateOptions) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) Delete(context.Context, string, metav1.DeleteOptions, ...string) error {
	return errors.New("not implemented")
}

func (f fakeDynamicResource) DeleteCollection(context.Context, metav1.DeleteOptions, metav1.ListOptions) error {
	return errors.New("not implemented")
}

func (f fakeDynamicResource) Get(context.Context, string, metav1.GetOptions, ...string) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) List(context.Context, metav1.ListOptions) (*unstructured.UnstructuredList, error) {
	list := &unstructured.UnstructuredList{}
	for _, item := range f.items {
		u, ok := item.(*unstructured.Unstructured)
		if !ok {
			return nil, errors.New("unexpected object type")
		}
		list.Items = append(list.Items, *u.DeepCopy())
	}

	return list, nil
}

func (f fakeDynamicResource) Watch(context.Context, metav1.ListOptions) (watch.Interface, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) Patch(context.Context, string, types.PatchType, []byte, metav1.PatchOptions, ...string) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) Apply(context.Context, string, *unstructured.Unstructured, metav1.ApplyOptions, ...string) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func (f fakeDynamicResource) ApplyStatus(context.Context, string, *unstructured.Unstructured, metav1.ApplyOptions) (*unstructured.Unstructured, error) {
	return nil, errors.New("not implemented")
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
