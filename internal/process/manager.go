package process

import (
    "bufio"
    "errors"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "sync"
    "syscall"
    "time"

    "edubox-service-manager/internal/logging"
    "edubox-service-manager/internal/models"
)

type ServiceState string

const (
    StateStopped  ServiceState = "stopped"
    StateStarting ServiceState = "starting"
    StateRunning  ServiceState = "running"
    StateStopping ServiceState = "stopping"
    StateError    ServiceState = "error"
)

type ManagedProcess struct {
    ID        string
    Config    models.Service
    Cmd       *exec.Cmd
    State     ServiceState
    StartedAt time.Time
}

type ProcessManager struct {
    mu        sync.Mutex
    processes map[string]*ManagedProcess
    basePath  string
    logs      *logging.RingBuffer
    restarts  map[string]int
    manual    map[string]bool
    logHook   func(logging.LogEntry)
    statusHook func(string, ServiceState, int, int64)
}

func NewProcessManager(basePath string, logs *logging.RingBuffer) *ProcessManager {
    return &ProcessManager{
        processes: make(map[string]*ManagedProcess),
        basePath:  basePath,
        logs:      logs,
        restarts:  make(map[string]int),
        manual:    make(map[string]bool),
    }
}

func (pm *ProcessManager) SetHooks(logHook func(logging.LogEntry), statusHook func(string, ServiceState, int, int64)) {
    pm.logHook = logHook
    pm.statusHook = statusHook
}

func (pm *ProcessManager) Start(service models.Service) error {
    pm.mu.Lock()
    if _, exists := pm.processes[service.ID]; exists {
        pm.mu.Unlock()
        return errors.New("service already running")
    }
    delete(pm.manual, service.ID)
    pm.mu.Unlock()

    cmd, err := pm.buildCommand(service)
    if err != nil {
        return err
    }

    stdout, err := cmd.StdoutPipe()
    if err != nil {
        return err
    }
    stderr, err := cmd.StderrPipe()
    if err != nil {
        return err
    }

    if err := cmd.Start(); err != nil {
        return err
    }

    mp := &ManagedProcess{
        ID:        service.ID,
        Config:    service,
        Cmd:       cmd,
        State:     StateRunning,
        StartedAt: time.Now(),
    }

    pm.mu.Lock()
    pm.processes[service.ID] = mp
    pm.mu.Unlock()

    if pm.statusHook != nil {
        pid := 0
        if mp.Cmd != nil && mp.Cmd.Process != nil {
            pid = mp.Cmd.Process.Pid
        }
        pm.statusHook(service.ID, mp.State, pid, 0)
    }

    go pm.captureLogs(service.ID, stdout)
    go pm.captureLogs(service.ID, stderr)

    go func() {
        _ = cmd.Wait()
        shouldRestart := false
        pm.mu.Lock()
        if existing, ok := pm.processes[service.ID]; ok && existing.Cmd == cmd {
            existing.State = StateStopped
            delete(pm.processes, service.ID)
            if service.AutoRestart && !pm.manual[service.ID] {
                pm.restarts[service.ID]++
                shouldRestart = true
            }
        }
        pm.mu.Unlock()

        if shouldRestart {
            time.Sleep(200 * time.Millisecond)
            _ = pm.Start(service)
        } else {
            pm.mu.Lock()
            delete(pm.manual, service.ID)
            pm.mu.Unlock()
        }

        if pm.statusHook != nil {
            pm.statusHook(service.ID, StateStopped, 0, 0)
        }
    }()

    return nil
}

func (pm *ProcessManager) Stop(id string, graceSeconds int) error {
    pm.mu.Lock()
    mp, ok := pm.processes[id]
    pm.manual[id] = true
    pm.mu.Unlock()

    if !ok || mp.Cmd == nil || mp.Cmd.Process == nil {
        return errors.New("service not running")
    }

    mp.State = StateStopping
    if err := mp.Cmd.Process.Signal(syscall.SIGTERM); err != nil {
        return err
    }

    waitCh := make(chan error, 1)
    go func() {
        waitCh <- mp.Cmd.Wait()
    }()

    timeout := time.After(time.Duration(graceSeconds) * time.Second)
    select {
    case <-waitCh:
    case <-timeout:
        _ = mp.Cmd.Process.Kill()
        <-waitCh
    }

    pm.mu.Lock()
    delete(pm.processes, id)
    delete(pm.manual, id)
    pm.mu.Unlock()

    if pm.statusHook != nil {
        pm.statusHook(id, StateStopped, 0, 0)
    }

    return nil
}

