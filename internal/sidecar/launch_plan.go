package sidecar

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/ehmo/gomoufox/internal/policy"
)

const pythonLaunchOptionsScript = `
launch_kwargs = orjson.loads(sys.stdin.buffer.read())
window_keys = native_window_keys(launch_kwargs)
managed_executable_path = launch_kwargs.get("executable_path")
if managed_executable_path:
    managed_executable = Path(managed_executable_path).resolve()
    managed_root = managed_executable.parents[3] if sys.platform == "darwin" and len(managed_executable.parents) > 3 else managed_executable.parent
    camoufox_pkgman.INSTALL_DIR = managed_root
    launch_kwargs["executable_path"] = str(managed_executable)
    launch_kwargs["exclude_addons"] = [DefaultAddons.UBO]
persistent_user_data_dir = None
if launch_kwargs.pop("persistent_context", False):
    persistent_user_data_dir = launch_kwargs.pop("user_data_dir", None)
humanize_value = launch_kwargs.get("humanize")
if isinstance(humanize_value, (int, float)) and not isinstance(humanize_value, bool):
    launch_kwargs["humanize"] = humanize_value > 0
screen_value = launch_kwargs.get("screen")
if isinstance(screen_value, dict):
    width = screen_value.get("width")
    height = screen_value.get("height")
    launch_kwargs["screen"] = Screen(min_width=width, max_width=width, min_height=height, max_height=height)
window_value = launch_kwargs.get("window")
if isinstance(window_value, dict):
    launch_kwargs["window"] = (window_value.get("width"), window_value.get("height"))
webgl_value = launch_kwargs.get("webgl_config")
if isinstance(webgl_value, dict):
    launch_kwargs["webgl_config"] = (webgl_value.get("vendor"), webgl_value.get("renderer"))
with contextlib.redirect_stdout(sys.stderr):
    config = launch_options(**launch_kwargs)
apply_native_window(config, window_keys)
if managed_executable_path and os.path.realpath(config.get("executable_path", "")) != os.path.realpath(managed_executable_path):
    raise RuntimeError("Camoufox resolved an unexpected managed browser executable")
if config.get("proxy") is None:
    config.pop("proxy", None)
payload = to_camel_case_dict(config)
payload["host"] = "127.0.0.1"
if persistent_user_data_dir:
    payload["_userDataDir"] = persistent_user_data_dir
    payload["_sharedBrowser"] = True
`

const pythonLaunchPayloadScript = `
import contextlib
import json
import os
from pathlib import Path
import sys

import orjson
from camoufox.fingerprints import Screen
from camoufox.addons import DefaultAddons
import camoufox.pkgman as camoufox_pkgman
from camoufox.server import launch_options, to_camel_case_dict
` + pythonNativeWindowScript + pythonLaunchOptionsScript + `
print(json.dumps(payload, separators=(",", ":")))
`

func LaunchArgsMap(cfg Config) (map[string]any, error) {
	raw, err := launchArgsJSON(cfg)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out, nil
}

func BuildPythonLaunchPayload(ctx context.Context, python string, cfg Config) (map[string]any, error) {
	launchJSON, err := launchArgsJSON(cfg)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, python, "-c", pythonLaunchPayloadScript)
	cmd.Env = append(os.Environ(), cfg.ExtraEnv...)
	cmd.Stdin = bytes.NewReader(launchJSON)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: build Python launch payload: %v: %s", ErrSidecarStart, err, policy.Redact(stderr.String()))
	}
	var out map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return nil, fmt.Errorf("%w: decode Python launch payload: %v", ErrSidecarStart, err)
	}
	if out == nil {
		return nil, fmt.Errorf("%w: Python launch payload is not a JSON object", ErrSidecarStart)
	}
	return out, nil
}
