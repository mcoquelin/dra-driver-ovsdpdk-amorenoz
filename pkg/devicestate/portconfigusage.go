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

package devicestate

import (
	"maps"
	"slices"
	"sync"

	dratypes "github.com/k8snetworkplumbingwg/dra-driver-ovsdpdk/pkg/types"
)

// portConfigUsage is the node-local index of which OvsDpdkPortConfig objects
// are used by which prepared ports. It is the authority for this node's
// finalizer: as long as a port config has at least one user here, the object
// must not be deleted.
//
// The index is in memory only; it is rebuilt from the prepared-claim store
// when the driver starts.
type portConfigUsage struct {
	mu sync.Mutex
	// byConfig maps a port config to the names of the OVS ports using it.
	byConfig map[dratypes.PortConfigRef]map[string]struct{}
}

func newPortConfigUsage() *portConfigUsage {
	return &portConfigUsage{
		byConfig: make(map[dratypes.PortConfigRef]map[string]struct{}),
	}
}

// add records portName as a user of ref. onFirst, when not nil, is called
// before the first user is recorded, and the entry is only added if it
// succeeds. It runs while the index is locked, so that a port config gains its
// finalizer before any port that depends on it exists.
func (u *portConfigUsage) add(ref dratypes.PortConfigRef, portName string, onFirst func() error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	ports := u.byConfig[ref]
	if len(ports) == 0 && onFirst != nil {
		if err := onFirst(); err != nil {
			return err
		}
	}
	if ports == nil {
		ports = make(map[string]struct{})
		u.byConfig[ref] = ports
	}
	ports[portName] = struct{}{}
	return nil
}

// remove drops portName as a user of ref. onLast, when not nil, is called
// after the last user is dropped, while the index is locked, so that the
// finalizer is only released once no port depends on the port config. The
// entry is dropped even if onLast fails; the port config controller retries
// the finalizer removal later.
func (u *portConfigUsage) remove(ref dratypes.PortConfigRef, portName string, onLast func() error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	ports := u.byConfig[ref]
	if _, ok := ports[portName]; !ok {
		return nil
	}
	delete(ports, portName)
	if len(ports) > 0 {
		return nil
	}

	delete(u.byConfig, ref)
	if onLast != nil {
		return onLast()
	}
	return nil
}

// sync calls fn with the current usage of ref while the index is locked, so
// that the decision it makes cannot race with a concurrent add or remove.
func (u *portConfigUsage) sync(ref dratypes.PortConfigRef, fn func(inUse bool) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return fn(len(u.byConfig[ref]) > 0)
}

// inUse reports whether ref has at least one user on this node.
func (u *portConfigUsage) inUse(ref dratypes.PortConfigRef) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.byConfig[ref]) > 0
}

// refs returns the port configs currently in use on this node.
func (u *portConfigUsage) refs() []dratypes.PortConfigRef {
	u.mu.Lock()
	defer u.mu.Unlock()
	return slices.Collect(maps.Keys(u.byConfig))
}
