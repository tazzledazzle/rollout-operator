/*
Copyright 2026.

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

package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	v1alpha1 "example.com/rollout-operator/api/v1alpha1"
	"example.com/rollout-operator/internal/gate"
)

// sameCluster stands in for a remote cluster by returning the test cluster.
type sameCluster struct{}

func (sameCluster) For(context.Context, string, string) (client.Client, error) {
	return k8sClient, nil
}

var _ = Describe("Rollout Controller", func() {
	It("records the rollback image before deploying the new one", func() {
		ctx := context.Background()
		key := types.NamespacedName{Name: "web", Namespace: "default"}
		labels := map[string]string{"app": "web"}
		Expect(k8sClient.Create(ctx, &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: appsv1.DeploymentSpec{
				Selector: &metav1.LabelSelector{MatchLabels: labels},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: labels},
					Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "web:v1"}}},
				},
			},
		})).To(Succeed())
		Expect(k8sClient.Create(ctx, &v1alpha1.Rollout{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: v1alpha1.RolloutSpec{
				Image: "web:v2",
				Stages: []v1alpha1.Stage{{
					Name: "a",
					Target: v1alpha1.Target{
						KubeconfigSecret: "a", Namespace: "default", Deployment: "web", Container: "app",
					},
					Gates: []v1alpha1.Gate{{Name: "errors", Query: "vector(0)", Max: resource.MustParse("1")}},
				}},
			},
		})).To(Succeed())

		r := &RolloutReconciler{Client: k8sClient, Clusters: sameCluster{}, Metrics: gate.NoData{}}
		image := func() string {
			var d appsv1.Deployment
			Expect(k8sClient.Get(ctx, key, &d)).To(Succeed())
			return d.Spec.Template.Spec.Containers[0].Image
		}

		_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		var ro v1alpha1.Rollout
		Expect(k8sClient.Get(ctx, key, &ro)).To(Succeed())
		Expect(ro.Status.Stable).To(ConsistOf(v1alpha1.StableImage{Stage: "a", Image: "web:v1"}))
		Expect(image()).To(Equal("web:v1"))

		_, err = r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
		Expect(err).NotTo(HaveOccurred())
		Expect(image()).To(Equal("web:v2"))
	})
})
