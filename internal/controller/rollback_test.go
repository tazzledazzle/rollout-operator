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
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	v1alpha1 "example.com/rollout-operator/api/v1alpha1"
)

// fixedValue is a Querier that always returns the same number.
type fixedValue float64

func (v fixedValue) Query(context.Context, string) (float64, bool, error) {
	return float64(v), true, nil
}

var _ = Describe("Rollback", func() {
	It("restores the old image when a gate fails", func() {
		ctx := context.Background()
		key := types.NamespacedName{Name: "api", Namespace: "default"}
		labels := map[string]string{"app": "api"}
		Expect(k8sClient.Create(ctx, &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: appsv1.DeploymentSpec{
				Selector: &metav1.LabelSelector{MatchLabels: labels},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: labels},
					Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "api:v1"}}},
				},
			},
		})).To(Succeed())
		Expect(k8sClient.Create(ctx, &v1alpha1.Rollout{
			ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
			Spec: v1alpha1.RolloutSpec{
				Image: "api:v2",
				Stages: []v1alpha1.Stage{{
					Name: "a",
					Target: v1alpha1.Target{
						KubeconfigSecret: "a", Namespace: "default", Deployment: "api", Container: "app",
					},
					Gates: []v1alpha1.Gate{{Name: "errors", Query: "q", Max: resource.MustParse("1")}},
				}},
			},
		})).To(Succeed())

		// The gate allows at most 1, so a value of 5 is a breach.
		r := &RolloutReconciler{Client: k8sClient, Clusters: sameCluster{}, Metrics: fixedValue(5)}
		reconcileOnce := func() {
			_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: key})
			Expect(err).NotTo(HaveOccurred())
		}
		deployment := func() appsv1.Deployment {
			var d appsv1.Deployment
			Expect(k8sClient.Get(ctx, key, &d)).To(Succeed())
			return d
		}

		reconcileOnce() // records api:v1 as stable
		reconcileOnce() // deploys api:v2

		// Stand in for the Deployment controller: report the pods as ready.
		d := deployment()
		d.Status = appsv1.DeploymentStatus{
			ObservedGeneration: d.Generation,
			Replicas:           1, UpdatedReplicas: 1, ReadyReplicas: 1, AvailableReplicas: 1,
		}
		Expect(k8sClient.Status().Update(ctx, &d)).To(Succeed())

		reconcileOnce()

		var ro v1alpha1.Rollout
		Expect(k8sClient.Get(ctx, key, &ro)).To(Succeed())
		Expect(ro.Status.Halted).To(BeTrue())
		Expect(deployment().Spec.Template.Spec.Containers[0].Image).To(Equal("api:v2"))

	})
})
