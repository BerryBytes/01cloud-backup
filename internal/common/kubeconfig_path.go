// Copyright 2026 01cloud
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package common

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultKubeconfigBaseDir is where 01cloud-api stores cluster kubeconfigs
// (/data/config/01cloud/<uuid> and /data/config/<bucket>/<object>/kubeconfig).
const DefaultKubeconfigBaseDir = "/data/config"

// ErrInvalidKubeconfigPath is returned when a requested kubeconfig path is
// not allowed.
var ErrInvalidKubeconfigPath = errors.New("invalid kubeconfig path")

// KubeconfigBaseDir returns the directory kubeconfig paths must live in,
// taken from KUBECONFIG_BASE_DIR or DefaultKubeconfigBaseDir.
func KubeconfigBaseDir() string {
	if dir := os.Getenv("KUBECONFIG_BASE_DIR"); dir != "" {
		return filepath.Clean(dir)
	}
	return DefaultKubeconfigBaseDir
}

// ValidateKubeconfigPath checks that a caller-supplied kubeconfig path is an
// absolute path inside KubeconfigBaseDir and returns it cleaned.
// An empty path is allowed and returned unchanged: client-go then falls back
// to the in-cluster config, which is the existing behavior.
// Symlinks are not resolved.
func ValidateKubeconfigPath(p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("%w: %q is not absolute", ErrInvalidKubeconfigPath, p)
	}
	clean := filepath.Clean(p)
	base := KubeconfigBaseDir()
	if !filepath.IsAbs(base) {
		return "", fmt.Errorf("%w: KUBECONFIG_BASE_DIR %q must be an absolute path", ErrInvalidKubeconfigPath, base)
	}
	rel, err := filepath.Rel(base, clean)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q is outside %s", ErrInvalidKubeconfigPath, p, base)
	}
	return clean, nil
}
