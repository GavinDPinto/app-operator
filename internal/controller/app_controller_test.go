package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	platformv1alpha1 "github.com/GavinDPinto/app-operator/api/v1alpha1"
)

var _ = Describe("App Controller", func() {
	Context("When reconciling a resource", func() {
		const (
			resourceName      = "test-resource"
			resourceNamespace = "default"
		)

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: resourceNamespace,
		}
		app := &platformv1alpha1.App{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind App")
			err := k8sClient.Get(ctx, typeNamespacedName, app)
			if err != nil && errors.IsNotFound(err) {
				resource := &platformv1alpha1.App{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: resourceNamespace,
					},
					Spec: platformv1alpha1.AppSpec{
						Image: "hello-web:v2",
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &platformv1alpha1.App{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance App")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &AppReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking that a Deployment was created from the App")
			var dep appsv1.Deployment
			Expect(k8sClient.Get(ctx, typeNamespacedName, &dep)).To(Succeed())
			containers := dep.Spec.Template.Spec.Containers
			Expect(containers).To(HaveLen(1))
			Expect(containers[0].Image).To(Equal("hello-web:v2"))
			Expect(containers[0].Ports[0].ContainerPort).To(Equal(int32(8080)))
			Expect(*dep.Spec.Replicas).To(Equal(int32(1)))
			Expect(dep.OwnerReferences).To(HaveLen(1))
			Expect(dep.OwnerReferences[0].Kind).To(Equal("App"))
			Expect(*dep.OwnerReferences[0].Controller).To(BeTrue())

			By("checking that a Service was created for the App")
			var svc corev1.Service
			Expect(k8sClient.Get(ctx, typeNamespacedName, &svc)).To(Succeed())
			Expect(svc.Spec.Selector).To(Equal(dep.Spec.Template.Labels))
			Expect(svc.Spec.Ports).To(HaveLen(1))
			Expect(svc.Spec.Ports[0].Port).To(Equal(int32(80)))
			Expect(svc.Spec.Ports[0].TargetPort.IntValue()).To(Equal(8080))
			Expect(svc.OwnerReferences).To(HaveLen(1))
			Expect(svc.OwnerReferences[0].Kind).To(Equal("App"))
			Expect(*svc.OwnerReferences[0].Controller).To(BeTrue())

			By("checking the App's status")
			var updated platformv1alpha1.App
			Expect(k8sClient.Get(ctx, typeNamespacedName, &updated)).To(Succeed())
			Expect(updated.Status.URL).To(Equal("http://test-resource.default.svc.cluster.local"))
			Expect(updated.Status.ReadyReplicas).To(Equal(int32(0)))

			By("changing the App's image and replicas")
			updated.Spec.Image = "hello-web:v3"
			updated.Spec.Replicas = new(int32(3))
			Expect(k8sClient.Update(ctx, &updated)).To(Succeed())

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(k8sClient.Get(ctx, typeNamespacedName, &dep)).To(Succeed())
			Expect(dep.Spec.Template.Spec.Containers[0].Image).To(Equal("hello-web:v3"))
			Expect(*dep.Spec.Replicas).To(Equal(int32(3)))

			By("scaling the Deployment by hand")
			dep.Spec.Replicas = new(int32(5))
			Expect(k8sClient.Update(ctx, &dep)).To(Succeed())

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking replicas went back to what the App says")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &dep)).To(Succeed())
			Expect(*dep.Spec.Replicas).To(Equal(int32(3)))

			By("breaking the Service selector by hand")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &svc)).To(Succeed())
			svc.Spec.Selector = map[string]string{"app.kubernetes.io/name": "wrong"}
			Expect(k8sClient.Update(ctx, &svc)).To(Succeed())

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the selector was restored")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &svc)).To(Succeed())
			Expect(svc.Spec.Selector).To(Equal(dep.Spec.Template.Labels))

			By("changing the App's port")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &updated)).To(Succeed())
			updated.Spec.Port = new(int32(9090))
			Expect(k8sClient.Update(ctx, &updated)).To(Succeed())

			_, err = controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("checking the container port and targetPort both moved")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &dep)).To(Succeed())
			Expect(dep.Spec.Template.Spec.Containers[0].Ports[0].ContainerPort).To(Equal(int32(9090)))
			Expect(k8sClient.Get(ctx, typeNamespacedName, &svc)).To(Succeed())
			Expect(svc.Spec.Ports[0].Port).To(Equal(int32(80)))
			Expect(svc.Spec.Ports[0].TargetPort.IntValue()).To(Equal(9090))

			reconcileOnce := func() {
				_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
					NamespacedName: typeNamespacedName,
				})
				Expect(err).NotTo(HaveOccurred())
			}
			readyCondition := func() *metav1.Condition {
				var a platformv1alpha1.App
				Expect(k8sClient.Get(ctx, typeNamespacedName, &a)).To(Succeed())
				return meta.FindStatusCondition(a.Status.Conditions, "Ready")
			}

			By("checking Ready is False while no pods are ready")
			cond := readyCondition()
			Expect(cond).NotTo(BeNil())
			Expect(cond.Status).To(Equal(metav1.ConditionFalse))
			Expect(cond.Reason).To(Equal("ReplicasNotReady"))

			By("faking all pods ready, with no endpoints yet")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &dep)).To(Succeed())
			dep.Status.Replicas = 3
			dep.Status.UpdatedReplicas = 3
			dep.Status.ReadyReplicas = 3
			dep.Status.ObservedGeneration = dep.Generation
			Expect(k8sClient.Status().Update(ctx, &dep)).To(Succeed())
			reconcileOnce()

			cond = readyCondition()
			Expect(cond.Status).To(Equal(metav1.ConditionFalse))
			Expect(cond.Reason).To(Equal("NoReadyEndpoints"))

			By("adding a ready endpoint for the Service")
			slice := &discoveryv1.EndpointSlice{
				ObjectMeta: metav1.ObjectMeta{
					Name:      resourceName + "-abc",
					Namespace: resourceNamespace,
					Labels:    map[string]string{discoveryv1.LabelServiceName: resourceName},
				},
				AddressType: discoveryv1.AddressTypeIPv4,
				Endpoints: []discoveryv1.Endpoint{{
					Addresses:  []string{"10.0.0.1"},
					Conditions: discoveryv1.EndpointConditions{Ready: new(true)},
				}},
			}
			Expect(k8sClient.Create(ctx, slice)).To(Succeed())
			reconcileOnce()

			cond = readyCondition()
			Expect(cond.Status).To(Equal(metav1.ConditionTrue))
			Expect(cond.Reason).To(Equal("AllReplicasReady"))
			Expect(cond.ObservedGeneration).To(Equal(updated.Generation))

			By("checking Progressing and Degraded once the rollout is done")
			var a platformv1alpha1.App
			Expect(k8sClient.Get(ctx, typeNamespacedName, &a)).To(Succeed())
			Expect(meta.FindStatusCondition(a.Status.Conditions, "Progressing").Reason).To(Equal("RolloutComplete"))
			Expect(meta.IsStatusConditionFalse(a.Status.Conditions, "Degraded")).To(BeTrue())

			By("faking a stuck rollout")
			Expect(k8sClient.Get(ctx, typeNamespacedName, &dep)).To(Succeed())
			dep.Status.Conditions = []appsv1.DeploymentCondition{{
				Type:    appsv1.DeploymentProgressing,
				Status:  corev1.ConditionFalse,
				Reason:  "ProgressDeadlineExceeded",
				Message: "ReplicaSet has timed out progressing",
			}}
			Expect(k8sClient.Status().Update(ctx, &dep)).To(Succeed())
			reconcileOnce()

			Expect(k8sClient.Get(ctx, typeNamespacedName, &a)).To(Succeed())
			Expect(meta.IsStatusConditionTrue(a.Status.Conditions, "Degraded")).To(BeTrue())
			Expect(meta.FindStatusCondition(a.Status.Conditions, "Progressing").Reason).To(Equal("ProgressDeadlineExceeded"))
		})
	})
})
