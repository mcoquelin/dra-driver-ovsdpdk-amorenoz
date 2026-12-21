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
	"errors"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	ovsdpdkdrav1alpha1 "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/api/ovsdpdkdra/v1alpha1"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/devicestate"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/portconfig"
	dratypes "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/types"
)

// OvsDpdkPortConfigReconciler reconciles OvsDpdkPortConfig objects, in every
// namespace. It keeps this node's finalizer in step with the port configs the
// node's prepared ports use, and applies spec changes to those ports in
// place.
type OvsDpdkPortConfigReconciler struct {
	client.Client
	log                klog.Logger
	deviceStateManager *devicestate.DeviceState
}

// NewOvsDpdkPortConfigReconciler creates a new OvsDpdkPortConfigReconciler.
func NewOvsDpdkPortConfigReconciler(
	c client.Client,
	deviceStateManager *devicestate.DeviceState,
) *OvsDpdkPortConfigReconciler {
	return &OvsDpdkPortConfigReconciler{
		Client:             c,
		log:                klog.Background().WithName("OvsDpdkPortConfigReconciler"),
		deviceStateManager: deviceStateManager,
	}
}

// Reconcile syncs this node's finalizer on the port config and re-applies the
// configuration to the OVS ports created from it.
//
// A port config that is being deleted keeps the finalizer of every node that
// still has a port using it; the node drops its own as soon as the last of
// those ports is unprepared, so the deletion completes on its own once the
// workloads are gone.
func (r *OvsDpdkPortConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	r.log.V(1).Info("Starting reconcile", "request", req.NamespacedName)

	ref := dratypes.PortConfigRef{Namespace: req.Namespace, Name: req.Name}

	cfg := &ovsdpdkdrav1alpha1.OvsDpdkPortConfig{}
	switch err := r.Get(ctx, req.NamespacedName, cfg); {
	case apierrors.IsNotFound(err):
		// Gone for good: nothing left to protect or to apply.
		return ctrl.Result{}, nil
	case err != nil:
		r.log.Error(err, "Failed to get OvsDpdkPortConfig", "portConfig", ref)
		return ctrl.Result{}, err
	}

	if err := r.deviceStateManager.SyncPortConfigFinalizer(ctx, ref); err != nil {
		if errors.Is(err, portconfig.ErrTerminating) {
			// The object started being deleted before this node could protect
			// it. Preparation of the ports that need it fails, so there is
			// nothing to retry here.
			r.log.V(1).Info("OvsDpdkPortConfig is being deleted, not protecting it", "portConfig", ref)
		} else {
			r.log.Error(err, "Failed to sync node finalizer", "portConfig", ref)
			return ctrl.Result{}, err
		}
	}

	if cfg.DeletionTimestamp != nil {
		if r.deviceStateManager.PortConfigInUse(ref) {
			r.log.Info("OvsDpdkPortConfig is being deleted but is still in use on this node; "+
				"deletion stays blocked until its ports are released", "portConfig", ref)
		}
		// Do not apply the spec of an object on its way out.
		return ctrl.Result{}, nil
	}

	if err := r.deviceStateManager.ReconcilePorts(ctx); err != nil {
		r.log.Error(err, "Failed to apply port configs to OVS ports")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager registers the reconciler with the controller-runtime manager.
func (r *OvsDpdkPortConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("ovsdpdkportconfig").
		For(&ovsdpdkdrav1alpha1.OvsDpdkPortConfig{}).
		Complete(r)
}
