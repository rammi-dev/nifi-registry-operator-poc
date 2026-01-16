package controller

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	nifiregistryv1alpha1 "github.com/bbr-solution/nifi-registry-operator/api/v1alpha1"
)

const (
	finalizerName = "nifiregistry.bbr-solution.com/finalizer"
	appName       = "nifi-registry"
)

// NifiRegistryReconciler reconciles a NifiRegistry object
type NifiRegistryReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=nifiregistry.bbr-solution.com,resources=nifiregistries,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=nifiregistry.bbr-solution.com,resources=nifiregistries/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=nifiregistry.bbr-solution.com,resources=nifiregistries/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

// Reconcile is part of the main kubernetes reconciliation loop
func (r *NifiRegistryReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the NifiRegistry instance
	nifiRegistry := &nifiregistryv1alpha1.NifiRegistry{}
	if err := r.Get(ctx, req.NamespacedName, nifiRegistry); err != nil {
		if errors.IsNotFound(err) {
			logger.Info("NifiRegistry resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get NifiRegistry")
		return ctrl.Result{}, err
	}

	// Check if the resource is being deleted
	if !nifiRegistry.ObjectMeta.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(nifiRegistry, finalizerName) {
			// Run finalization logic
			if err := r.finalizeNifiRegistry(ctx, nifiRegistry); err != nil {
				return ctrl.Result{}, err
			}

			// Remove finalizer
			controllerutil.RemoveFinalizer(nifiRegistry, finalizerName)
			if err := r.Update(ctx, nifiRegistry); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(nifiRegistry, finalizerName) {
		controllerutil.AddFinalizer(nifiRegistry, finalizerName)
		if err := r.Update(ctx, nifiRegistry); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile ConfigMap
	if err := r.reconcileConfigMap(ctx, nifiRegistry); err != nil {
		logger.Error(err, "Failed to reconcile ConfigMap")
		r.Recorder.Event(nifiRegistry, corev1.EventTypeWarning, "ConfigMapFailed", err.Error())
		return ctrl.Result{}, err
	}

	// Reconcile Service
	if err := r.reconcileService(ctx, nifiRegistry); err != nil {
		logger.Error(err, "Failed to reconcile Service")
		r.Recorder.Event(nifiRegistry, corev1.EventTypeWarning, "ServiceFailed", err.Error())
		return ctrl.Result{}, err
	}

	// Reconcile StatefulSet
	if err := r.reconcileStatefulSet(ctx, nifiRegistry); err != nil {
		logger.Error(err, "Failed to reconcile StatefulSet")
		r.Recorder.Event(nifiRegistry, corev1.EventTypeWarning, "StatefulSetFailed", err.Error())
		return ctrl.Result{}, err
	}

	// Update status
	if err := r.updateStatus(ctx, nifiRegistry); err != nil {
		logger.Error(err, "Failed to update status")
		return ctrl.Result{}, err
	}

	// Requeue after 30 seconds to check status
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

// reconcileConfigMap creates or updates the ConfigMap for NiFi Registry
func (r *NifiRegistryReconciler) reconcileConfigMap(ctx context.Context, nifiRegistry *nifiregistryv1alpha1.NifiRegistry) error {
	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      nifiRegistry.Name + "-config",
			Namespace: nifiRegistry.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, configMap, func() error {
		// Set NifiRegistry as owner
		if err := controllerutil.SetControllerReference(nifiRegistry, configMap, r.Scheme); err != nil {
			return err
		}

		// Build properties
		properties := r.buildProperties(nifiRegistry)
		configMap.Data = map[string]string{
			"nifi-registry.properties": properties,
		}

		return nil
	})

	if err != nil {
		return err
	}

	if op != controllerutil.OperationResultNone {
		log.FromContext(ctx).Info("ConfigMap reconciled", "operation", op)
		r.Recorder.Event(nifiRegistry, corev1.EventTypeNormal, "ConfigMapReconciled", fmt.Sprintf("ConfigMap %s", op))
	}

	return nil
}

// buildProperties builds the nifi-registry.properties content
func (r *NifiRegistryReconciler) buildProperties(nifiRegistry *nifiregistryv1alpha1.NifiRegistry) string {
	properties := `# NiFi Registry Properties
nifi.registry.web.http.host=0.0.0.0
nifi.registry.web.http.port=18080

# Database configuration
`
	if nifiRegistry.Spec.Database != nil && nifiRegistry.Spec.Database.Type == "postgres" {
		properties += fmt.Sprintf(`nifi.registry.db.url=jdbc:postgresql://%s:%d/%s
nifi.registry.db.driver.class=org.postgresql.Driver
nifi.registry.db.driver.directory=/opt/nifi-registry/nifi-registry-current/ext
nifi.registry.db.username=${NIFI_REGISTRY_DB_USERNAME}
nifi.registry.db.password=${NIFI_REGISTRY_DB_PASSWORD}
`,
			nifiRegistry.Spec.Database.Host,
			nifiRegistry.Spec.Database.Port,
			nifiRegistry.Spec.Database.Name,
		)
	} else {
		properties += `# H2 Database (default)
nifi.registry.db.url=jdbc:h2:./database/nifi-registry
nifi.registry.db.driver.class=org.h2.Driver
nifi.registry.db.driver.directory=
`
	}

	// Add custom properties
	for key, value := range nifiRegistry.Spec.Properties {
		properties += fmt.Sprintf("%s=%s\n", key, value)
	}

	return properties
}

// reconcileService creates or updates the Service for NiFi Registry
func (r *NifiRegistryReconciler) reconcileService(ctx context.Context, nifiRegistry *nifiregistryv1alpha1.NifiRegistry) error {
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      nifiRegistry.Name,
			Namespace: nifiRegistry.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
		// Set NifiRegistry as owner
		if err := controllerutil.SetControllerReference(nifiRegistry, service, r.Scheme); err != nil {
			return err
		}

		// Set service type
		serviceType := corev1.ServiceTypeClusterIP
		if nifiRegistry.Spec.ServiceType != "" {
			serviceType = nifiRegistry.Spec.ServiceType
		}

		port := int32(18080)
		if nifiRegistry.Spec.Port != 0 {
			port = nifiRegistry.Spec.Port
		}

		service.Spec = corev1.ServiceSpec{
			Type: serviceType,
			Selector: map[string]string{
				"app": appName,
				"nifiregistry": nifiRegistry.Name,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Port:       port,
					TargetPort: intstr.FromInt(18080),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		}

		return nil
	})

	if err != nil {
		return err
	}

	if op != controllerutil.OperationResultNone {
		log.FromContext(ctx).Info("Service reconciled", "operation", op)
		r.Recorder.Event(nifiRegistry, corev1.EventTypeNormal, "ServiceReconciled", fmt.Sprintf("Service %s", op))
	}

	return nil
}

// reconcileStatefulSet creates or updates the StatefulSet for NiFi Registry
func (r *NifiRegistryReconciler) reconcileStatefulSet(ctx context.Context, nifiRegistry *nifiregistryv1alpha1.NifiRegistry) error {
	statefulSet := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      nifiRegistry.Name,
			Namespace: nifiRegistry.Namespace,
		},
	}

	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, statefulSet, func() error {
		// Set NifiRegistry as owner
		if err := controllerutil.SetControllerReference(nifiRegistry, statefulSet, r.Scheme); err != nil {
			return err
		}

		replicas := int32(1)
		if nifiRegistry.Spec.Replicas != 0 {
			replicas = nifiRegistry.Spec.Replicas
		}

		labels := map[string]string{
			"app": appName,
			"nifiregistry": nifiRegistry.Name,
		}

		// Merge user-provided labels
		for k, v := range nifiRegistry.Spec.PodLabels {
			labels[k] = v
		}

		statefulSet.Spec = appsv1.StatefulSetSpec{
			ServiceName: nifiRegistry.Name,
			Replicas:    &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": appName,
					"nifiregistry": nifiRegistry.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      labels,
					Annotations: nifiRegistry.Spec.PodAnnotations,
				},
				Spec: r.buildPodSpec(nifiRegistry),
			},
			VolumeClaimTemplates: r.buildVolumeClaimTemplates(nifiRegistry),
		}

		return nil
	})

	if err != nil {
		return err
	}

	if op != controllerutil.OperationResultNone {
		log.FromContext(ctx).Info("StatefulSet reconciled", "operation", op)
		r.Recorder.Event(nifiRegistry, corev1.EventTypeNormal, "StatefulSetReconciled", fmt.Sprintf("StatefulSet %s", op))
	}

	return nil
}

