package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Settings struct {
	ToolPath string  `json:"toolPath"`
	Serial   string  `json:"serial"`
	Theme    string  `json:"theme"`
	Options  Options `json:"options"`
}

func (s *Settings) normalizeTheme() error {
	switch s.Theme {
	case "":
		s.Theme = "system"
	case "system", "light", "dark":
	default:
		return errors.New("Choose System, Light, or Dark for the app theme.")
	}
	return nil
}

type Tools struct {
	Scrcpy  string `json:"scrcpy"`
	ADB     string `json:"adb"`
	Version string `json:"version"`
	Error   string `json:"error"`
}

type Snapshot struct {
	Settings     Settings `json:"settings"`
	Tools        Tools    `json:"tools"`
	Running      bool     `json:"running"`
	Stopping     bool     `json:"stopping"`
	ActiveSerial string   `json:"activeSerial"`
	StartedAt    int64    `json:"startedAt"`
	LastError    string   `json:"lastError"`
	Logs         []Entry  `json:"logs"`
}

type session struct {
	cmd       *exec.Cmd
	done      chan struct{}
	serial    string
	startedAt int64
	stopping  bool
}

type Controller struct {
	actionMu   sync.Mutex
	mu         sync.Mutex
	settings   Settings
	configPath string
	tools      Tools
	current    *session
	lastError  string
	log        Log
}

