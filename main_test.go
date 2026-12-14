package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestNodeCondition(t *testing.T) {
	testTable := map[string]struct {
		Node     *corev1.Node
		Expected string
	}{
		"Basic Case": {
			Node: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeConditionType("Ready"),
							Status: corev1.ConditionTrue,
						},
					},
				},
			},
			Expected: "Ready",
		},
	}

	for name, tc := range testTable {
		t.Run(name, func(t *testing.T) {
			actual := nodeCondition(*tc.Node)
			assert.Equal(t, tc.Expected, actual, "failed")
		})
	}
}

func TestParseNodeStatus(t *testing.T) {
	testTable := map[string]struct {
		Status   string
		Expected nodeStatus
		Error    bool
	}{
		"no filter": {
			Status:   "",
			Expected: nodeStatusAll,
		},
		"ready": {
			Status:   "ready",
			Expected: nodeStatusReady,
		},
		"ready uppercase": {
			Status:   "READY",
			Expected: nodeStatusReady,
		},
		"not ready": {
			Status:   "notready",
			Expected: nodeStatusNotReady,
		},
		"not ready mixed case": {
			Status:   "NotReady",
			Expected: nodeStatusNotReady,
		},
		"invalid": {
			Status: "unknown",
			Error:  true,
		},
	}

	for name, tc := range testTable {
		t.Run(name, func(t *testing.T) {
			actual, err := parseNodeStatus(tc.Status)
			if tc.Error {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.Expected, actual)
		})
	}
}

func TestIsNodeReady(t *testing.T) {
	testTable := map[string]struct {
		Node     *corev1.Node
		Expected bool
	}{
		"ready": {
			Node: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeReady,
							Status: corev1.ConditionTrue,
						},
					},
				},
			},
			Expected: true,
		},
		"not ready": {
			Node: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeReady,
							Status: corev1.ConditionFalse,
						},
					},
				},
			},
			Expected: false,
		},
		"unknown": {
			Node: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeReady,
							Status: corev1.ConditionUnknown,
						},
					},
				},
			},
			Expected: false,
		},
		"missing condition": {
			Node: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeMemoryPressure,
							Status: corev1.ConditionFalse,
						},
					},
				},
			},
			Expected: false,
		},
	}

	for name, tc := range testTable {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.Expected, isNodeReady(*tc.Node))
		})
	}
}

func TestFilterNodesByStatus(t *testing.T) {
	node := func(name string, condition *corev1.ConditionStatus) corev1.Node {
		n := corev1.Node{ObjectMeta: v1.ObjectMeta{Name: name}}
		if condition != nil {
			n.Status.Conditions = []corev1.NodeCondition{
				{
					Type:   corev1.NodeReady,
					Status: *condition,
				},
			}
		}

		return n
	}

	ready := corev1.ConditionTrue
	notReady := corev1.ConditionFalse
	unknown := corev1.ConditionUnknown

	ns := []corev1.Node{
		node("ready", &ready),
		node("not-ready", &notReady),
		node("unknown", &unknown),
		node("no-condition", nil),
	}

	testTable := map[string]struct {
		Status   nodeStatus
		Expected []string
	}{
		"no filter": {
			Status:   nodeStatusAll,
			Expected: []string{"ready", "not-ready", "unknown", "no-condition"},
		},
		"ready": {
			Status:   nodeStatusReady,
			Expected: []string{"ready"},
		},
		"not ready": {
			Status:   nodeStatusNotReady,
			Expected: []string{"not-ready", "unknown", "no-condition"},
		},
	}

	for name, tc := range testTable {
		t.Run(name, func(t *testing.T) {
			filtered := filterNodesByStatus(ns, tc.Status)

			names := make([]string, 0, len(filtered))
			for _, n := range filtered {
				names = append(names, n.Name)
			}

			assert.Equal(t, tc.Expected, names)
		})
	}
}

func TestNodepoolLabels(t *testing.T) {
	testTable := map[string]struct {
		Node        *corev1.Node
		CustomLabel string
		Expected    string
	}{
		"no matching label": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"custom-label": "custom label",
					},
				},
			},
			Expected: "-",
		},
		"custom label": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"custom-label": "custom label",
					},
				},
			},
			CustomLabel: "custom-label",
			Expected:    "custom label",
		},
		"AWS": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"eks.amazonaws.com/nodegroup": "test AWS",
					},
				},
			},
			Expected: "test AWS",
		},
		"GCP": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"cloud.google.com/gke-nodepool": "test GCP",
					},
				},
			},
			Expected: "test GCP",
		},
		"AKS": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"kubernetes.azure.com/agentpool": "test AKS",
					},
				},
			},
			Expected: "test AKS",
		},
		"DigitalOcean": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"doks.digitalocean.com/node-pool-id": "test DigitalOcean",
					},
				},
			},
			Expected: "test DigitalOcean",
		},
		"v1alpha5 API": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"karpenter.sh/provisioner-name": "test v1alpha5",
					},
				},
			},
			Expected: "(Karpenter) test v1alpha5",
		},
		"v1beta1 API": {
			Node: &corev1.Node{
				ObjectMeta: v1.ObjectMeta{
					Labels: map[string]string{
						"karpenter.sh/nodepool": "test v1beta1",
					},
				},
			},
			Expected: "(Karpenter) test v1beta1",
		},
	}

	for name, tc := range testTable {
		t.Run(name, func(t *testing.T) {
			actual := findNodepool(*tc.Node, tc.CustomLabel)
			assert.Equal(t, tc.Expected, actual, "failed")
		})
	}
}