// buildPodSpec builds the pod specification
func (r *NifiRegistryReconciler) buildPodSpec(nifiRegistry *nifiregistryv1alpha1.NifiRegistry) corev1.PodSpec {
	imagePullPolicy := corev1.PullIfNotPresent
	if nifiRegistry.Spec.ImagePullPolicy != "" {
		imagePullPolicy = nifiRegistry.Spec.ImagePullPolicy
	}

	podSpec := corev1.PodSpec{
		Containers: []corev1.Container{
			{
				Name:            appName,
				Image:           nifiRegistry.Spec.Image,
				ImagePullPolicy: imagePullPolicy,
				Ports: []corev1.ContainerPort{
					{
						Name:          "http",
						ContainerPort: 18080,
						Protocol:      corev1.ProtocolTCP,
					},
				},
				VolumeMounts: []corev1.VolumeMount{
					{
						Name:      "flow-storage",
						MountPath: "/opt/nifi-registry/nifi-registry-current/flow_storage",
					},
					{
						Name:      "config",
						MountPath: "/opt/nifi-registry/nifi-registry-current/conf/templates/nifi-registry.properties",
						SubPath:   "nifi-registry.properties",
					},
				},
				Resources: nifiRegistry.Spec.Resources,
			},
		},
		Volumes: []corev1.Volume{
			{
				Name: "config",
				VolumeSource: corev1.VolumeSource{
					ConfigMap: &corev1.ConfigMapVolumeSource{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: nifiRegistry.Name + "-config",
						},
					},
				},
			},
		},
	}

	// Set environment variables
	envVars := []corev1.EnvVar{
		{
			Name:  "NIFI_REGISTRY_WEB_HTTP_HOST",
			Value: "0.0.0.0",
		},
	}

	// Add database credentials if using postgres
	if nifiRegistry.Spec.Database != nil && nifiRegistry.Spec.Database.Type == "postgres" && nifiRegistry.Spec.Database.SecretRef != nil {
		envVars = append(envVars, corev1.EnvVar{
			Name: "NIFI_REGISTRY_DB_USERNAME",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: nifiRegistry.Spec.Database.SecretRef.Name,
					},
					Key: "NIFI_REGISTRY_DB_USERNAME",
				},
			},
		})
		envVars = append(envVars, corev1.EnvVar{
			Name: "NIFI_REGISTRY_DB_PASSWORD",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: nifiRegistry.Spec.Database.SecretRef.Name,
					},
					Key: "NIFI_REGISTRY_DB_PASSWORD",
				},
			},
		})
	}

	// Assign environment variables to container
	podSpec.Containers[0].Env = envVars

	return podSpec
}

