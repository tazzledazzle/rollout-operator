package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Condition types.
const (
	// ConditionProgressing is False when the rollout is waiting on a person or finished.
	ConditionProgressing = "Progressing"
	// ConditionHealthy carries the latest gate verdict: True, False or Unknown.
	ConditionHealthy = "Healthy"
)

// RolloutSpec is the desired state of a Rollout.
type RolloutSpec struct {
	// image is the release to promote.
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`

	// stages run in order, one target cluster each, so capacity, labels and
	// gates can differ per cluster.
	// +kubebuilder:validation:MinItems=1
	// +listType=map
	// +listMapKey=name
	Stages []Stage `json:"stages"`

	// paused stops new deploys and promotion, but not rollback.
	// +optional
	Paused bool `json:"paused,omitempty"`

	// approval unlocks one stage of one image, so it cannot carry over to a later release.
	// +optional
	Approval *Approval `json:"approval,omitempty"`

	// unknownDeadline is how long gates may return no verdict before the rollout asks for help.
	// +kubebuilder:default="15m"
	// +optional
	UnknownDeadline *metav1.Duration `json:"unknownDeadline,omitempty"`
}

// Stage deploys the image to one cluster and gates it.
type Stage struct {
	Name   string `json:"name"`
	Target Target `json:"target"`
	// +kubebuilder:validation:MinItems=1
	Gates    []Gate          `json:"gates"`
	BakeTime metav1.Duration `json:"bakeTime"`
	// +optional
	RequireApproval bool `json:"requireApproval,omitempty"`
}

// Target is a Deployment container in a remote cluster.
type Target struct {
	// kubeconfigSecret is a Secret in the Rollout's namespace with a "kubeconfig" key.
	KubeconfigSecret string `json:"kubeconfigSecret"`
	Namespace        string `json:"namespace"`
	Deployment       string `json:"deployment"`
	Container        string `json:"container"`
}

// Gate passes while the query result is at or below max.
type Gate struct {
	Name string `json:"name"`
	// query is PromQL that returns a single value.
	Query string `json:"query"`
	// max is a quoted decimal such as "0.01".
	Max resource.Quantity `json:"max"`
}

// Approval names the stage and image a person approved.
type Approval struct {
	Stage string `json:"stage"`
	Image string `json:"image"`
}

// RolloutStatus is what the controller must remember across restarts.
type RolloutStatus struct {
	// image is the release the fields below refer to.
	// +optional
	Image string `json:"image,omitempty"`
	// +optional
	CurrentStage int `json:"currentStage,omitempty"`
	// +optional
	BakeStartedAt *metav1.Time `json:"bakeStartedAt,omitempty"`
	// +optional
	UnknownSince *metav1.Time `json:"unknownSince,omitempty"`
	// halted is set after a failed gate and cleared only by a new image.
	// +optional
	Halted bool `json:"halted,omitempty"`
	// stable is the last image known good on each stage, used for rollback.
	// +listType=map
	// +listMapKey=stage
	// +optional
	Stable []StableImage `json:"stable,omitempty"`
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// StableImage is the rollback target for one stage.
type StableImage struct {
	Stage string `json:"stage"`
	Image string `json:"image"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Stage",type=integer,JSONPath=`.status.currentStage`
// +kubebuilder:printcolumn:name="Progressing",type=string,JSONPath=`.status.conditions[?(@.type=="Progressing")].reason`
// +kubebuilder:printcolumn:name="Healthy",type=string,JSONPath=`.status.conditions[?(@.type=="Healthy")].status`

// Rollout is the Schema for the rollouts API.
type Rollout struct {
	metav1.TypeMeta `json:",inline"`
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`
	// +required
	Spec RolloutSpec `json:"spec"`
	// +optional
	Status RolloutStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// RolloutList contains a list of Rollout.
type RolloutList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Rollout `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Rollout{}, &RolloutList{})
		return nil
	})
}
