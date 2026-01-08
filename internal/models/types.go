package models

type Settings struct {
    BasePath             string `yaml:"basePath"`
    APIPort              int    `yaml:"apiPort"`
    UIDevPort            int    `yaml:"uiDevPort"`
    HealthCheckInterval  int    `yaml:"healthCheckInterval"`
    HealthCheckTimeout   int    `yaml:"healthCheckTimeout"`
    LogBufferSize        int    `yaml:"logBufferSize"`
    LogTtlSeconds        int    `yaml:"logTtlSeconds"`
    ShutdownGraceSeconds int    `yaml:"shutdownGraceSeconds"`
}

type Service struct {
    ID             string   `yaml:"id"`
    Name           string   `yaml:"name"`
    Type           string   `yaml:"type"`
    Group          string   `yaml:"group"`
    ProjectPath    string   `yaml:"projectPath"`
    Command        string   `yaml:"command"`
    WorkingDir     string   `yaml:"workingDir"`
    ContainerName  string   `yaml:"containerName"`
    ComposePath    string   `yaml:"composePath"`
    ComposeService string   `yaml:"composeService"`
    Port           int      `yaml:"port"`
    HealthEndpoint string   `yaml:"healthEndpoint"`
    Tags           []string `yaml:"tags"`
    AutoRestart    bool     `yaml:"autoRestart"`
}

type Profile struct {
    ID          string   `yaml:"id"`
    Name        string   `yaml:"name"`
    Description string   `yaml:"description"`
    Services    []string `yaml:"services"`
    StartOrder  []string `yaml:"startOrder"`
    AutoStart   bool     `yaml:"autoStart"`
}

type InfraService struct {
    ID             string `yaml:"id"`
    Name           string `yaml:"name"`
    ContainerName  string `yaml:"containerName"`
    Port           int    `yaml:"port"`
    HealthEndpoint string `yaml:"healthEndpoint"`
}

type Config struct {
    Settings       Settings `yaml:"settings"`
    Infrastructure struct {
        ComposePath string         `yaml:"composePath"`
        Services    []InfraService `yaml:"services"`
    } `yaml:"infrastructure"`
    Services []Service `yaml:"services"`
    Profiles []Profile `yaml:"profiles"`
}
