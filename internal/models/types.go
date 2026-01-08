package models

type Settings struct {
    BasePath             string `yaml:"basePath" json:"basePath"`
    APIPort              int    `yaml:"apiPort" json:"apiPort"`
    UIDevPort            int    `yaml:"uiDevPort" json:"uiDevPort"`
    HealthCheckInterval  int    `yaml:"healthCheckInterval" json:"healthCheckInterval"`
    HealthCheckTimeout   int    `yaml:"healthCheckTimeout" json:"healthCheckTimeout"`
    LogBufferSize        int    `yaml:"logBufferSize" json:"logBufferSize"`
    LogTtlSeconds        int    `yaml:"logTtlSeconds" json:"logTtlSeconds"`
    ShutdownGraceSeconds int    `yaml:"shutdownGraceSeconds" json:"shutdownGraceSeconds"`
}

type Service struct {
    ID             string   `yaml:"id" json:"id"`
    Name           string   `yaml:"name" json:"name"`
    Type           string   `yaml:"type" json:"type"`
    Group          string   `yaml:"group" json:"group"`
    ProjectPath    string   `yaml:"projectPath" json:"projectPath"`
    Command        string   `yaml:"command" json:"command"`
    WorkingDir     string   `yaml:"workingDir" json:"workingDir"`
    ContainerName  string   `yaml:"containerName" json:"containerName"`
    ComposePath    string   `yaml:"composePath" json:"composePath"`
    ComposeService string   `yaml:"composeService" json:"composeService"`
    Port           int      `yaml:"port" json:"port"`
    HealthEndpoint string   `yaml:"healthEndpoint" json:"healthEndpoint"`
    Tags           []string `yaml:"tags" json:"tags"`
    AutoRestart    bool     `yaml:"autoRestart" json:"autoRestart"`
}

type Profile struct {
    ID          string   `yaml:"id" json:"id"`
    Name        string   `yaml:"name" json:"name"`
    Description string   `yaml:"description" json:"description"`
    Services    []string `yaml:"services" json:"services"`
    StartOrder  []string `yaml:"startOrder" json:"startOrder"`
    AutoStart   bool     `yaml:"autoStart" json:"autoStart"`
}

type InfraService struct {
    ID             string `yaml:"id" json:"id"`
    Name           string `yaml:"name" json:"name"`
    ContainerName  string `yaml:"containerName" json:"containerName"`
    Port           int    `yaml:"port" json:"port"`
    HealthEndpoint string `yaml:"healthEndpoint" json:"healthEndpoint"`
}

type Config struct {
    Settings       Settings `yaml:"settings" json:"settings"`
    Infrastructure struct {
        ComposePath string         `yaml:"composePath" json:"composePath"`
        Services    []InfraService `yaml:"services" json:"services"`
    } `yaml:"infrastructure" json:"infrastructure"`
    Services []Service `yaml:"services" json:"services"`
    Profiles []Profile `yaml:"profiles" json:"profiles"`
}

type ServiceStatus struct {
    State         string `json:"state"`
    Health        string `json:"health"`
    PID           int    `json:"pid"`
    UptimeSeconds int64  `json:"uptimeSeconds"`
}
