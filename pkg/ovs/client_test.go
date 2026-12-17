/*
 * Copyright 2026 Red Hat, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ovs

import "testing"

func TestKbpsFromBytesString(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  int
	}{
		{name: "converts bytes back to kbps", value: "5750000", want: 46000},
		{name: "converts bytes back to kb", value: "256000", want: 2048},
		{name: "zero", value: "0", want: 0},
		{name: "invalid value", value: "not-a-number", want: 0},
		{name: "negative value", value: "-125", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := kbpsFromBytesString(tt.value); got != tt.want {
				t.Errorf("kbpsFromBytesString(%q) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}

func TestEgressPolicerRoundTrip(t *testing.T) {
	for _, rate := range []int{1, 1000, 46000, 100000} {
		cfg := egressPolicerOtherConfig(rate, rate)
		if got := kbpsFromBytesString(cfg["cir"]); got != rate {
			t.Errorf("cir round trip for %d = %d", rate, got)
		}
		if got := kbpsFromBytesString(cfg["cbs"]); got != rate {
			t.Errorf("cbs round trip for %d = %d", rate, got)
		}
	}
}

func TestEgressPolicerOtherConfig(t *testing.T) {
	tests := []struct {
		name     string
		rateKbps int
		burstKb  int
		wantCir  string
		wantCbs  string
	}{
		{
			name:     "converts kbps and kb to bytes",
			rateKbps: 46000,
			burstKb:  2048,
			wantCir:  "5750000",
			wantCbs:  "256000",
		},
		{
			name:     "zero values",
			rateKbps: 0,
			burstKb:  0,
			wantCir:  "0",
			wantCbs:  "0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := egressPolicerOtherConfig(tt.rateKbps, tt.burstKb)
			if got["cir"] != tt.wantCir {
				t.Errorf("cir = %q, want %q", got["cir"], tt.wantCir)
			}
			if got["cbs"] != tt.wantCbs {
				t.Errorf("cbs = %q, want %q", got["cbs"], tt.wantCbs)
			}
		})
	}
}