func New(configPath string) *Controller {
	c := &Controller{configPath: configPath, settings: Settings{Theme: "system", Options: DefaultOptions()}}
	content, err := os.ReadFile(configPath)
	if err == nil {
		settings := Settings{Options: DefaultOptions()}
		if err = json.Unmarshal(content, &settings); err == nil {
			err = settings.Options.Validate()
		}
		if err == nil {
			err = settings.normalizeTheme()
		}
		if err == nil {
			c.settings = settings
			if settings.ToolPath != "" && !regularFile(settings.ToolPath) {
				c.settings.ToolPath = ""
				c.log.Add("warn", "The scrcpy location is unavailable. Choose the scrcpy folder again.")
			}
		} else {
			c.log.Add("warn", "Saved settings are invalid. Using defaults.")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		c.log.Add("warn", "Could not read settings: "+err.Error())
	}
	return c
}

func toolName(base string) string {
	if isWindows {
		return base + ".exe"
	}
	return base
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (c *Controller) resolveTools() (Tools, error) {
	c.mu.Lock()
	configured := c.settings.ToolPath
	c.mu.Unlock()
	return toolsAt(configured)
}

func toolsAt(path string) (Tools, error) {
	if path == "" {
		return Tools{}, errors.New("Choose the extracted scrcpy folder.")
	}
	absolute, err := filepath.Abs(path)
	if err != nil || !regularFile(absolute) || !strings.EqualFold(filepath.Base(absolute), toolName("scrcpy")) {
		return Tools{}, errors.New("The selected folder does not contain a valid scrcpy.exe.")
	}
	directory := filepath.Dir(absolute)
	adb := filepath.Join(directory, toolName("adb"))
	if !regularFile(adb) {
		return Tools{}, errors.New("adb.exe was not found. Choose the complete folder from an official scrcpy release.")
	}
	if !regularFile(filepath.Join(directory, "scrcpy-server")) {
		return Tools{}, errors.New("scrcpy-server was not found. Extract the entire official scrcpy package.")
	}
	return Tools{Scrcpy: absolute, ADB: adb}, nil
}

func command(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = filepath.Dir(path)
	cmd.WaitDelay = 2 * time.Second
	prepareCommand(cmd)
	return cmd
}

func (c *Controller) Refresh(ctx context.Context) ([]Device, error) {
	tools, err := c.resolveTools()
	if err != nil {
		c.mu.Lock()
		c.tools = Tools{Error: err.Error()}
		c.mu.Unlock()
		return nil, err
	}
	versionCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	output, versionErr := command(versionCtx, tools.Scrcpy, "--version").CombinedOutput()
	cancel()
	if versionErr != nil {
		c.log.Add("error", "scrcpy version check failed: "+strings.TrimSpace(string(output))+" "+versionErr.Error())
		tools.Error = describeFailure(string(output)+" "+versionErr.Error(), "Could not run scrcpy. Extract the entire official Windows x64 package and choose its folder again. See Session logs for details.")
	} else {
		tools.Version, _, _ = strings.Cut(strings.TrimSpace(string(output)), "\n")
		tools.Version = strings.TrimSpace(tools.Version)
	}
	c.mu.Lock()
	c.tools = tools
	c.mu.Unlock()
	if versionErr != nil {
		return nil, errors.New(tools.Error)
	}
	scanCtx, scanCancel := context.WithTimeout(ctx, 8*time.Second)
	defer scanCancel()
	output, err = command(scanCtx, tools.ADB, "devices", "-l").CombinedOutput()
	if err != nil {
		c.log.Add("error", "ADB device scan failed: "+strings.TrimSpace(string(output))+" "+err.Error())
		message := describeFailure(string(output), "Could not scan devices. Check USB debugging or the wireless connection and click Refresh. See Session logs for details.")
		if scanCtx.Err() != nil {
			message = "ADB timed out. Check the cable and USB debugging permission."
		}
		return nil, errors.New(message)
	}
	return ParseDevices(string(output)), nil
}

func (c *Controller) saveLocked(settings Settings) error {
	if err := settings.Options.Validate(); err != nil {
		return err
	}
	if err := settings.normalizeTheme(); err != nil {
		return err
	}
	if len(settings.Serial) > 512 || len(settings.ToolPath) > 32767 {
		return errors.New("Settings exceed the allowed length.")
	}
	if settings.ToolPath != "" {
		tools, err := toolsAt(settings.ToolPath)
		if err != nil {
			return err
		}
		settings.ToolPath = tools.Scrcpy
	}

	content, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.configPath), 0700); err != nil {
		return fmt.Errorf("Could not save settings: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(c.configPath), "settings-*.tmp")
	if err != nil {
		return fmt.Errorf("Could not save settings: %w", err)
	}
	defer os.Remove(temporary.Name())
	if _, err = temporary.Write(content); err == nil {
		err = temporary.Sync()
	}
	closeErr := temporary.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("Could not write settings: %w", err)
	}
	if err := os.Rename(temporary.Name(), c.configPath); err != nil {
		return fmt.Errorf("Could not replace settings: %w", err)
	}
	c.mu.Lock()
	c.settings = settings
	c.mu.Unlock()
	return nil
}

func (c *Controller) Save(settings Settings) error {
	c.actionMu.Lock()
	defer c.actionMu.Unlock()
	c.mu.Lock()
	running := c.current != nil
	toolPath := c.settings.ToolPath
	c.mu.Unlock()
	if running && settings.ToolPath != toolPath {
		return errors.New("Stop the session before changing the scrcpy location.")
	}
	return c.saveLocked(settings)
}

func (c *Controller) Start(ctx context.Context, settings Settings) error {
	c.actionMu.Lock()
	defer c.actionMu.Unlock()
	c.mu.Lock()
	running := c.current != nil
	c.mu.Unlock()
	if running {
		return errors.New("A session is already running. Stop it before starting another.")
	}
	args, err := settings.Options.Args(settings.Serial)
	if err != nil {
		return err
	}
	if err := c.saveLocked(settings); err != nil {
		return err
	}
	devices, err := c.Refresh(ctx)
	if err != nil {
		return err
	}
	authorized := false
	for _, device := range devices {
		if device.Serial == settings.Serial && device.State == "device" {
			authorized = true
			break
		}
	}
	if !authorized {
		return errors.New("The device is not ready. Reconnect it, allow USB debugging, and refresh.")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	tools := c.tools
	c.mu.Unlock()
	cmd := command(ctx, tools.Scrcpy, args...)
	cmd.Env = append(os.Environ(), "ADB="+tools.ADB)
	cmd.Stdout = &c.log
	cmd.Stderr = &c.log
	cmd.Cancel = func() error { return requestStop(cmd) }
	firstLogID := 0
	if entries := c.log.Entries(); len(entries) > 0 {
		firstLogID = entries[len(entries)-1].ID
	}
	if err := cmd.Start(); err != nil {
		c.log.Add("error", "Could not start scrcpy: "+err.Error())
		return errors.New(describeFailure(err.Error(), "Could not start scrcpy. Check the selected installation folder and Session logs, then try again."))
	}
	active := &session{cmd: cmd, done: make(chan struct{}), serial: settings.Serial, startedAt: time.Now().UnixMilli()}
	c.mu.Lock()
	c.current = active
	c.lastError = ""
	c.mu.Unlock()
	c.log.Add("info", "Starting mirroring for "+settings.Serial+".")
	go func() {
		err := cmd.Wait()
		c.log.Flush()
		var output strings.Builder
		for _, entry := range c.log.Entries() {
			if entry.ID > firstLogID {
				output.WriteString(entry.Text + "\n")
			}
		}
		c.mu.Lock()
		stopped := active.stopping || ctx.Err() != nil
		if c.current == active {
			c.current = nil
		}
		if err != nil && !stopped {
			c.lastError = describeFailure(output.String()+err.Error(), "scrcpy stopped. Check Session logs for details. Reconnect the phone and click Refresh before trying again.")
		}
		c.mu.Unlock()
		if err != nil && !stopped {
			c.log.Add("error", "scrcpy stopped: "+err.Error())
		} else {
			c.log.Add("info", "Mirroring session ended.")
		}
		close(active.done)
	}()
	return nil
}

func (c *Controller) Stop() error {
	c.actionMu.Lock()
	defer c.actionMu.Unlock()
	c.mu.Lock()
	active := c.current
	if active != nil {
		active.stopping = true
	}
	c.mu.Unlock()
	if active == nil {
		return nil
	}
	err := requestStop(active.cmd)
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		c.log.Add("warn", "Waiting for scrcpy to close.")
	}
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case <-active.done:
		return nil
	case <-timer.C:
		if err := active.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			return err
		}
		c.log.Add("warn", "scrcpy did not respond. The process was terminated.")
		<-active.done
		return nil
	}
}

