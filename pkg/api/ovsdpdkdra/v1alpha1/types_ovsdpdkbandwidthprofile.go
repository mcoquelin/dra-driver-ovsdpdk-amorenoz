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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OvsDpdkBandwidthProfile defines a named, mutable bandwidth limit that an
// OvsPortConfig can reference by name. The driver applies the profile's values
// to every OVS port that references it, and updates those ports in place when
// the profile changes. The inline rate_limiting values in the claim config are
// used when the profile does not exist (or is deleted).
//
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type OvsDpdkBandwidthProfile struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the effective bandwidth limit applied to matching ports.
	Spec OvsDpdkBandwidthProfileSpec `json:"spec"`
}

// OvsDpdkBandwidthProfileSpec defines the effective rate limits of a profile.
// A nil Ingress or Egress means no limiting in that direction, so a profile
// fully replaces the inline rate_limiting values of a claim config.
type OvsDpdkBandwidthProfileSpec struct {
	// Ingress configures policing of traffic received by OVS from the guest.
	// +optional
	Ingress *OvsDpdkBandwidthIngress `json:"ingress,omitempty"`

	// Egress configures policing of traffic transmitted by OVS to the guest,
	// using the OVS-DPDK "egress-policer" QoS type.
	// +optional
	Egress *OvsDpdkBandwidthEgress `json:"egress,omitempty"`
}

// OvsDpdkBandwidthIngress configures ingress policing in a bandwidth profile.
type OvsDpdkBandwidthIngress struct {
	// MaxRateKbps is the maximum ingress rate in kbps. 0 means unlimited.
	// +kubebuilder:validation:Minimum=0
	MaxRateKbps uint32 `json:"maxRateKbps"`

	// BurstKb is the maximum ingress burst size in kb. 0 or omitted means the
	// OVS default.
	// +optional
	// +kubebuilder:validation:Minimum=0
	BurstKb *uint32 `json:"burstKb,omitempty"`
}

// OvsDpdkBandwidthEgress configures egress policing in a bandwidth profile.
// Only the OVS-DPDK "egress-policer" QoS type (srTCM, single token bucket) is
// supported.
type OvsDpdkBandwidthEgress struct {
	// MaxRateKbps is the maximum egress rate in kbps of L3 payload.
	// +kubebuilder:validation:Minimum=1
	MaxRateKbps uint32 `json:"maxRateKbps"`

	// BurstKb is the committed burst size in kb. OVS-DPDK has no default cbs,
	// so it is required and must be greater than 0.
	// +kubebuilder:validation:Minimum=1
	BurstKb uint32 `json:"burstKb"`
}

// OvsDpdkBandwidthProfileList contains a list of OvsDpdkBandwidthProfile.
//
// +kubebuilder:object:root=true
type OvsDpdkBandwidthProfileList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OvsDpdkBandwidthProfile `json:"items"`
}
