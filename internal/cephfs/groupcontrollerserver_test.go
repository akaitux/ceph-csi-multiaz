/*
Copyright 2024 The Ceph-CSI Authors.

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

package cephfs

import (
	"context"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	csicommon "github.com/ceph/ceph-csi/internal/csi-common"
)

func TestControllerServer_validateCreateVolumeGroupSnapshotRequest(t *testing.T) {
	t.Parallel()
	cs := ControllerServer{
		DefaultControllerServer: csicommon.NewDefaultControllerServer(
			csicommon.NewCSIDriver("cephfs.csi.ceph.com", "1.0.0", "test", "default", false)),
	}

	type args struct {
		ctx context.Context
		req *csi.CreateVolumeGroupSnapshotRequest
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
		code    codes.Code
	}{
		{
			"valid CreateVolumeGroupSnapshotRequest",
			args{
				t.Context(), &csi.CreateVolumeGroupSnapshotRequest{
					Name:            "vg-snap-1",
					SourceVolumeIds: []string{"vg-1"},
					Parameters: map[string]string{
						"clusterID": "value",
						"fsName":    "value",
					},
				},
			},
			false,
			codes.OK,
		},
		{
			"empty request name in CreateVolumeGroupSnapshotRequest",
			args{
				t.Context(), &csi.CreateVolumeGroupSnapshotRequest{
					SourceVolumeIds: []string{"vg-1"},
				},
			},
			true,
			codes.InvalidArgument,
		},
		{
			"empty SourceVolumeIds in CreateVolumeGroupSnapshotRequest",
			args{
				t.Context(), &csi.CreateVolumeGroupSnapshotRequest{
					Name:            "vg-snap-1",
					SourceVolumeIds: []string{"vg-1"},
				},
			},
			true,
			codes.InvalidArgument,
		},
		{
			"empty clusterID in CreateVolumeGroupSnapshotRequest",
			args{
				t.Context(), &csi.CreateVolumeGroupSnapshotRequest{
					Name:            "vg-snap-1",
					SourceVolumeIds: []string{"vg-1"},
					Parameters:      map[string]string{"fsName": "value"},
				},
			},
			true,
			codes.InvalidArgument,
		},
		{
			"empty fsName in CreateVolumeGroupSnapshotRequest",
			args{
				t.Context(), &csi.CreateVolumeGroupSnapshotRequest{
					Name:            "vg-snap-1",
					SourceVolumeIds: []string{"vg-1"},
					Parameters:      map[string]string{"clusterID": "value"},
				},
			},
			true,
			codes.InvalidArgument,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := cs.validateCreateVolumeGroupSnapshotRequest(tt.args.ctx, tt.args.req)
			if tt.wantErr {
				c := status.Code(err)
				if c != tt.code {
					t.Errorf("ControllerServer.validateVolumeGroupSnapshotRequest() error = %v, want code %v", err, c)
				}
			}
		})
	}
}

// TestGroupSnapshotParamsAllowClusterTopologyConfigMap verifies that the
// parameter validation logic accepts clusterTopologyConfigMap as a valid
// alternative to clusterID.  We test the params directly because the outer
// validateCreateVolumeGroupSnapshotRequest fails early on the capability
// check when using a bare test driver.
func TestGroupSnapshotParamsAllowClusterTopologyConfigMap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		params  map[string]string
		wantErr bool
	}{
		{
			name:    "clusterID present — accepted",
			params:  map[string]string{"clusterID": "cluster-1", "fsName": "myfs"},
			wantErr: false,
		},
		{
			name:    "clusterTopologyConfigMap present — accepted",
			params:  map[string]string{"clusterTopologyConfigMap": "my-cm", "fsName": "myfs"},
			wantErr: false,
		},
		{
			name:    "neither clusterID nor clusterTopologyConfigMap — rejected",
			params:  map[string]string{"fsName": "myfs"},
			wantErr: true,
		},
		{
			name:    "empty clusterID without clusterTopologyConfigMap — rejected",
			params:  map[string]string{"clusterID": "", "fsName": "myfs"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateGroupSnapshotClusterParams(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateGroupSnapshotClusterParams() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
