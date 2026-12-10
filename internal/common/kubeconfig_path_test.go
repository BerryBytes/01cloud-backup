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
	"testing"
)

func TestValidateKubeconfigPath_DefaultBase(t *testing.T) {
	t.Setenv("KUBECONFIG_BASE_DIR", "")
	const uploaded = "/data/config/01cloud/3f2a9c1e-7b4d-4e8a-9c0f-2d6e5a1b7f90"

	tests := []struct {
		name    string
		path    string
		want    string
		wantErr bool
	}{
		{"empty keeps in-cluster fallback", "", "", false},
		{"uploaded cluster config", uploaded, uploaded, false},
		{"ci cluster config", "/data/config/bucket/object/kubeconfig", "/data/config/bucket/object/kubeconfig", false},
		{"cleaned inside base", "/data/config/01cloud/../01cloud/abc", "/data/config/01cloud/abc", false},
		{"relative", "data/config/01cloud/abc", "", true},
		{"dot-dot escape", "/data/config/../backup/database/x.json", "", true},
		{"outside base", "/etc/passwd", "", true},
		{"base itself", "/data/config", "", true},
		{"sibling prefix", "/data/configs/abc", "", true},
		{"file named like dot-dot inside base", "/data/config/..abc", "/data/config/..abc", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateKubeconfigPath(tt.path)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidKubeconfigPath) {
					t.Fatalf("err = %v, want ErrInvalidKubeconfigPath", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateKubeconfigPath_CustomBase(t *testing.T) {
	base := t.TempDir()
	t.Setenv("KUBECONFIG_BASE_DIR", base+"/")

	if _, err := ValidateKubeconfigPath(base + "/kubeconfig"); err != nil {
		t.Errorf("path in custom base rejected: %v", err)
	}
	if _, err := ValidateKubeconfigPath("/data/config/01cloud/abc"); !errors.Is(err, ErrInvalidKubeconfigPath) {
		t.Errorf("default base accepted while custom base set, err = %v", err)
	}
}

func TestValidateKubeconfigPath_RelativeBaseRejectsAll(t *testing.T) {
	t.Setenv("KUBECONFIG_BASE_DIR", "relative/dir")

	if _, err := ValidateKubeconfigPath("/data/config/01cloud/abc"); !errors.Is(err, ErrInvalidKubeconfigPath) {
		t.Errorf("err = %v, want ErrInvalidKubeconfigPath", err)
	}
}

func TestGetClientset_RejectsPathOutsideBase(t *testing.T) {
	t.Setenv("KUBECONFIG_BASE_DIR", t.TempDir())

	if _, err := GetClientset("/etc/passwd"); !errors.Is(err, ErrInvalidKubeconfigPath) {
		t.Errorf("err = %v, want ErrInvalidKubeconfigPath", err)
	}
}
