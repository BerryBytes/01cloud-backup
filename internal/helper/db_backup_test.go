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

package helper

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/berrybytes/01cloud-backup/internal/model"
)

func TestEnvDataBackupFile_RoundTrip(t *testing.T) {
	base := t.TempDir()
	t.Setenv("DB_BACKUP_PATH", base) // no trailing slash on purpose
	const ns = "zerone-stable-12-34"
	const bid = int64(42)

	if err := StoreEnvDataForBackup(bid, ns, &model.EnvironmentWithAddons{}); err != nil {
		t.Fatalf("store: %v", err)
	}

	dir := filepath.Join(base, ns)
	file := filepath.Join(dir, "42.json")
	assertMode(t, dir, true)
	assertMode(t, file, false)

	if _, err := GetEnvDataFromBackupFile(bid, ns); err != nil {
		t.Fatalf("get: %v", err)
	}
	// Storing again overwrites the existing file.
	if err := StoreEnvDataForBackup(bid, ns, &model.EnvironmentWithAddons{}); err != nil {
		t.Fatalf("store again: %v", err)
	}
	if err := DeleteEnvDataBackupFile(uint64(bid), ns); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("file still present after delete, stat err = %v", err)
	}
}

// assertMode checks the owner can use the path and that it is never
// writable by group or readable by others. Exact bits depend on the umask.
func assertMode(t *testing.T, path string, isDir bool) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.IsDir() != isDir {
		t.Fatalf("%s: IsDir = %v, want %v", path, info.IsDir(), isDir)
	}
	perm := info.Mode().Perm()
	ownerNeed := os.FileMode(0o600)
	if isDir {
		ownerNeed = 0o700
	}
	if perm&ownerNeed != ownerNeed {
		t.Errorf("%s: mode %v missing owner bits %v", path, perm, ownerNeed)
	}
	if perm&0o027 != 0 {
		t.Errorf("%s: mode %v has group-write or other bits", path, perm)
	}
}

func TestEnvDataBackupFile_RejectsInvalidNamespace(t *testing.T) {
	base := t.TempDir()
	t.Setenv("DB_BACKUP_PATH", base)

	for _, ns := range []string{"", "..", "../etc", "a/b", "/abs", "UPPER", "ns.with.dots"} {
		t.Run(ns, func(t *testing.T) {
			if err := StoreEnvDataForBackup(1, ns, &model.EnvironmentWithAddons{}); !errors.Is(err, ErrInvalidNamespace) {
				t.Errorf("store err = %v, want ErrInvalidNamespace", err)
			}
			if _, err := GetEnvDataFromBackupFile(1, ns); !errors.Is(err, ErrInvalidNamespace) {
				t.Errorf("get err = %v, want ErrInvalidNamespace", err)
			}
			if err := DeleteEnvDataBackupFile(1, ns); !errors.Is(err, ErrInvalidNamespace) {
				t.Errorf("delete err = %v, want ErrInvalidNamespace", err)
			}
		})
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("invalid namespaces created %d entries in base dir", len(entries))
	}
}

func TestGetDataBackupPath_Default(t *testing.T) {
	t.Setenv("DB_BACKUP_PATH", "")
	got, err := getDataBackupPath("zerone-stable-12-34-ci")
	if err != nil {
		t.Fatal(err)
	}
	if want := "/data/backup/database/zerone-stable-12-34-ci"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
