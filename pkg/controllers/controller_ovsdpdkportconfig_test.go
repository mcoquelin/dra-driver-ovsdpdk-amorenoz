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

package controllers_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	ovsdpdkdrav1alpha1 "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/api/ovsdpdkdra/v1alpha1"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/controllers"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/devicestate"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/flags"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/ovs"
	ovsmocks "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/ovs/mocks"
	"github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/portconfig"
	dratypes "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/types"
)

func TestControllers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "controllers")
}

var _ = Describe("OvsDpdkPortConfigReconciler", func() {
	const (
		namespace = "tenant"
		name      = "tenant-port"
		nodeName  = "worker-0"
	)

	var (
		ref        = dratypes.PortConfigRef{Namespace: namespace, Name: name}
		request    = ctrl.Request{NamespacedName: k8stypes.NamespacedName{Namespace: namespace, Name: name}}
		finalizer  = portconfig.FinalizerForNode(nodeName)
		fakeClient client.Client
		mockOVS    *ovsmocks.MockClient
		ds         *devicestate.DeviceState
		reconciler *controllers.OvsDpdkPortConfigReconciler
	)

	// setup builds a reconciler over the given stored objects, with the port
	// config used by a prepared port on this node when inUse is true.
	setup := func(ctx SpecContext, inUse bool, objs ...client.Object) {
		GinkgoHelper()
		fakeClient = fake.NewClientBuilder().WithScheme(flags.Scheme).WithObjects(objs...).Build()
		mockOVS = ovsmocks.NewMockClient(GinkgoT())
		ds = devicestate.New(nil, nil, mockOVS, portconfig.New(fakeClient, fakeClient, fakeClient, nodeName))
		if inUse {
			ds.RestorePortConfigUsage(ctx, []*dratypes.PreparedDevice{
				{OVSPortName: "port0", PortConfigRef: &ref},
			})
		}
		reconciler = controllers.NewOvsDpdkPortConfigReconciler(fakeClient, ds)
	}

	portConfig := func(finalizers ...string) *ovsdpdkdrav1alpha1.OvsDpdkPortConfig {
		return &ovsdpdkdrav1alpha1.OvsDpdkPortConfig{
			ObjectMeta: metav1.ObjectMeta{
				Name:       name,
				Namespace:  namespace,
				Finalizers: finalizers,
			},
		}
	}

	getPortConfig := func(ctx SpecContext) (*ovsdpdkdrav1alpha1.OvsDpdkPortConfig, error) {
		cfg := &ovsdpdkdrav1alpha1.OvsDpdkPortConfig{}
		err := fakeClient.Get(ctx, request.NamespacedName, cfg)
		return cfg, err
	}

	It("protects a port config that a prepared port uses", func(ctx SpecContext) {
		setup(ctx, true, portConfig())
		mockOVS.EXPECT().ListPortsWithExternalID(mock.Anything, ovs.ExternalIDPortConfig).Return(nil, nil).Once()

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).NotTo(HaveOccurred())

		cfg, err := getPortConfig(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.Finalizers).To(ConsistOf(finalizer))
	})

	It("does not protect a port config that no port uses", func(ctx SpecContext) {
		setup(ctx, false, portConfig())
		mockOVS.EXPECT().ListPortsWithExternalID(mock.Anything, ovs.ExternalIDPortConfig).Return(nil, nil).Once()

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).NotTo(HaveOccurred())

		cfg, err := getPortConfig(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.Finalizers).To(BeEmpty())
	})

	It("keeps a deleted port config alive while a port still uses it", func(ctx SpecContext) {
		setup(ctx, true, portConfig(finalizer))
		Expect(fakeClient.Delete(ctx, portConfig())).To(Succeed())

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).NotTo(HaveOccurred())

		cfg, err := getPortConfig(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.DeletionTimestamp).NotTo(BeNil())
		Expect(cfg.Finalizers).To(ConsistOf(finalizer))
	})

	It("lets the deletion through once the last port is released", func(ctx SpecContext) {
		setup(ctx, false, portConfig(finalizer))
		Expect(fakeClient.Delete(ctx, portConfig())).To(Succeed())

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).NotTo(HaveOccurred())

		_, err = getPortConfig(ctx)
		Expect(apierrors.IsNotFound(err)).To(BeTrue())
	})

	It("does not protect a port config that is already being deleted", func(ctx SpecContext) {
		otherNode := portconfig.FinalizerForNode("worker-1")
		setup(ctx, true, portConfig(otherNode))
		// Another node holds it back, so the object survives the delete.
		Expect(fakeClient.Delete(ctx, portConfig())).To(Succeed())

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).NotTo(HaveOccurred())

		cfg, err := getPortConfig(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.Finalizers).To(ConsistOf(otherNode))
	})

	It("does nothing for a port config that no longer exists", func(ctx SpecContext) {
		setup(ctx, false)

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).NotTo(HaveOccurred())
	})

	It("reports a failure to apply the port config to the OVS ports", func(ctx SpecContext) {
		setup(ctx, false, portConfig())
		mockOVS.EXPECT().ListPortsWithExternalID(mock.Anything, ovs.ExternalIDPortConfig).
			Return(nil, apierrors.NewServiceUnavailable("ovsdb down")).Once()

		_, err := reconciler.Reconcile(ctx, request)
		Expect(err).To(MatchError(ContainSubstring("list ports with a port config")))
	})
})
