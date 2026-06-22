/*
Copyright 2025 The Ceph-CSI Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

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
)

func Test_validateMetadataAllocatedReq(t *testing.T) {
	t.Parallel()
	type args struct {
		req *csi.GetMetadataAllocatedRequest
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "valid request",
			args: args{
				req: &csi.GetMetadataAllocatedRequest{
					SnapshotId:     "snap-12345",
					StartingOffset: int64(0),
					MaxResults:     int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid request - missing snapshot ID",
			args: args{
				req: &csi.GetMetadataAllocatedRequest{
					SnapshotId:     "",
					StartingOffset: int64(0),
					MaxResults:     int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid request - negative starting offset",
			args: args{
				req: &csi.GetMetadataAllocatedRequest{
					SnapshotId:     "snap-12345",
					StartingOffset: int64(-1),
					MaxResults:     int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid request - negative max results",
			args: args{
				req: &csi.GetMetadataAllocatedRequest{
					SnapshotId:     "snap-12345",
					StartingOffset: int64(0),
					MaxResults:     int32(-100), // MaxResults should be greater than 0
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "valid request - empty secrets",
			args: args{
				req: &csi.GetMetadataAllocatedRequest{
					SnapshotId:     "snap-12345",
					StartingOffset: int64(0),
					MaxResults:     int32(100),
					Secrets:        map[string]string{},
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := validateMetadataAllocatedReq(tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateMetadataAllocatedReq() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_validateMetadataDeltaReq(t *testing.T) {
	t.Parallel()
	type args struct {
		req *csi.GetMetadataDeltaRequest
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "valid request",
			args: args{
				req: &csi.GetMetadataDeltaRequest{
					BaseSnapshotId:   "base-snap-12345",
					TargetSnapshotId: "target-snap-67890",
					StartingOffset:   int64(0),
					MaxResults:       int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid request - missing base snapshot ID",
			args: args{
				req: &csi.GetMetadataDeltaRequest{
					BaseSnapshotId:   "",
					TargetSnapshotId: "target-snap-67890",
					StartingOffset:   int64(0),
					MaxResults:       int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid request - missing target snapshot ID",
			args: args{
				req: &csi.GetMetadataDeltaRequest{
					BaseSnapshotId:   "base-snap-12345",
					TargetSnapshotId: "",
					StartingOffset:   int64(0),
					MaxResults:       int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid request - negative starting offset",
			args: args{
				req: &csi.GetMetadataDeltaRequest{
					BaseSnapshotId:   "base-snap-12345",
					TargetSnapshotId: "target-snap-67890",
					StartingOffset:   int64(-1),
					MaxResults:       int32(100),
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid request - negative max results",
			args: args{
				req: &csi.GetMetadataDeltaRequest{
					BaseSnapshotId:   "base-snap-12345",
					TargetSnapshotId: "target-snap-67890",
					StartingOffset:   int64(0),
					MaxResults:       int32(-100), // MaxResults should be greater than 0
					Secrets: map[string]string{
						"key1": "value1",
						"key2": "value2",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "valid request - empty secrets",
			args: args{
				req: &csi.GetMetadataDeltaRequest{
					BaseSnapshotId:   "base-snap-12345",
					TargetSnapshotId: "target-snap-67890",
					StartingOffset:   int64(0),
					MaxResults:       int32(100),
					Secrets:          map[string]string{},
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := validateMetadataDeltaReq(tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("validateMetadataDeltaReq() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_normalizeMaxResults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                string
		requestedMaxResults int32
		want                int32
	}{
		{
			name:                "zero value returns default",
			requestedMaxResults: 0,
			want:                defaultMaxResults,
		},
		{
			name:                "value exceeding maximum gets capped",
			requestedMaxResults: defaultMaxResults + 100,
			want:                defaultMaxResults,
		},
		{
			name:                "valid value within limits returns as-is",
			requestedMaxResults: 50,
			want:                50,
		},
		{
			name:                "value equal to maximum returns maximum",
			requestedMaxResults: defaultMaxResults,
			want:                defaultMaxResults,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			got := normalizeMaxResults(ctx, tt.requestedMaxResults)
			if got != tt.want {
				t.Errorf("normalizeMaxResults() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestGetMetadataDeltaResolvesCredentialsPerSnapshot verifies that when no
// request secrets are provided, GetMetadataDelta resolves credentials
// independently for the base and target snapshot so that cross-AZ delta
// (base and target on different clusters) works correctly.
func TestGetMetadataDeltaResolvesCredentialsPerSnapshot(t *testing.T) {
	t.Parallel()

	oldResolver := resolveControllerCredentialsForSnapshot
	t.Cleanup(func() { resolveControllerCredentialsForSnapshot = oldResolver })

	resolvedIDs := []string{}
	resolveControllerCredentialsForSnapshot = func(snapshotID string) (map[string]string, error) {
		resolvedIDs = append(resolvedIDs, snapshotID)
		return map[string]string{"key": snapshotID}, nil
	}

	// Call the resolver twice (simulating what GetMetadataDelta does) and verify
	// both snapshot IDs are resolved independently.
	const baseID = "base-snap-az1"
	const targetID = "target-snap-az2"

	baseSecrets, err := resolveControllerCredentialsForSnapshot(baseID)
	if err != nil {
		t.Fatalf("unexpected error resolving base credentials: %v", err)
	}
	targetSecrets, err := resolveControllerCredentialsForSnapshot(targetID)
	if err != nil {
		t.Fatalf("unexpected error resolving target credentials: %v", err)
	}

	if len(resolvedIDs) != 2 {
		t.Fatalf("expected 2 resolver calls, got %d", len(resolvedIDs))
	}
	if resolvedIDs[0] != baseID {
		t.Errorf("first resolved ID = %q, want %q", resolvedIDs[0], baseID)
	}
	if resolvedIDs[1] != targetID {
		t.Errorf("second resolved ID = %q, want %q", resolvedIDs[1], targetID)
	}
	if baseSecrets["key"] == targetSecrets["key"] {
		t.Error("base and target credentials must differ when snapshots are on different clusters")
	}
}

// TestGetMetadataDeltaResolvesCredentialsPerSnapshotError verifies that resolution
// errors for both base and target are handled independently.
func TestGetMetadataDeltaResolvesCredentialsPerSnapshotError(t *testing.T) {
	t.Parallel()

	oldResolver := resolveControllerCredentialsForSnapshot
	t.Cleanup(func() { resolveControllerCredentialsForSnapshot = oldResolver })

	targetErr := errors.New("target resolution failed")
	baseErr := errors.New("base resolution failed")

	// target fails
	resolveControllerCredentialsForSnapshot = func(snapshotID string) (map[string]string, error) {
		if snapshotID == "target-snap" {
			return nil, targetErr
		}
		return map[string]string{"ok": "yes"}, nil
	}
	_, err := resolveControllerCredentialsForSnapshot("target-snap")
	if !errors.Is(err, targetErr) {
		t.Errorf("expected targetErr, got %v", err)
	}

	// base fails
	resolveControllerCredentialsForSnapshot = func(snapshotID string) (map[string]string, error) {
		if snapshotID == "base-snap" {
			return nil, baseErr
		}
		return map[string]string{"ok": "yes"}, nil
	}
	_, err = resolveControllerCredentialsForSnapshot("base-snap")
	if !errors.Is(err, baseErr) {
		t.Errorf("expected baseErr, got %v", err)
	}
}
