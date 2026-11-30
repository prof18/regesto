package hooks

import (
	"fmt"
	"os"

	"github.com/prof18/regesto/internal/config"
)

// cursorPayload is the sessionStart input Cursor IDE and Cursor CLI send.
// Common hook fields (cwd, workspace_roots) may be present; the documented
// sessionStart-only fields do not include a directory, so Getwd is the
// last resort for scoping facts to the current project.
type cursorPayload struct {
	CWD            string   `json:"cwd"`
	WorkspaceRoots []string `json:"workspace_roots"`
}

func runCursor(cfg *config.Config, body []byte) (string, error) {
	var payload cursorPayload
	if err := decodePayload(body, &payload); err != nil {
		return "", err
	}
	if dir := usableDirectory(payload.CWD); dir != "" {
		return buildContext(cfg, dir)
	}
	for _, root := range payload.WorkspaceRoots {
		if dir := usableDirectory(root); dir != "" {
			return buildContext(cfg, dir)
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		if dir := usableDirectory(cwd); dir != "" {
			return buildContext(cfg, dir)
		}
	}
	return "", fmt.Errorf("hook payload contains no usable cwd or workspace_roots")
}