func (pm *ProcessManager) RestartCount(id string) int {
    pm.mu.Lock()
    defer pm.mu.Unlock()
    return pm.restarts[id]
}

func (pm *ProcessManager) Status(id string) (ServiceState, int, int64, bool) {
    pm.mu.Lock()
    defer pm.mu.Unlock()

    mp, ok := pm.processes[id]
    if !ok {
        return StateStopped, 0, 0, false
    }

    pid := 0
    if mp.Cmd != nil && mp.Cmd.Process != nil {
        pid = mp.Cmd.Process.Pid
    }

    uptime := int64(0)
    if !mp.StartedAt.IsZero() {
        uptime = int64(time.Since(mp.StartedAt).Seconds())
    }

    return mp.State, pid, uptime, true
}

func (pm *ProcessManager) StopAll(graceSeconds int) error {
    pm.mu.Lock()
    ids := make([]string, 0, len(pm.processes))
    for id := range pm.processes {
        ids = append(ids, id)
    }
    pm.mu.Unlock()

    var stopErr error
    for _, id := range ids {
        if err := pm.Stop(id, graceSeconds); err != nil && stopErr == nil {
            stopErr = err
        }
    }
    return stopErr
}

func (pm *ProcessManager) buildCommand(service models.Service) (*exec.Cmd, error) {
    command := strings.TrimSpace(service.Command)

    // Resolve dotnet path
    home := os.Getenv("HOME")
    dotnetPath := "dotnet"
    if home != "" {
        dotnetRoot := filepath.Join(home, ".dotnet")
        if _, err := os.Stat(filepath.Join(dotnetRoot, "dotnet")); err == nil {
            dotnetPath = filepath.Join(dotnetRoot, "dotnet")
        }
    }

    if command == "" {
        switch service.Type {
        case "dotnet":
            if service.ProjectPath != "" {
                // Make project path absolute
                projectPath := service.ProjectPath
                if !filepath.IsAbs(projectPath) {
                    projectPath = filepath.Join(pm.basePath, projectPath)
                }
                command = dotnetPath + " run --project " + projectPath
            }
        case "node":
            command = "yarn dev"
        }
    } else if service.Type == "dotnet" && strings.HasPrefix(command, "dotnet ") {
        // Replace "dotnet" with absolute path in custom commands
        command = dotnetPath + command[6:]
    }

    if command == "" {
        return nil, errors.New("no command configured")
    }

    parts := strings.Fields(command)
    cmd := exec.Command(parts[0], parts[1:]...)

    workingDir := pm.resolveWorkingDir(service)
    if workingDir != "" {
        cmd.Dir = workingDir
    }

    // Set up environment with dotnet in PATH
    cmd.Env = os.Environ()
    if home != "" {
        dotnetRoot := filepath.Join(home, ".dotnet")
        cmd.Env = append(cmd.Env, "DOTNET_ROOT="+dotnetRoot)
        // Prepend dotnet to PATH
        for i, e := range cmd.Env {
            if strings.HasPrefix(e, "PATH=") {
                cmd.Env[i] = "PATH=" + dotnetRoot + ":" + e[5:]
                break
            }
        }
    }

    return cmd, nil
}

func (pm *ProcessManager) resolveWorkingDir(service models.Service) string {
    if service.WorkingDir != "" {
        if filepath.IsAbs(service.WorkingDir) {
            return service.WorkingDir
        }
        return filepath.Join(pm.basePath, service.WorkingDir)
    }

    if service.ProjectPath != "" {
        projectDir := filepath.Dir(service.ProjectPath)
        if filepath.IsAbs(projectDir) {
            return projectDir
        }
        return filepath.Join(pm.basePath, projectDir)
    }

    return ""
}

func (pm *ProcessManager) captureLogs(serviceID string, reader interface{ Read([]byte) (int, error) }) {
    scanner := bufio.NewScanner(reader)
    for scanner.Scan() {
        entry := logging.LogEntry{
            ServiceID: serviceID,
            Timestamp: time.Now(),
            Message:   scanner.Text(),
        }
        pm.logs.Add(serviceID, entry.Message, entry.Timestamp)
        if pm.logHook != nil {
            pm.logHook(entry)
        }
    }
}
