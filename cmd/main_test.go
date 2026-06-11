/*
Copyright © 2026 SUSE LLC
SPDX-License-Identifier: Apache-2.0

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

package main

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestParseSUCPlanTolerationsJSON(t *testing.T) {
	tolerations, err := parseSUCPlanTolerationsJSON(`[{"key":"rig.dev/server-workloads","operator":"Equal","value":"false","effect":"NoSchedule"}]`)
	if err != nil {
		t.Fatalf("parseSUCPlanTolerationsJSON returned error: %v", err)
	}

	want := []corev1.Toleration{
		{
			Key:      "rig.dev/server-workloads",
			Operator: corev1.TolerationOpEqual,
			Value:    "false",
			Effect:   corev1.TaintEffectNoSchedule,
		},
	}
	if len(tolerations) != len(want) || tolerations[0] != want[0] {
		t.Fatalf("unexpected tolerations: got %#v, want %#v", tolerations, want)
	}
}

func TestParseSUCPlanTolerationsJSONRejectsInvalidJSON(t *testing.T) {
	if _, err := parseSUCPlanTolerationsJSON(`{"key":"rig.dev/server-workloads"}`); err == nil {
		t.Fatal("expected invalid tolerations JSON to be rejected")
	}
}
