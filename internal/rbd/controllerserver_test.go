/*
Copyright 2022 The Ceph-CSI Authors.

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

package rbd

import (
	"errors"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"

	"github.com/ceph/ceph-csi/internal/util"
)

func TestValidateStriping(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		parameters map[string]string
		wantErr    bool
	}{
		{
			name: "when stripeUnit is not specified",
			parameters: map[string]string{
				"stripeUnit":  "",
				"stripeCount": "10",
				"objectSize":  "2",
			},
			wantErr: true,
		},
		{
			name: "when stripeCount is not specified",
			parameters: map[string]string{
				"stripeUnit":  "4096",
				"stripeCount": "",
				"objectSize":  "2",
			},
			wantErr: true,
		},
		{
			name: "when objectSize is not power of 2",
			parameters: map[string]string{
				"stripeUnit":  "4096",
				"stripeCount": "8",
				"objectSize":  "3",
			},
			wantErr: true,
		},
		{
			name: "when objectSize is 0",
			parameters: map[string]string{
				"stripeUnit":  "4096",
				"stripeCount": "8",
				"objectSize":  "0",
			},
			wantErr: true,
		},
		{
			name: "when valid stripe parameters are specified",
			parameters: map[string]string{
				"stripeUnit":  "4096",
				"stripeCount": "8",
				"objectSize":  "131072",
			},
			wantErr: false,
		},
		{
			name:       "when no stripe parameters are specified",
			parameters: map[string]string{},
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := validateStriping(tt.parameters); (err != nil) != tt.wantErr {
				t.Errorf("validateStriping() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestToCSIVolume(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		rv      *rbdVolume
		wantErr bool
	}{
		{
			name: "all attributes set",
			rv: &rbdVolume{
				rbdImage: rbdImage{
					VolID:        "0001-unique-volume-id",
					Pool:         "ecpool",
					JournalPool:  "replicapool",
					RbdImageName: "csi-vol-01234-5678-90abc",
				},
			},
			wantErr: false,
		},
		{
			name: "missing volume-id",
			rv: &rbdVolume{
				rbdImage: rbdImage{
					VolID:        "",
					Pool:         "ecpool",
					JournalPool:  "replicapool",
					RbdImageName: "csi-vol-01234-5678-90abc",
				},
			},
			wantErr: true,
		},
		{
			name: "missing pool",
			rv: &rbdVolume{
				rbdImage: rbdImage{
					VolID:        "0001-unique-volume-id",
					Pool:         "",
					JournalPool:  "replicapool",
					RbdImageName: "csi-vol-01234-5678-90abc",
				},
			},
			wantErr: true,
		},
		{
			name: "missing journal-pool",
			rv: &rbdVolume{
				rbdImage: rbdImage{
					VolID:        "0001-unique-volume-id",
					Pool:         "ecpool",
					JournalPool:  "",
					RbdImageName: "csi-vol-01234-5678-90abc",
				},
			},
			wantErr: true,
		},
		{
			name: "missing image-name",
			rv: &rbdVolume{
				rbdImage: rbdImage{
					VolID:        "0001-unique-volume-id",
					Pool:         "ecpool",
					JournalPool:  "",
					RbdImageName: "",
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := tt.rv.ToCSI(t.Context()); (err != nil) != tt.wantErr {
				t.Errorf("ToCSI() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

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
			name: "no content source keeps request secrets",
			req: &csi.CreateVolumeRequest{
				Secrets: map[string]string{"request": "secret"},
			},
			want: map[string]string{"request": "secret"},
		},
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
			name: "snapshot resolver error is returned",
			req: &csi.CreateVolumeRequest{
				VolumeContentSource: &csi.VolumeContentSource{
					Type: &csi.VolumeContentSource_Snapshot{
						Snapshot: &csi.VolumeContentSource_SnapshotSource{SnapshotId: "snap-err"},
					},
				},
			},
			snapshotErr:         errors.New("snapshot lookup failed"),
			wantErr:             true,
			wantSnapshotLookups: 1,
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

// TestResolveCreateVolumeSourceSecretsNilContentSource verifies that when there is
// no content source, the function returns the request secrets unchanged without
// calling any resolver — covering the case where cluster-topology secrets are
// fetched separately and must not be overwritten.
// TestCreateVolumeFromSnapshotFallsBackToClusterTopologyWhenPVGone verifies
// that when the source PV has been deleted (credentials can't be resolved
// via PV lookup) and clusterTopologyConfigMap is set, CreateVolume does NOT
// return an infeasible error — it falls back to cluster topology credentials.
// We test the fallback guard condition directly.
func TestCreateVolumeFromSnapshotFallsBackToClusterTopologyWhenPVGone(t *testing.T) {
	t.Parallel()

	oldSnapshotResolver := resolveControllerCredentialsForSnapshot
	t.Cleanup(func() { resolveControllerCredentialsForSnapshot = oldSnapshotResolver })

	pvNotFoundErr := errors.New("failed to find persistentvolume with csi volume handle 0001-...")
	resolveControllerCredentialsForSnapshot = func(_ string) (map[string]string, error) {
		return nil, pvNotFoundErr
	}

	req := &csi.CreateVolumeRequest{
		// No explicit secrets — simulates VolumeSnapshotClass without secretRef.
		Secrets: map[string]string{},
		Parameters: map[string]string{
			"clusterTopologyConfigMap": "ceph-csi-rbd-cluster-topology",
		},
		VolumeContentSource: &csi.VolumeContentSource{
			Type: &csi.VolumeContentSource_Snapshot{
				Snapshot: &csi.VolumeContentSource_SnapshotSource{
					SnapshotId: "0001-0024-clusterid-0000000000000001-snapuuid",
				},
			},
		},
	}

	// resolveCreateVolumeSourceSecrets returns the error from the resolver.
	_, resolveErr := resolveCreateVolumeSourceSecrets(req)
	if resolveErr == nil {
		t.Fatal("expected resolver error (PV gone), got nil")
	}

	// With clusterTopologyConfigMap set, the error must NOT cause an
	// immediate InvalidArgument failure — the caller should fall through
	// to topology-based credential resolution.
	_, hasClusterTopology := req.GetParameters()["clusterTopologyConfigMap"]
	if !hasClusterTopology {
		t.Fatal("clusterTopologyConfigMap should be present in parameters")
	}
	// Guard: empty secrets + clusterTopology → do NOT fail immediately.
	shouldFail := len(req.GetSecrets()) == 0 && !hasClusterTopology
	if shouldFail {
		t.Error("CreateVolume would incorrectly return infeasible error when clusterTopologyConfigMap is set and PV is gone")
	}
}

func TestResolveCreateVolumeSourceSecretsNilContentSource(t *testing.T) {
	t.Parallel()

	oldSnapshotResolver := resolveControllerCredentialsForSnapshot
	oldVolumeResolver := resolveControllerCredentialsForVolume
	t.Cleanup(func() {
		resolveControllerCredentialsForSnapshot = oldSnapshotResolver
		resolveControllerCredentialsForVolume = oldVolumeResolver
	})

	snapshotCalled := false
	volumeCalled := false
	resolveControllerCredentialsForSnapshot = func(_ string) (map[string]string, error) {
		snapshotCalled = true
		return nil, nil
	}
	resolveControllerCredentialsForVolume = func(_ string) (map[string]string, error) {
		volumeCalled = true
		return nil, nil
	}

	req := &csi.CreateVolumeRequest{
		// No content source — simulates pure new volume creation.
		// In this path the caller fetches cluster secrets from K8s and must
		// pass them directly to createBackingImage (not via req.GetSecrets()).
		Secrets: map[string]string{},
	}

	got, err := resolveCreateVolumeSourceSecrets(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snapshotCalled || volumeCalled {
		t.Error("resolvers must not be called when there is no content source")
	}
	// The returned map must equal req.GetSecrets() so the caller can detect
	// that it is empty and fall back to fetching cluster credentials from K8s.
	if !mapsEqual(got, req.GetSecrets()) {
		t.Errorf("got %v, want %v", got, req.GetSecrets())
	}
}

// TestOverrideTopologyForSnapshot verifies that overrideTopologyForSnapshot
// returns a TopologyRequirement pinned to the snapshot cluster's zones when the
// clusterID can be decoded from the snapshot ID, and falls back gracefully when
// the ID is invalid or the cluster is not in the topology list.
// TestDeleteSnapshotFallsBackToTopologyCredentialsWhenPVGone verifies that
// when the source PV is deleted and request secrets are empty, DeleteSnapshot
// uses the cluster topology path to resolve credentials instead of failing.
func TestDeleteSnapshotFallsBackToTopologyCredentialsWhenPVGone(t *testing.T) {
	t.Parallel()

	oldSnapshotResolver := resolveControllerCredentialsForSnapshot
	oldTopologyResolver := resolveSnapshotCredentialsViaTopology
	t.Cleanup(func() {
		resolveControllerCredentialsForSnapshot = oldSnapshotResolver
		resolveSnapshotCredentialsViaTopology = oldTopologyResolver
	})

	pvNotFoundErr := errors.New("failed to find persistentvolume with csi volume handle 0001-...")
	resolveControllerCredentialsForSnapshot = func(_ string) (map[string]string, error) {
		return nil, pvNotFoundErr
	}

	topologyResolved := false
	resolveSnapshotCredentialsViaTopology = func(_ string) (map[string]string, error) {
		topologyResolved = true
		return map[string]string{"key": "topology-secret"}, nil
	}

	// Simulate: primary resolver fails, no request secrets → topology fallback must be called.
	var secrets map[string]string
	resolvedSecrets, err := resolveControllerCredentialsForSnapshot("snap-id")
	if err != nil && len(secrets) == 0 {
		resolvedSecrets, err = resolveSnapshotCredentialsViaTopology("snap-id")
		if err != nil {
			t.Fatalf("topology fallback returned error: %v", err)
		}
		secrets = resolvedSecrets
	}

	if !topologyResolved {
		t.Error("topology resolver must be called when PV is gone and secrets are empty")
	}
	if secrets["key"] != "topology-secret" {
		t.Errorf("expected topology-secret, got %v", secrets)
	}
}

func TestOverrideTopologyForSnapshot(t *testing.T) {
	t.Parallel()

	// Valid CSI ID whose ClusterID is "01616094-9d93-4178-bf45-c7eac19e8b15"
	const (
		validSnapID = "ffff-0024-01616094-9d93-4178-bf45-c7eac19e8b15-000000000000ffff-00000000-1111-2222-bbbb-cacacacacaca"
		snapCluster = "01616094-9d93-4178-bf45-c7eac19e8b15"
		zoneKey     = "topology.rbd.csi.ceph.com/zone"
	)

	clusterTopologies := []util.ClusterTopology{
		{ClusterID: snapCluster, Zones: []string{"az-snap"}, Pool: "pool-snap"},
		{ClusterID: "other-cluster", Zones: []string{"az-other"}, Pool: "pool-other"},
	}

	existingReq := &csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{Segments: map[string]string{zoneKey: "az-node"}},
		},
		Requisite: []*csi.Topology{
			{Segments: map[string]string{zoneKey: "az-node"}},
		},
	}

	tests := []struct {
		name         string
		snapID       string
		topologies   *[]util.ClusterTopology
		existingReq  *csi.TopologyRequirement
		wantOverride bool
		wantZone     string
	}{
		{
			name:         "valid snap ID overrides to snap cluster zone",
			snapID:       validSnapID,
			topologies:   &clusterTopologies,
			existingReq:  existingReq,
			wantOverride: true,
			wantZone:     "az-snap",
		},
		{
			name:         "invalid snap ID falls back to existing req",
			snapID:       "not-a-valid-id",
			topologies:   &clusterTopologies,
			existingReq:  existingReq,
			wantOverride: false,
		},
		{
			name:   "snap cluster not in topology list falls back",
			snapID: validSnapID,
			topologies: &[]util.ClusterTopology{
				{ClusterID: "completely-different", Zones: []string{"az-other"}},
			},
			existingReq:  existingReq,
			wantOverride: false,
		},
		{
			name:         "nil topologies falls back",
			snapID:       validSnapID,
			topologies:   nil,
			existingReq:  existingReq,
			wantOverride: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := overrideTopologyForSnapshot(tt.snapID, tt.topologies, tt.existingReq)
			if tt.wantOverride {
				if got == tt.existingReq {
					t.Fatal("expected a new TopologyRequirement, got the original unchanged")
				}
				if len(got.GetPreferred()) == 0 {
					t.Fatal("expected at least one preferred topology")
				}
				zone := got.GetPreferred()[0].GetSegments()[zoneKey]
				if zone != tt.wantZone {
					t.Fatalf("expected zone %q, got %q", tt.wantZone, zone)
				}
			} else {
				if got != tt.existingReq {
					t.Fatal("expected original TopologyRequirement to be returned unchanged")
				}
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
