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

package cephfs

import (
	"errors"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

func TestResolveCreateVolumeSourceSecrets(t *testing.T) {
	oldSnapshotResolver := resolveControllerCredentialsForSnapshot
	oldVolumeResolver := resolveControllerCredentialsForVolume
	t.Cleanup(func() {
		resolveControllerCredentialsForSnapshot = oldSnapshotResolver
		resolveControllerCredentialsForVolume = oldVolumeResolver
	})

	tests := []struct {
		name                string
		req                 *csi.CreateVolumeRequest
		snapshotSecrets     map[string]string
		snapshotErr         error
		volumeSecrets       map[string]string
		volumeErr           error
		want                map[string]string
		wantErr             bool
		wantSnapshotLookups int
		wantVolumeLookups   int
	}{
		{
			name: "snapshot source resolves secrets",
			req: &csi.CreateVolumeRequest{
				Secrets: map[string]string{"request": "secret"},
				VolumeContentSource: &csi.VolumeContentSource{
					Type: &csi.VolumeContentSource_Snapshot{
						Snapshot: &csi.VolumeContentSource_SnapshotSource{SnapshotId: "snap-1"},
					},
				},
			},
			snapshotSecrets:     map[string]string{"snapshot": "secret"},
			want:                map[string]string{"snapshot": "secret"},
			wantSnapshotLookups: 1,
		},
		{
			name: "volume source resolves secrets",
			req: &csi.CreateVolumeRequest{
				Secrets: map[string]string{"request": "secret"},
				VolumeContentSource: &csi.VolumeContentSource{
					Type: &csi.VolumeContentSource_Volume{
						Volume: &csi.VolumeContentSource_VolumeSource{VolumeId: "vol-1"},
					},
				},
			},
			volumeSecrets:     map[string]string{"volume": "secret"},
			want:              map[string]string{"volume": "secret"},
			wantVolumeLookups: 1,
		},
		{
			name: "volume resolver error is returned",
			req: &csi.CreateVolumeRequest{
				VolumeContentSource: &csi.VolumeContentSource{
					Type: &csi.VolumeContentSource_Volume{
						Volume: &csi.VolumeContentSource_VolumeSource{VolumeId: "vol-err"},
					},
				},
			},
			volumeErr:         errors.New("volume lookup failed"),
			wantErr:           true,
			wantVolumeLookups: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshotLookups := 0
			volumeLookups := 0
			resolveControllerCredentialsForSnapshot = func(snapshotID string) (map[string]string, error) {
				snapshotLookups++
				return tt.snapshotSecrets, tt.snapshotErr
			}
			resolveControllerCredentialsForVolume = func(volumeID string) (map[string]string, error) {
				volumeLookups++
				return tt.volumeSecrets, tt.volumeErr
			}

			got, err := resolveCreateVolumeSourceSecrets(tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveCreateVolumeSourceSecrets() error = %v, wantErr %v", err, tt.wantErr)
			}
			if snapshotLookups != tt.wantSnapshotLookups {
				t.Fatalf("snapshot resolver calls = %d, want %d", snapshotLookups, tt.wantSnapshotLookups)
			}
			if volumeLookups != tt.wantVolumeLookups {
				t.Fatalf("volume resolver calls = %d, want %d", volumeLookups, tt.wantVolumeLookups)
			}
			if !tt.wantErr && !mapsEqual(got, tt.want) {
				t.Fatalf("resolveCreateVolumeSourceSecrets() = %v, want %v", got, tt.want)
			}
		})
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}

	return true
}
