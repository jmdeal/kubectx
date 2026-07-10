// Copyright 2021 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"

	"github.com/ahmetb/kubectx/internal/env"
	"github.com/ahmetb/kubectx/internal/kubeconfig"
)

// queryClusterARNs returns a namespace->clusterARN map derived from the
// installations described by "*Controller" custom resources (e.g. a
// KarpenterController with a spec.clusterARN field).
//
// This is a best-effort enrichment for the namespace listing: any failure
// (no such CRDs registered, RBAC denied, cluster unreachable, etc.) results in
// an empty map with no error so that callers transparently fall back to plain
// namespace names.
func queryClusterARNs(kc *kubeconfig.Kubeconfig) map[string]string {
	// Test hook mirroring _MOCK_NAMESPACES in list.go/switch.go.
	if os.Getenv("_MOCK_CLUSTER_ARNS") != "" {
		return map[string]string{"ns1": "arn:aws:eks:us-west-2:000000000000:cluster/demo"}
	}

	cfg, err := restConfig(kc)
	if err != nil {
		debugf("clusterARN lookup: failed to build rest config: %v", err)
		return nil
	}

	disco, err := discovery.NewDiscoveryClientForConfig(cfg)
	if err != nil {
		debugf("clusterARN lookup: failed to build discovery client: %v", err)
		return nil
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		debugf("clusterARN lookup: failed to build dynamic client: %v", err)
		return nil
	}

	gvrs := controllerResources(disco)
	if len(gvrs) == 0 {
		return nil
	}

	out := make(map[string]string)
	for _, gvr := range gvrs {
		collectClusterARNs(dyn, gvr, out)
	}
	return out
}

// controllerResources discovers namespaced, listable custom resources whose
// Kind ends in "Controller". The non-empty group requirement excludes the core
// v1 ReplicationController, leaving only CRDs such as KarpenterController.
func controllerResources(disco discovery.DiscoveryInterface) []schema.GroupVersionResource {
	lists, err := disco.ServerPreferredNamespacedResources()
	// ServerPreferredNamespacedResources may return partial results alongside
	// an error (e.g. an unavailable aggregated API); use whatever we got.
	if err != nil {
		debugf("clusterARN lookup: partial discovery results: %v", err)
	}

	var gvrs []schema.GroupVersionResource
	for _, list := range lists {
		if list == nil {
			continue
		}
		gv, err := schema.ParseGroupVersion(list.GroupVersion)
		if err != nil || gv.Group == "" {
			continue
		}
		for _, r := range list.APIResources {
			if !strings.HasSuffix(r.Kind, "Controller") {
				continue
			}
			if !canList(r.Verbs) {
				continue
			}
			gvrs = append(gvrs, gv.WithResource(r.Name))
		}
	}
	return gvrs
}

// collectClusterARNs lists all instances of gvr across namespaces and records
// each namespace's spec.clusterARN. It never overwrites an existing entry, so
// the first controller resource carrying a clusterARN for a given namespace
// wins.
func collectClusterARNs(dyn dynamic.Interface, gvr schema.GroupVersionResource, out map[string]string) {
	var next string
	for {
		list, err := dyn.Resource(gvr).List(context.Background(), metav1.ListOptions{
			Limit:    500,
			Continue: next,
		})
		if err != nil {
			debugf("clusterARN lookup: failed to list %s: %v", gvr.String(), err)
			return
		}
		for i := range list.Items {
			it := &list.Items[i]
			ns := it.GetNamespace()
			if ns == "" {
				continue
			}
			if _, ok := out[ns]; ok {
				continue
			}
			arn, found, err := unstructured.NestedString(it.Object, "spec", "clusterARN")
			if err != nil || !found || arn == "" {
				continue
			}
			out[ns] = arn
		}
		next = list.GetContinue()
		if next == "" {
			return
		}
	}
}

func canList(verbs metav1.Verbs) bool {
	for _, v := range verbs {
		if v == "list" {
			return true
		}
	}
	return false
}

// debugf logs to stderr only when the debug env var is set, matching the
// verbose-logging convention used elsewhere in the CLI.
func debugf(format string, args ...any) {
	if _, ok := os.LookupEnv(env.EnvDebug); ok {
		fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
	}
}
