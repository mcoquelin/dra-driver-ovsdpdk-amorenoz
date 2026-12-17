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

package controllers

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"

	ovsdpdkdrav1alpha1 "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/api/ovsdpdkdra/v1alpha1"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/devicestate"
)

const bandwidthProfileSyncEventName = "bandwidth-profile-sync"

// OvsDpdkBandwidthProfileReconciler reconciles OvsDpdkBandwidthProfile
// objects. Any change to the set of profiles triggers a reconciliation of the
// OVS ports on this node that reference a profile.
type OvsDpdkBandwidthProfileReconciler struct {
	client.Client
	log                klog.Logger
	deviceStateManager *devicestate.DeviceState
}

// NewOvsDpdkBandwidthProfileReconciler creates a new
// OvsDpdkBandwidthProfileReconciler.
func NewOvsDpdkBandwidthProfileReconciler(
	c client.Client,
	deviceStateManager *devicestate.DeviceState,
) *OvsDpdkBandwidthProfileReconciler {
	return &OvsDpdkBandwidthProfileReconciler{
		Client:             c,
		log:                klog.Background().WithName("OvsDpdkBandwidthProfileReconciler"),
		deviceStateManager: deviceStateManager,
	}
}

// Reconcile lists all bandwidth profiles and hands the complete set to the
// device state, which updates every port referencing a profile in place.
func (r *OvsDpdkBandwidthProfileReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	r.log.V(1).Info("Starting reconcile", "request", req.NamespacedName)

	profileList := &ovsdpdkdrav1alpha1.OvsDpdkBandwidthProfileList{}
	if err := r.List(ctx, profileList); err != nil {
		r.log.Error(err, "Failed to list OvsDpdkBandwidthProfile objects")
		return ctrl.Result{}, err
	}

	profiles := make(map[string]*ovsdpdkdrav1alpha1.OvsDpdkBandwidthProfileSpec, len(profileList.Items))
	for i := range profileList.Items {
		profiles[profileList.Items[i].Name] = &profileList.Items[i].Spec
	}

	if err := r.deviceStateManager.UpdateBandwidthProfiles(ctx, profiles); err != nil {
		r.log.Error(err, "Failed to update bandwidth profiles")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller-runtime manager.
func (r *OvsDpdkBandwidthProfileReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Run one reconcile after the cache has synced so that ports referencing a
	// profile that was deleted while the driver was down are reverted to their
	// initial limits.
	triggerChan := make(chan event.GenericEvent, 1)
	go func() {
		if !mgr.GetCache().WaitForCacheSync(context.Background()) {
			return
		}
		select {
		case triggerChan <- event.GenericEvent{
			Object: &ovsdpdkdrav1alpha1.OvsDpdkBandwidthProfile{
				ObjectMeta: metav1.ObjectMeta{Name: bandwidthProfileSyncEventName},
			},
		}:
		default:
		}
	}()

	mapFn := func(_ context.Context, _ client.Object) []reconcile.Request {
		return []reconcile.Request{
			{NamespacedName: types.NamespacedName{Name: bandwidthProfileSyncEventName}},
		}
	}

	return ctrl.NewControllerManagedBy(mgr).
		Named("ovsdpdkbandwidthprofile").
		For(&ovsdpdkdrav1alpha1.OvsDpdkBandwidthProfile{}).
		WatchesRawSource(source.Channel(triggerChan, handler.EnqueueRequestsFromMapFunc(mapFn))).
		Complete(r)
}
