package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	platformv1alpha1 "github.com/GavinDPinto/app-operator/api/v1alpha1"
)

// AppReconciler reconciles a App object
type AppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=platform.gavinpinto.ca,resources=apps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=platform.gavinpinto.ca,resources=apps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=platform.gavinpinto.ca,resources=apps/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=discovery.k8s.io,resources=endpointslices,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// Currently, it makes sure each App has a matching Deployment
func (r *AppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the App, and stop if it's gone
	var app platformv1alpha1.App
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Build the desired Deployment
	desiredDeployment := deploymentForApp(&app)

	// Look for the Deployment that EXISTS.
	var existingDeployment appsv1.Deployment
	err := r.Get(ctx, types.NamespacedName{
		Name:      desiredDeployment.Name,
		Namespace: desiredDeployment.Namespace,
	}, &existingDeployment)

	// If it doesn't exist, create it.
	if apierrors.IsNotFound(err) {
		if err := controllerutil.SetControllerReference(&app, desiredDeployment, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.Create(ctx, desiredDeployment); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("created Deployment", "name", desiredDeployment.Name, "namespace", desiredDeployment.Namespace)
	} else if err != nil {
		return ctrl.Result{}, err
	} else if syncDeployment(&existingDeployment, desiredDeployment) {
		// It exists but didn't match the App, so save the changes.
		if err := r.Update(ctx, &existingDeployment); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Updated Deployment", "deployment", existingDeployment.Name)
	}

	// Make sure the Service exists.
	desiredSvc := serviceForApp(&app)
	var existingSvc corev1.Service
	err = r.Get(ctx, client.ObjectKeyFromObject(desiredSvc), &existingSvc)
	if apierrors.IsNotFound(err) {
		if err := controllerutil.SetControllerReference(&app, desiredSvc, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.Create(ctx, desiredSvc); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("created Service", "name", desiredSvc.Name, "namespace", desiredSvc.Namespace)
	} else if err != nil {
		return ctrl.Result{}, err
	} else if syncService(&existingSvc, desiredSvc) {
		// It exists but didn't match the App, so save the changes.
		if err := r.Update(ctx, &existingSvc); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Updated Service", "service", existingSvc.Name)
	}

	// Report status back on the App.
	newStatus := app.Status.DeepCopy()
	newStatus.ReadyReplicas = existingDeployment.Status.ReadyReplicas
	newStatus.URL = fmt.Sprintf("http://%s.%s.svc.cluster.local", desiredSvc.Name, desiredSvc.Namespace)

	readyEndpoints, err := r.countReadyEndpoints(ctx, desiredSvc)
	if err != nil {
		return ctrl.Result{}, err
	}
	setConditions(&app, &existingDeployment, readyEndpoints, newStatus)

	if !equality.Semantic.DeepEqual(app.Status, *newStatus) {
		app.Status = *newStatus
		if err := r.Status().Update(ctx, &app); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("updated status", "readyReplicas", newStatus.ReadyReplicas)
	}

	return ctrl.Result{}, nil
}

const (
	conditionReady       = "Ready"
	conditionProgressing = "Progressing"
	conditionDegraded    = "Degraded"

	reasonProgressDeadlineExceeded = "ProgressDeadlineExceeded"
)

// countReadyEndpoints returns how many ready endpoints the Service has
// across its EndpointSlices.
func (r *AppReconciler) countReadyEndpoints(ctx context.Context, svc *corev1.Service) (int, error) {
	var slices discoveryv1.EndpointSliceList
	if err := r.List(ctx, &slices,
		client.InNamespace(svc.Namespace),
		client.MatchingLabels{discoveryv1.LabelServiceName: svc.Name},
	); err != nil {
		return 0, err
	}
	ready := 0
	for _, s := range slices.Items {
		for _, ep := range s.Endpoints {
			if ptr.Deref(ep.Conditions.Ready, false) {
				ready++
			}
		}
	}
	return ready, nil
}

// setConditions works out Ready, Degraded and Progressing for the App and
// writes them onto status.
func setConditions(app *platformv1alpha1.App, dep *appsv1.Deployment, readyEndpoints int, status *platformv1alpha1.AppStatus) {
	want := ptr.Deref(app.Spec.Replicas, 1)
	stuck, stuckMsg := rolloutStuck(dep)

	meta.SetStatusCondition(&status.Conditions, readyCondition(app, dep, want, readyEndpoints))
	meta.SetStatusCondition(&status.Conditions, degradedCondition(app, stuck, stuckMsg))
	meta.SetStatusCondition(&status.Conditions, progressingCondition(app, dep, want, stuck))
}

// rolloutStuck reports whether the Deployment hit its progress deadline.
func rolloutStuck(dep *appsv1.Deployment) (bool, string) {
	for _, c := range dep.Status.Conditions {
		if c.Type == appsv1.DeploymentProgressing && c.Status == corev1.ConditionFalse && c.Reason == reasonProgressDeadlineExceeded {
			return true, c.Message
		}
	}
	return false, ""
}

func readyCondition(app *platformv1alpha1.App, dep *appsv1.Deployment, want int32, readyEndpoints int) metav1.Condition {
	cond := metav1.Condition{Type: conditionReady, ObservedGeneration: app.Generation}
	switch {
	case dep.Status.ReadyReplicas != want:
		cond.Status = metav1.ConditionFalse
		cond.Reason = "ReplicasNotReady"
		cond.Message = fmt.Sprintf("%d/%d replicas ready", dep.Status.ReadyReplicas, want)
	case readyEndpoints == 0:
		cond.Status = metav1.ConditionFalse
		cond.Reason = "NoReadyEndpoints"
		cond.Message = "Service has no ready endpoints"
	default:
		cond.Status = metav1.ConditionTrue
		cond.Reason = "AllReplicasReady"
		cond.Message = fmt.Sprintf("%d/%d replicas ready and reachable", dep.Status.ReadyReplicas, want)
	}
	return cond
}

func degradedCondition(app *platformv1alpha1.App, stuck bool, stuckMsg string) metav1.Condition {
	cond := metav1.Condition{Type: conditionDegraded, ObservedGeneration: app.Generation}
	if stuck {
		cond.Status = metav1.ConditionTrue
		cond.Reason = reasonProgressDeadlineExceeded
		cond.Message = stuckMsg
	} else {
		cond.Status = metav1.ConditionFalse
		cond.Reason = "AsExpected"
		cond.Message = "No problems found"
	}
	return cond
}

func progressingCondition(app *platformv1alpha1.App, dep *appsv1.Deployment, want int32, stuck bool) metav1.Condition {
	cond := metav1.Condition{Type: conditionProgressing, ObservedGeneration: app.Generation}
	rollingOut := dep.Generation != dep.Status.ObservedGeneration ||
		dep.Status.UpdatedReplicas != want ||
		dep.Status.ReadyReplicas != want
	switch {
	case stuck:
		cond.Status = metav1.ConditionFalse
		cond.Reason = reasonProgressDeadlineExceeded
		cond.Message = "Rollout stopped making progress"
	case rollingOut:
		cond.Status = metav1.ConditionTrue
		cond.Reason = "RollingOut"
		cond.Message = fmt.Sprintf("%d/%d replicas updated", dep.Status.UpdatedReplicas, want)
	default:
		cond.Status = metav1.ConditionFalse
		cond.Reason = "RolloutComplete"
		cond.Message = "Deployment is up to date"
	}
	return cond
}

// labelsForApp returns the labels that tie an App's pods and Service together.
func labelsForApp(app *platformv1alpha1.App) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name": app.Name,
	}
}

