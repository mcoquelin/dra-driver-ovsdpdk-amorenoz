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

	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/consts"
)

const (
	// KindOvsPortConfig is the Kind value for OvsPortConfig.
	KindOvsPortConfig = "OvsPortConfig"

	// APIVersion is the apiVersion value for types in this package.
	APIVersion = consts.GroupName + "/v1alpha1"
)

// OvsRateLimiting configures ingress and egress rate limiting on an OVS port.
type OvsRateLimiting struct {
	// Profile references a cluster-scoped OvsDpdkBandwidthProfile by name.
	// When set, the profile's values are the effective limit for the port and
	// are kept in sync while the port exists. The inline ingress/egress values
	// below are used as the initial values when the profile does not exist at
	// prepare time, and as the fallback when the profile is deleted.
	//
	// This allows an administrator to change the effective bandwidth of
	// running pods without recreating their ResourceClaims.
	// +optional
	Profile string `json:"profile,omitempty"`

	// Ingress configures policing of traffic received by OVS from the guest.
	// +optional
	Ingress *OvsIngressPolicing `json:"ingress,omitempty"`

	// Egress configures policing of traffic transmitted by OVS to the guest,
	// using the OVS-DPDK "egress-policer" QoS type.
	// +optional
	Egress *OvsEgressPolicing `json:"egress,omitempty"`
}

// OvsIngressPolicing configures ingress policing on an OVS port.
type OvsIngressPolicing struct {
	// MaxRateKbps is the maximum ingress rate in kbps (ingress_policing_rate).
	// Required. 0 means unlimited.
	MaxRateKbps *uint32 `json:"maxRateKbps"`

	// BurstKb is the maximum ingress burst size in kb (ingress_policing_burst).
	// Optional. 0 or unset means OVS default.
	// +optional
	BurstKb *uint32 `json:"burstKb,omitempty"`
}

// OvsEgressPolicing configures egress policing on an OVS port. Only the
// OVS-DPDK "egress-policer" QoS type (srTCM, single token bucket) is
// supported.
type OvsEgressPolicing struct {
	// MaxRateKbps is the maximum egress rate in kbps of L3 payload, mapped to
	// the egress-policer committed information rate (cir = maxRateKbps * 1000
	// / 8 bytes/s). Required and must be greater than 0; omit
	// rate_limiting.egress entirely to disable egress policing.
	MaxRateKbps uint32 `json:"maxRateKbps"`

	// BurstKb is the committed burst size in kb, mapped to the egress-policer
	// committed burst size (cbs = burstKb * 1000 / 8 bytes). Required and must
	// be greater than 0, as OVS-DPDK has no default cbs.
	BurstKb uint32 `json:"burstKb"`
}

// OvsPortConfig is the opaque per-allocation configuration embedded in a
// ResourceClaim. It carries user-specified values for OVS port properties.
type OvsPortConfig struct {
	metav1.TypeMeta `json:",inline"`

	// Vlan is the VLAN ID to configure on the OVS port (0-4095).
	// When unset, the port is untagged.
	// +optional
	Vlan *int `json:"vlan,omitempty"`

	// RateLimiting configures ingress and egress rate limiting on the OVS port.
	// +optional
	RateLimiting *OvsRateLimiting `json:"rate_limiting,omitempty"`
}

func DefaultOvsPortConfig() *OvsPortConfig {
	return &OvsPortConfig{}
}
