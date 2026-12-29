package controller

import (
	"context"
	"fmt"
	"slices"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "example.com/rollout-operator/api/v1alpha1"
	"example.com/rollout-operator/internal/cluster"
	"example.com/rollout-operator/internal/gate"
	"example.com/rollout-operator/internal/rollout"
)

// pollInterval is how often gates and pods are rechecked. Remote clusters are
// not watched, so this also bounds how late a change there is noticed.
const pollInterval = 30 * time.Second

// RolloutReconciler reconciles a Rollout object.
type RolloutReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Clusters cluster.Provider
	Metrics  gate.Querier
}

// +kubebuilder:rbac:groups=delivery.example.com,resources=rollouts,verbs=get;list;watch
// +kubebuilder:rbac:groups=delivery.example.com,resources=rollouts/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get

// Reconcile observes the current stage, takes at most one step and records it.
func (r *RolloutReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var ro v1alpha1.Rollout
	if err := r.Get(ctx, req.NamespacedName, &ro); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	st := &ro.Status

	// A new image restarts the rollout but keeps the known good images.
	if st.Image != ro.Spec.Image {
		st.Image, st.CurrentStage, st.Halted = ro.Spec.Image, 0, false
		st.BakeStartedAt, st.UnknownSince = nil, nil
		meta.RemoveStatusCondition(&st.Conditions, v1alpha1.ConditionHealthy)
	}
	if st.CurrentStage >= len(ro.Spec.Stages) {
		setCondition(&ro, v1alpha1.ConditionProgressing, metav1.ConditionFalse, "Completed", "all stages passed")
		return ctrl.Result{}, r.Status().Update(ctx, &ro)
	}

	stage := ro.Spec.Stages[st.CurrentStage]
	target, err := r.Clusters.For(ctx, ro.Namespace, stage.Target.KubeconfigSecret)
	if err != nil {
		return ctrl.Result{}, err
	}
	var dep appsv1.Deployment
	key := client.ObjectKey{Namespace: stage.Target.Namespace, Name: stage.Target.Deployment}
	if err := target.Get(ctx, key, &dep); err != nil {
		return ctrl.Result{}, err
	}
	i := slices.IndexFunc(dep.Spec.Template.Spec.Containers, func(c corev1.Container) bool {
		return c.Name == stage.Target.Container
	})
	if i < 0 {
		return ctrl.Result{}, fmt.Errorf("stage %s: no container %q", stage.Name, stage.Target.Container)
	}
	running := dep.Spec.Template.Spec.Containers[i].Image

	// Persist the rollback target before anything can change the cluster.
	stable := slices.IndexFunc(st.Stable, func(s v1alpha1.StableImage) bool { return s.Stage == stage.Name })
	if stable < 0 {
		st.Stable = append(st.Stable, v1alpha1.StableImage{Stage: stage.Name, Image: running})
		return ctrl.Result{RequeueAfter: time.Second}, r.Status().Update(ctx, &ro)
	}

	// Once halted, keep the cluster on its stable image until the spec changes.
	if st.Halted {
		return ctrl.Result{RequeueAfter: pollInterval}, setImage(ctx, target, &dep, i, st.Stable[stable].Image)
	}

	obs := observe(&dep, running == ro.Spec.Image)
	obs.Paused = ro.Spec.Paused
	a := ro.Spec.Approval
	obs.NeedsApproval = stage.RequireApproval && (a == nil || a.Stage != stage.Name || a.Image != ro.Spec.Image)
	if obs.Applied && obs.Ready {
		obs.Verdict = r.evaluate(ctx, &ro, stage)
		obs.Baked = st.BakeStartedAt != nil && time.Since(st.BakeStartedAt.Time) >= stage.BakeTime.Duration
	}

	step := rollout.Next(obs)
	progressing := metav1.ConditionTrue
	switch step {
	case rollout.Apply:
		st.BakeStartedAt = nil
		if err := setImage(ctx, target, &dep, i, ro.Spec.Image); err != nil {
			return ctrl.Result{}, err
		}
	case rollout.Rollback:
		// Record the halt first. The Halted branch above performs the rollback
		// and retries it until it succeeds.
		st.Halted, st.UnknownSince, progressing = true, nil, metav1.ConditionFalse
		setCondition(&ro, v1alpha1.ConditionHealthy, metav1.ConditionFalse, string(step), "stage "+stage.Name)
	case rollout.Promote:
		st.Stable[stable].Image = ro.Spec.Image
		st.CurrentStage++
		st.BakeStartedAt = nil
	case rollout.AwaitApproval, rollout.Paused:
		progressing = metav1.ConditionFalse
	}

	reason := string(step)
	if st.UnknownSince != nil && time.Since(st.UnknownSince.Time) > unknownDeadline(&ro) {
		reason, progressing = "NeedsAttention", metav1.ConditionFalse
	}
	setCondition(&ro, v1alpha1.ConditionProgressing, progressing, reason, "stage "+stage.Name)
	return ctrl.Result{RequeueAfter: pollInterval}, r.Status().Update(ctx, &ro)
}