// deploymentForApp builds the Deployment we want for this App.
func deploymentForApp(app *platformv1alpha1.App) *appsv1.Deployment {
	labels := labelsForApp(app)

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: app.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  "app",
						Image: app.Spec.Image,
						Ports: []corev1.ContainerPort{{
							ContainerPort: ptr.Deref(app.Spec.Port, 8080),
						}},
					}},
				},
			},
		},
	}
}

// syncDeployment copies the fields the App controls from desired onto existing.
// It reports whether anything changed.
func syncDeployment(existing, desired *appsv1.Deployment) bool {
	before := existing.DeepCopy()

	existing.Spec.Replicas = desired.Spec.Replicas
	existing.Spec.Template.Spec.Containers[0].Image = desired.Spec.Template.Spec.Containers[0].Image
	existing.Spec.Template.Spec.Containers[0].Ports[0].ContainerPort = desired.Spec.Template.Spec.Containers[0].Ports[0].ContainerPort

	return !equality.Semantic.DeepEqual(before.Spec, existing.Spec)
}

// serviceForApp builds the Service we want this for this App.
func serviceForApp(app *platformv1alpha1.App) *corev1.Service {
	labels := labelsForApp(app)

	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Ports: []corev1.ServicePort{{
				Name:       "http",
				Port:       80,
				TargetPort: intstr.FromInt32(ptr.Deref(app.Spec.Port, 8080)),
			}},
		},
	}
}

// syncService copies the fields the App controls from desired onto existing.
// It reports whether anything changed.
func syncService(existing, desired *corev1.Service) bool {
	before := existing.DeepCopy()

	existing.Spec.Selector = desired.Spec.Selector
	existing.Spec.Ports[0].TargetPort = desired.Spec.Ports[0].TargetPort

	return !equality.Semantic.DeepEqual(before.Spec, existing.Spec)
}

// SetupWithManager sets up the controller with the Manager.
func (r *AppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&platformv1alpha1.App{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Watches(&discoveryv1.EndpointSlice{}, handler.EnqueueRequestsFromMapFunc(
			func(ctx context.Context, obj client.Object) []reconcile.Request {
				name, ok := obj.GetLabels()[discoveryv1.LabelServiceName]
				if !ok {
					return nil
				}
				return []reconcile.Request{{NamespacedName: types.NamespacedName{
					Name: name, Namespace: obj.GetNamespace(),
				}}}
			})).
		Named("app").
		Complete(r)
}
