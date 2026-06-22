/*
Copyright 2020 ceph-csi authors.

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

package util

import (
	"fmt"
	"strings"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

func checkError(t *testing.T, msg string, err error) {
	t.Helper()
	if err == nil {
		t.Error(msg)
	}
}

func checkAndReportError(t *testing.T, msg string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s (%v)", msg, err)
	}
}

// TestFindPoolAndTopology also tests MatchPoolAndTopology.
func TestFindPoolAndTopology(t *testing.T) {
	t.Parallel()
	var err error
	label1 := "region"
	label2 := "zone"
	l1Value1 := "R1"
	l1Value2 := "R2"
	l2Value1 := "Z1"
	l2Value2 := "Z2"
	pool1 := "PoolA"
	pool2 := "PoolB"
	topologyPrefix := "prefix"
	emptyTopoPools := []TopologyConstrainedPool{}
	emptyPoolNameTopoPools := []TopologyConstrainedPool{
		{
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1,
					DomainValue: l1Value1,
				},
				{
					DomainLabel: label2,
					DomainValue: l2Value1,
				},
			},
		},
	}
	emptyDomainsInTopoPools := []TopologyConstrainedPool{
		{
			PoolName: pool1,
		},
	}
	partialDomainsInTopoPools := []TopologyConstrainedPool{
		{
			PoolName: pool1,
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1,
					DomainValue: l1Value1,
				},
			},
		},
	}
	differentDomainsInTopoPools := []TopologyConstrainedPool{
		{
			PoolName: pool1,
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1 + "fuzz1",
					DomainValue: l1Value1,
				},
				{
					DomainLabel: label2,
					DomainValue: l2Value1,
				},
			},
		},
		{
			PoolName: pool2,
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1,
					DomainValue: l1Value2,
				},
				{
					DomainLabel: label2,
					DomainValue: l2Value2 + "fuzz1",
				},
			},
		},
	}
	validSingletonTopoPools := []TopologyConstrainedPool{
		{
			PoolName: pool1,
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1,
					DomainValue: l1Value1,
				},
				{
					DomainLabel: label2,
					DomainValue: l2Value1,
				},
			},
		},
	}
	validMultipleTopoPools := []TopologyConstrainedPool{
		{
			PoolName: pool1,
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1,
					DomainValue: l1Value1,
				},
				{
					DomainLabel: label2,
					DomainValue: l2Value1,
				},
			},
		},
		{
			PoolName: pool2,
			DomainSegments: []topologySegment{
				{
					DomainLabel: label1,
					DomainValue: l1Value2,
				},
				{
					DomainLabel: label2,
					DomainValue: l2Value2,
				},
			},
		},
	}
	emptyAccReq := csi.TopologyRequirement{}
	emptySegmentAccReq := csi.TopologyRequirement{
		Requisite: []*csi.Topology{
			{},
			{},
		},
	}
	partialHigherSegmentAccReq := csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1: l1Value1,
				},
			},
		},
	}
	partialLowerSegmentAccReq := csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label2: l2Value1,
				},
			},
		},
	}
	differentSegmentAccReq := csi.TopologyRequirement{
		Requisite: []*csi.Topology{
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1 + "fuzz2": l1Value1,
					topologyPrefix + "/" + label2:           l2Value1,
				},
			},
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1: l1Value2,
					topologyPrefix + "/" + label2: l2Value2 + "fuzz2",
				},
			},
		},
	}
	validAccReq := csi.TopologyRequirement{
		Requisite: []*csi.Topology{
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1: l1Value1,
					topologyPrefix + "/" + label2: l2Value1,
				},
			},
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1: l1Value2,
					topologyPrefix + "/" + label2: l2Value2,
				},
			},
		},
		Preferred: []*csi.Topology{
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1: l1Value1,
					topologyPrefix + "/" + label2: l2Value1,
				},
			},
			{
				Segments: map[string]string{
					topologyPrefix + "/" + label1: l1Value2,
					topologyPrefix + "/" + label2: l2Value2,
				},
			},
		},
	}

	checkOutput := func(err error, poolName string, topoSegment map[string]string) error {
		if err != nil {
			return fmt.Errorf("expected success, got err (%w)", err)
		}
		if poolName != pool1 || !(len(topoSegment) == 2) &&
			topoSegment[topologyPrefix+"/"+label1] == l1Value1 &&
			topoSegment[topologyPrefix+"/"+label2] == l2Value1 {
			return fmt.Errorf("expected poolName (%s) and topoSegment (%s %s), got (%s) and (%v)", pool1,
				topologyPrefix+"/"+label1+l1Value1, topologyPrefix+"/"+label2+l2Value1,
				poolName, topoSegment)
		}

		return nil
	}
	// Test nil values
	_, _, _, err = FindPoolAndTopology(nil, nil)
	checkAndReportError(t, "expected success due to nil in-args", err)

	poolName, _, _, err := FindPoolAndTopology(&validMultipleTopoPools, nil)
	if err != nil || poolName != "" {
		t.Errorf("expected success due to nil accessibility requirements (err - %v) (poolName - %s)", err, poolName)
	}

	poolName, _, _, err = FindPoolAndTopology(nil, &validAccReq)
	if err != nil || poolName != "" {
		t.Errorf("expected success due to nil topology pools (err - %v) (poolName - %s)", err, poolName)
	}

	// Test valid accessibility requirement, with invalid topology pools values
	_, _, _, err = FindPoolAndTopology(&emptyTopoPools, &validAccReq)
	checkError(t, "expected failure due to empty topology pools", err)

	_, _, _, err = FindPoolAndTopology(&emptyPoolNameTopoPools, &validAccReq)
	checkError(t, "expected failure due to missing pool name in topology pools", err)

	_, _, _, err = FindPoolAndTopology(&differentDomainsInTopoPools, &validAccReq)
	checkError(t, "expected failure due to mismatching domains in topology pools", err)

	// Test valid topology pools, with invalid accessibility requirements
	_, _, _, err = FindPoolAndTopology(&validMultipleTopoPools, &emptyAccReq)
	checkError(t, "expected failure due to empty accessibility requirements", err)

	_, _, _, err = FindPoolAndTopology(&validSingletonTopoPools, &emptySegmentAccReq)
	checkError(t, "expected failure due to empty segments in accessibility requirements", err)

	_, _, _, err = FindPoolAndTopology(&validMultipleTopoPools, &partialHigherSegmentAccReq)
	checkError(t, "expected failure due to partial segments in accessibility requirements", err)

	_, _, _, err = FindPoolAndTopology(&validSingletonTopoPools, &partialLowerSegmentAccReq)
	checkError(t, "expected failure due to partial segments in accessibility requirements", err)

	_, _, _, err = FindPoolAndTopology(&validMultipleTopoPools, &partialLowerSegmentAccReq)
	checkError(t, "expected failure due to partial segments in accessibility requirements", err)

	_, _, _, err = FindPoolAndTopology(&validMultipleTopoPools, &differentSegmentAccReq)
	checkError(t, "expected failure due to mismatching segments in accessibility requirements", err)

	// Test success cases
	// If a pool is a superset of domains (either empty domain labels or partial), it can be selected
	poolName, _, topoSegment, err := FindPoolAndTopology(&emptyDomainsInTopoPools, &validAccReq)
	err = checkOutput(err, poolName, topoSegment)
	checkAndReportError(t, "expected success got:", err)

	poolName, _, topoSegment, err = FindPoolAndTopology(&partialDomainsInTopoPools, &validAccReq)
	err = checkOutput(err, poolName, topoSegment)
	checkAndReportError(t, "expected success got:", err)

	// match in a singleton topology pools
	poolName, _, topoSegment, err = FindPoolAndTopology(&validSingletonTopoPools, &validAccReq)
	err = checkOutput(err, poolName, topoSegment)
	checkAndReportError(t, "expected success got:", err)

	// match first in multiple topology pools
	poolName, _, topoSegment, err = FindPoolAndTopology(&validMultipleTopoPools, &validAccReq)
	err = checkOutput(err, poolName, topoSegment)
	checkAndReportError(t, "expected success got:", err)

	// match non-first in multiple topology pools
	switchPoolOrder := []TopologyConstrainedPool{}
	switchPoolOrder = append(switchPoolOrder, validMultipleTopoPools[1], validMultipleTopoPools[0])
	poolName, _, topoSegment, err = FindPoolAndTopology(&switchPoolOrder, &validAccReq)
	err = checkOutput(err, poolName, topoSegment)
	checkAndReportError(t, "expected success got:", err)

	// test valid dataPool return
	for i := range switchPoolOrder {
		switchPoolOrder[i].DataPoolName = "ec-" + switchPoolOrder[i].PoolName
	}
	poolName, dataPoolName, topoSegment, err := FindPoolAndTopology(&switchPoolOrder, &validAccReq)
	err = checkOutput(err, poolName, topoSegment)
	checkAndReportError(t, "expected success got:", err)
	if dataPoolName != "ec-"+poolName {
		t.Errorf("expected data pool to be named ec-%s, got %s", poolName, dataPoolName)
	}

	// TEST: MatchPoolAndTopology
	// check for non-existent pool
	_, _, _, err = MatchPoolAndTopology(&validMultipleTopoPools, &validAccReq, pool1+"fuzz")
	if err == nil {
		t.Errorf("expected failure due to non-existent pool name (%s) got success", pool1+"fuzz")
	}

	// check for existing pool
	_, _, topoSegment, err = MatchPoolAndTopology(&validMultipleTopoPools, &validAccReq, pool1)
	err = checkOutput(err, pool1, topoSegment)
	checkAndReportError(t, "expected success got:", err)
}

func TestFindClusterAndTopology(t *testing.T) {
	t.Parallel()

	clusterTopologies := []ClusterTopology{
		{
			ClusterID: "cluster-a",
			Zones:     []string{"az01"},
			Pool:      "pool-a",
		},
		{
			ClusterID: "cluster-b",
			Zones:     []string{"az02"},
			Pool:      "pool-b",
		},
	}

	req := &csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{
				Segments: map[string]string{
					"topology.rbd.csi.ceph.com/zone": "az02",
				},
			},
		},
		Requisite: []*csi.Topology{
			{
				Segments: map[string]string{
					"topology.rbd.csi.ceph.com/zone": "az01",
				},
			},
		},
	}

	cluster, segments, err := FindClusterAndTopology(&clusterTopologies, req)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if cluster.ClusterID != "cluster-b" {
		t.Fatalf("expected cluster-b, got %q", cluster.ClusterID)
	}
	if segments["topology.rbd.csi.ceph.com/zone"] != "az02" {
		t.Fatalf("expected matched topology zone az02, got %+v", segments)
	}
}

func TestFindClusterAndTopologyRequiresZoneSegment(t *testing.T) {
	t.Parallel()

	clusterTopologies := []ClusterTopology{
		{
			ClusterID: "cluster-a",
			Zones:     []string{"az01"},
			Pool:      "pool-a",
		},
	}

	req := &csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{
				Segments: map[string]string{
					"topology.rbd.csi.ceph.com/region": "region-1",
				},
			},
		},
	}

	_, _, err := FindClusterAndTopology(&clusterTopologies, req)
	if err == nil {
		t.Fatal("expected error when zone segment is missing")
	}
	if !strings.Contains(err.Error(), "requested topology") {
		t.Fatalf("expected detailed error, got %v", err)
	}
}

func TestFindClusterAndTopologyWithRequisiteOnly(t *testing.T) {
	t.Parallel()

	clusterTopologies := []ClusterTopology{
		{
			ClusterID: "cluster-a",
			Zones:     []string{"az01"},
			Pool:      "pool-a",
		},
		{
			ClusterID: "cluster-b",
			Zones:     []string{"az02"},
			Pool:      "pool-b",
		},
	}

	req := &csi.TopologyRequirement{
		Requisite: []*csi.Topology{
			{
				Segments: map[string]string{
					"topology.rbd.csi.ceph.com/zone": "az01",
				},
			},
			{
				Segments: map[string]string{
					"topology.rbd.csi.ceph.com/zone": "az02",
				},
			},
		},
	}

	cluster, segments, err := FindClusterAndTopology(&clusterTopologies, req)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if cluster.ClusterID != "cluster-a" {
		t.Fatalf("expected cluster-a, got %q", cluster.ClusterID)
	}
	if segments["topology.rbd.csi.ceph.com/zone"] != "az01" {
		t.Fatalf("expected matched topology zone az01, got %+v", segments)
	}
}

func TestFindClusterByID(t *testing.T) {
	t.Parallel()

	topologies := []ClusterTopology{
		{ClusterID: "alpha", Zones: []string{"az1"}, Pool: "pool-a", SecretName: "secret-a"},
		{ClusterID: "beta", Zones: []string{"az2", "az3"}, Pool: "pool-b"},
	}

	tests := []struct {
		name      string
		clusterID string
		wantFound bool
		wantID    string
	}{
		{"found first", "alpha", true, "alpha"},
		{"found second", "beta", true, "beta"},
		{"not found", "gamma", false, ""},
		{"empty id", "", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ct, found := FindClusterByID(&topologies, tt.clusterID)
			if found != tt.wantFound {
				t.Fatalf("FindClusterByID() found = %v, want %v", found, tt.wantFound)
			}
			if found && ct.ClusterID != tt.wantID {
				t.Fatalf("FindClusterByID() ClusterID = %q, want %q", ct.ClusterID, tt.wantID)
			}
		})
	}

	// nil slice returns not-found
	_, found := FindClusterByID(nil, "alpha")
	if found {
		t.Error("FindClusterByID(nil, ...) should return false")
	}
}

func TestBuildTopologyRequirementForCluster(t *testing.T) {
	t.Parallel()

	const zoneKey = "topology.rbd.csi.ceph.com/zone"

	cluster := ClusterTopology{
		ClusterID: "snap-cluster",
		Zones:     []string{"az-snap"},
	}

	existingReq := &csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{Segments: map[string]string{zoneKey: "az-node"}},
		},
		Requisite: []*csi.Topology{
			{Segments: map[string]string{zoneKey: "az-node"}},
		},
	}

	got := BuildTopologyRequirementForCluster(cluster, existingReq)
	if got == existingReq {
		t.Fatal("expected a new TopologyRequirement, got the original")
	}
	if len(got.GetPreferred()) != 1 {
		t.Fatalf("expected 1 preferred topology, got %d", len(got.GetPreferred()))
	}
	if got.GetPreferred()[0].GetSegments()[zoneKey] != "az-snap" {
		t.Fatalf("expected zone az-snap, got %v", got.GetPreferred()[0].GetSegments())
	}

	// no zone key in existing req → unchanged
	noZoneReq := &csi.TopologyRequirement{
		Preferred: []*csi.Topology{
			{Segments: map[string]string{"topology.rbd.csi.ceph.com/region": "r1"}},
		},
	}
	unchanged := BuildTopologyRequirementForCluster(cluster, noZoneReq)
	if unchanged != noZoneReq {
		t.Error("expected original req when no zone key found")
	}

	// nil existingReq → nil returned
	nilResult := BuildTopologyRequirementForCluster(cluster, nil)
	if nilResult != nil {
		t.Error("expected nil when existingReq is nil")
	}

	// multi-zone cluster builds multiple preferred entries
	multiZone := ClusterTopology{
		ClusterID: "multi",
		Zones:     []string{"az1", "az2"},
	}
	multi := BuildTopologyRequirementForCluster(multiZone, existingReq)
	if len(multi.GetPreferred()) != 2 {
		t.Fatalf("expected 2 preferred topologies for 2 zones, got %d", len(multi.GetPreferred()))
	}
}

/*
// TODO: To test GetTopologyFromDomainLabels we need it to accept a k8s client interface, to mock k8sGetNdeLabels output
func TestGetTopologyFromDomainLabels(t *testing.T) {
	fakeNodes := v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: "worker1",
			Labels: map[string]string{
				"prefix/region": "R1",
				"prefix/zone":   "Z1",
			},
		},
	}

	client := fake.NewSimpleClientset(&fakeNodes)

	_, err := k8sGetNodeLabels(client, "nodeName")
	if err == nil {
		t.Error("Expected error due to invalid node name, got success")
	}

	labels, err := k8sGetNodeLabels(client, "worker1")
	if err != nil {
		t.Errorf("Expected success, got err (%v)", err)
	}
	t.Errorf("Read labels (%v)", labels)
}*/
