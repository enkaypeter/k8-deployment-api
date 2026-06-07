package deploy

type DeployResponse struct {
	Message   string   `json:"message"`
	Namespace string   `json:"namespace"`
	AppName   string   `json:"appName"`
	Resources []string `json:"resources"`
}
