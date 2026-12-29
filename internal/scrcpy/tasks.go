package scrcpy

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"bfr-webui-go/internal/config"
)

// VirtualTask is one app task living on the own-content virtual display.
// Samsung's RecentsActivity is bound to the physical main display, so the
// Recents key does nothing on the virtual display; this list backs a
// BFR-side task switcher instead (switch to / close a task).
type VirtualTask struct {
	RootTaskID int    `json:"rootTaskId"`
	TaskID     int    `json:"taskId"`
	DisplayID  int    `json:"displayId"`
	Package    string `json:"package"`
	Component  string `json:"component"`
	Visible    bool   `json:"visible"`
}

var (
	rootTaskRe = regexp.MustCompile(`^RootTask id=(\d+) bounds=\[[^\]]*\]\[[^\]]*\] displayId=(\d+)`)
	taskLineRe = regexp.MustCompile(`^\s+taskId=(\d+): (\S+) bounds=.* visible=(true|false)`)
)

// ListVirtualTasks returns app tasks on virtual displays (displayId > 1),
// excluding the home/launcher task.
func ListVirtualTasks() ([]VirtualTask, error) {
	out, err := exec.Command(config.SUBin, "-c", "cmd activity stack list").Output()
	if err != nil {
		return nil, fmt.Errorf("stack list: %w", err)
	}
	return parseVirtualTasks(string(out)), nil
}

func parseVirtualTasks(out string) []VirtualTask {
	tasks := []VirtualTask{}
	rootID, displayID := -1, -1
	for _, line := range strings.Split(out, "\n") {
		if m := rootTaskRe.FindStringSubmatch(line); m != nil {
			rootID, _ = strconv.Atoi(m[1])
			displayID, _ = strconv.Atoi(m[2])
			continue
		}
		m := taskLineRe.FindStringSubmatch(line)
		if m == nil || displayID <= 1 {
			continue
		}
		component := m[2]
		pkg := component
		if i := strings.Index(component, "/"); i > 0 {
			pkg = component[:i]
		}
		if strings.Contains(component, "SecondaryLauncher") || strings.Contains(component, "LauncherActivity") {
			continue
		}
		taskID, _ := strconv.Atoi(m[1])
		tasks = append(tasks, VirtualTask{
			RootTaskID: rootID,
			TaskID:     taskID,
			DisplayID:  displayID,
			Package:    pkg,
			Component:  component,
			Visible:    m[3] == "true",
		})
	}
	return tasks
}

// BringVirtualTaskToFront relaunches the task's component on its display,
// which resumes the existing task instead of creating a new one.
func BringVirtualTaskToFront(t VirtualTask) error {
	if t.DisplayID <= 1 || !validComponent(t.Component) {
		return fmt.Errorf("invalid task")
	}
	cmd := fmt.Sprintf("cmd activity start --display %d -n %s", t.DisplayID, t.Component)
	return exec.Command(config.SUBin, "-c", cmd).Run()
}

// CloseVirtualTask removes the task's root stack, closing the app window
// on the virtual display.
func CloseVirtualTask(rootTaskID int) error {
	if rootTaskID <= 0 {
		return fmt.Errorf("invalid task")
	}
	cmd := fmt.Sprintf("cmd activity stack remove %d", rootTaskID)
	return exec.Command(config.SUBin, "-c", cmd).Run()
}

func validComponent(c string) bool {
	return regexp.MustCompile(`^[A-Za-z0-9._]+/[A-Za-z0-9._$]+$`).MatchString(c)
}