func (c *Controller) Snapshot() Snapshot {
	c.mu.Lock()
	snapshot := Snapshot{Settings: c.settings, Tools: c.tools, LastError: c.lastError}
	if active := c.current; active != nil {
		snapshot.Running = true
		snapshot.Stopping = active.stopping
		snapshot.ActiveSerial = active.serial
		snapshot.StartedAt = active.startedAt
	}
	c.mu.Unlock()
	snapshot.Logs = c.log.Entries()
	return snapshot
}

func (c *Controller) Handle(ctx context.Context, method string, payload json.RawMessage) (any, error) {
	switch method {
	case "state":
		return c.Snapshot(), nil
	case "scan":
		devices, err := c.Refresh(ctx)
		return struct {
			Devices []Device `json:"devices"`
			State   Snapshot `json:"state"`
		}{Devices: devices, State: c.Snapshot()}, err
	case "save", "start":
		settings := Settings{Options: DefaultOptions()}
		if err := json.Unmarshal(payload, &settings); err != nil {
			return nil, errors.New("Invalid settings format.")
		}
		var err error
		if method == "save" {
			err = c.Save(settings)
		} else {
			err = c.Start(ctx, settings)
		}
		return c.Snapshot(), err
	case "stop":
		return nil, c.Stop()
	case "wireless-pair", "wireless-connect", "wireless-disconnect":
		var request WirelessRequest
		if err := json.Unmarshal(payload, &request); err != nil {
			return nil, errors.New("Invalid wireless connection details.")
		}
		return c.Wireless(ctx, method, request)
	default:
		return nil, errors.New("Unknown command.")
	}
}
