package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// NifiRegistrySpec defines the desired state of NifiRegistry
type NifiRegistrySpec struct {
	// Image is the container image to use for NiFi Registry
	// +kubebuilder:validation:Required
	Image string `json:"image"`

	// ImagePullPolicy defines the pull policy for the container image
	// +kubebuilder:validation:Enum=Always;Never;IfNotPresent
	// +kubebuilder:default=IfNotPresent
	ImagePullPolicy corev1.PullPolicy `json:"imagePullPolicy,omitempty"`

	// Replicas is the number of NiFi Registry instances to deploy
	// Currently only 1 replica is supported
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=1
	// +kubebuilder:default=1
	Replicas int32 `json:"replicas,omitempty"`

	// ServiceType defines the Kubernetes service type
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
	// +kubebuilder:default=ClusterIP
	ServiceType corev1.ServiceType `json:"serviceType,omitempty"`

	// Port is the service port for NiFi Registry
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +kubebuilder:default=18080
	Port int32 `json:"port,omitempty"`

	// Resources defines the resource requirements for the NiFi Registry container
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// Storage defines the storage configuration for flow persistence
	Storage StorageConfig `json:"storage,omitempty"`

	// Database defines the database configuration for NiFi Registry
	Database *DatabaseConfig `json:"database,omitempty"`

	// PostgresDriverURL is the URL to download the PostgreSQL JDBC driver
	// +kubebuilder:default="https://jdbc.postgresql.org/download/postgresql-42.6.0.jar"
	PostgresDriverURL string `json:"postgresDriverUrl,omitempty"`

	// Properties allows setting custom NiFi Registry properties
	Properties map[string]string `json:"properties,omitempty"`

	// PodAnnotations are annotations to add to the NiFi Registry pod
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`

	// PodLabels are labels to add to the NiFi Registry pod
	PodLabels map[string]string `json:"podLabels,omitempty"`
}

// StorageConfig defines the storage configuration
type StorageConfig struct {
	// Size is the size of the persistent volume
	// +kubebuilder:default="1Gi"
	Size string `json:"size,omitempty"`

	// StorageClassName is the storage class to use for the persistent volume
	StorageClassName *string `json:"storageClassName,omitempty"`

	// AccessModes define the access modes for the persistent volume
	// +kubebuilder:default={"ReadWriteOnce"}
	AccessModes []corev1.PersistentVolumeAccessMode `json:"accessModes,omitempty"`
}

// DatabaseConfig defines the database configuration
type DatabaseConfig struct {
	// Type is the database type (postgres, h2)
	// +kubebuilder:validation:Enum=postgres;h2
	// +kubebuilder:default=h2
	Type string `json:"type,omitempty"`

	// Host is the database host
	Host string `json:"host,omitempty"`

	// Port is the database port
	Port int32 `json:"port,omitempty"`

	// Name is the database name
	Name string `json:"name,omitempty"`

	// SecretRef references a secret containing database credentials
	// Expected keys: NIFI_REGISTRY_DB_USERNAME, NIFI_REGISTRY_DB_PASSWORD
	SecretRef *corev1.SecretReference `json:"secretRef,omitempty"`
}

// NifiRegistryStatus defines the observed state of NifiRegistry
type NifiRegistryStatus struct {
	// State represents the current state of the NiFi Registry
	// +kubebuilder:validation:Enum=Creating;Running;Updating;Failed
	State string `json:"state,omitempty"`

	// Ready indicates whether the NiFi Registry is ready to serve requests
	Ready bool `json:"ready,omitempty"`

	// Replicas is the number of running NiFi Registry instances
	Replicas int32 `json:"replicas,omitempty"`

	// URL is the URL to access the NiFi Registry
	URL string `json:"url,omitempty"`

	// Conditions represent the latest available observations of the NiFi Registry's state
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=nfreg
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.state`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.status.url`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// NifiRegistry is the Schema for the nifiregistries API
type NifiRegistry struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NifiRegistrySpec   `json:"spec,omitempty"`
	Status NifiRegistryStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// NifiRegistryList contains a list of NifiRegistry
type NifiRegistryList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NifiRegistry `json:"items"`
}

func init() {
	SchemeBuilder.Register(&NifiRegistry{}, &NifiRegistryList{})
}