// buildVolumeClaimTemplates builds the volume claim templates
func (r *NifiRegistryReconciler) buildVolumeClaimTemplates(nifiRegistry *nifiregistryv1alpha1.NifiRegistry) []corev1.PersistentVolumeClaim {
	size := "1Gi"
	if nifiRegistry.Spec.Storage.Size != "" {
		size = nifiRegistry.Spec.Storage.Size
	}

	accessModes := []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}
	if len(nifiRegistry.Spec.Storage.AccessModes) > 0 {
		accessModes = nifiRegistry.Spec.Storage.AccessModes
	}

	pvc := corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name: "flow-storage",
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: accessModes,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(size),
				},
			},
		},
	}

	if nifiRegistry.Spec.Storage.StorageClassName != nil {
		pvc.Spec.StorageClassName = nifiRegistry.Spec.Storage.StorageClassName
	}

	return []corev1.PersistentVolumeClaim{pvc}
}

// updateStatus updates the status of the NifiRegistry resource
func (r *NifiRegistryReconciler) updateStatus(ctx context.Context, nifiRegistry *nifiregistryv1alpha1.NifiRegistry) error {
	// Get the StatefulSet
	statefulSet := &appsv1.StatefulSet{}
	if err := r.Get(ctx, client.ObjectKey{
		Name:      nifiRegistry.Name,
		Namespace: nifiRegistry.Namespace,
	}, statefulSet); err != nil {
		if errors.IsNotFound(err) {
			nifiRegistry.Status.State = "Creating"
			nifiRegistry.Status.Ready = false
			nifiRegistry.Status.Replicas = 0
			return r.Status().Update(ctx, nifiRegistry)
		}
		return err
	}

	// Update status based on StatefulSet
	nifiRegistry.Status.Replicas = statefulSet.Status.ReadyReplicas

	if statefulSet.Status.ReadyReplicas == *statefulSet.Spec.Replicas {
		nifiRegistry.Status.State = "Running"
		nifiRegistry.Status.Ready = true

		// Build URL
		port := int32(18080)
		if nifiRegistry.Spec.Port != 0 {
			port = nifiRegistry.Spec.Port
		}
		nifiRegistry.Status.URL = fmt.Sprintf("http://%s.%s.svc.cluster.local:%d",
			nifiRegistry.Name, nifiRegistry.Namespace, port)
	} else {
		nifiRegistry.Status.State = "Updating"
		nifiRegistry.Status.Ready = false
	}

	return r.Status().Update(ctx, nifiRegistry)
}

// finalizeNifiRegistry performs cleanup before deletion
func (r *NifiRegistryReconciler) finalizeNifiRegistry(ctx context.Context, nifiRegistry *nifiregistryv1alpha1.NifiRegistry) error {
	log.FromContext(ctx).Info("Finalizing NifiRegistry")
	r.Recorder.Event(nifiRegistry, corev1.EventTypeNormal, "Finalizing", "Cleaning up resources")
	return nil
}

// SetupWithManager sets up the controller with the Manager
func (r *NifiRegistryReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&nifiregistryv1alpha1.NifiRegistry{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Owns(&corev1.ConfigMap{}).
		Complete(r)
}
