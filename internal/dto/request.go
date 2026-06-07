package dto

type DeployRequest struct {
	AppName       string            `json:"appName"`
	Namespace     string            `json:"namespace"`
	Image         string            `json:"image"`
	Replicas      int32             `json:"replicas"`
	ContainerPort int32             `json:"containerPort"`
	Env           map[string]string `json:"env"`

	Service ServiceConfig `json:"service"`

	Ingress IngressConfig `json:"ingress"`

	Resources ResourceConfig `json:"resources"`

	Autoscaling AutoscalingConfig `json:"autoscaling"`
}

type DeploymentObject struct {
	Namespace          string   `json:"namespace"`
	AppName            string   `json:"appName"`
	Resources          []string `json:"resources"`
	Image              string   `json:"image"`
	ManifestFile       string   `json:"manifestFile,omitempty"`
}
type DeployResponse struct {
	Message string `json:"message"`
	Data DeploymentObject `json:"data"`
}

type ServiceConfig struct {
	Type string `json:"type"`
	Port int32  `json:"port"`
}

type IngressConfig struct {
	Host string `json:"host"`
	Path string `json:"path"`
}

type ResourceConfig struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

type AutoscalingConfig struct {
	MinReplicas                    int32 `json:"minReplicas"`
	MaxReplicas                    int32 `json:"maxReplicas"`
	TargetCPUUtilizationPercentage int32 `json:"targetCPUUtilizationPercentage"`
}