func unknownDeadline(ro *v1alpha1.Rollout) time.Duration {
	if d := ro.Spec.UnknownDeadline; d != nil {
		return d.Duration
	}
	return 15 * time.Minute
}

// evaluate runs the stage's gates and updates the timers and Healthy condition.
func (r *RolloutReconciler) evaluate(ctx context.Context, ro *v1alpha1.Rollout, stage v1alpha1.Stage) gate.Verdict {
	verdicts := make([]gate.Verdict, 0, len(stage.Gates))
	for _, g := range stage.Gates {
		verdicts = append(verdicts, gate.Check(ctx, r.Metrics, g.Query, g.Max.AsApproximateFloat64()))
	}
	v := gate.Combine(verdicts)
	now := metav1.Now()
	switch v {
	case gate.Pass:
		ro.Status.UnknownSince = nil
		if ro.Status.BakeStartedAt == nil {
			ro.Status.BakeStartedAt = &now
		}
		setCondition(ro, v1alpha1.ConditionHealthy, metav1.ConditionTrue, "GatesPassing", "stage "+stage.Name)
	case gate.Unknown:
		ro.Status.BakeStartedAt = nil
		if ro.Status.UnknownSince == nil {
			ro.Status.UnknownSince = &now
		}
		setCondition(ro, v1alpha1.ConditionHealthy, metav1.ConditionUnknown, "NoVerdict", "stage "+stage.Name)
	}
	return v
}

// observe reads rollout health from the Deployment's own status.
func observe(d *appsv1.Deployment, applied bool) rollout.Observation {
	o := rollout.Observation{Applied: applied}
	s := d.Status
	if s.ObservedGeneration < d.Generation {
		return o // status still describes the previous spec
	}
	want := int32(1)
	if d.Spec.Replicas != nil {
		want = *d.Spec.Replicas
	}
	o.Ready = s.UpdatedReplicas == want && s.Replicas == want && s.AvailableReplicas == want
	for _, c := range s.Conditions {
		if c.Type == appsv1.DeploymentProgressing && c.Reason == "ProgressDeadlineExceeded" {
			o.DeployFailed = true
		}
	}
	return o
}

// setImage is idempotent: it does nothing when the image already matches.
func setImage(ctx context.Context, c client.Client, d *appsv1.Deployment, i int, image string) error {
	if d.Spec.Template.Spec.Containers[i].Image == image {
		return nil
	}
	patch := client.MergeFromWithOptions(d.DeepCopy(), client.MergeFromWithOptimisticLock{})
	d.Spec.Template.Spec.Containers[i].Image = image
	return c.Patch(ctx, d, patch)
}

func setCondition(ro *v1alpha1.Rollout, kind string, status metav1.ConditionStatus, reason, message string) {
	meta.SetStatusCondition(&ro.Status.Conditions, metav1.Condition{
		Type: kind, Status: status, Reason: reason, Message: message, ObservedGeneration: ro.Generation,
	})
}

// SetupWithManager sets up the controller with the Manager.
func (r *RolloutReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.Rollout{}).
		Named("rollout").
		Complete(r)
}
