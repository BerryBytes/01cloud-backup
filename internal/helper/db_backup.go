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
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/berrybytes/01cloud-backup/internal/model"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"k8s.io/apimachinery/pkg/util/validation"
)

func InitializeDB() *gorm.DB {
	dsn := fmt.Sprintf("host=%v port=%s user=%v password=%v dbname=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	return db
}

// Backup data directories and files are only used by this service.
const (
	backupDirMode  os.FileMode = 0o750
	backupFileMode os.FileMode = 0o640
)

// DefaultDBBackupPath is used when DB_BACKUP_PATH is not set.
const DefaultDBBackupPath = "/data/backup/database"

// ErrInvalidNamespace is returned when a namespace cannot be used as a
// backup directory name.
var ErrInvalidNamespace = errors.New("invalid namespace")

func StoreEnvDataForBackup(bid int64, namespace string, data *model.EnvironmentWithAddons) error {
	backupDataDir, err := getDataBackupPath(namespace)
	if err != nil {
		log.Error("invalid backup directory :: ", err)
		return err
	}
	if err := os.MkdirAll(backupDataDir, backupDirMode); err != nil {
		log.Error("error creating directories :: ", err)
		return err
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Error("error marshaling JSON:", err)
		return err
	}
	if err := os.WriteFile(backupFilePath(backupDataDir, bid), jsonData, backupFileMode); err != nil {
		log.Error("error writing JSON to file:", err)
		return err
	}
	return nil
}

func GetEnvDataFromBackupFile(bid int64, namespace string) (*model.EnvironmentWithAddons, error) {
	data := &model.EnvironmentWithAddons{}
	backupDataDir, err := getDataBackupPath(namespace)
	if err != nil {
		log.Error("invalid backup directory :: ", err)
		return nil, err
	}
	jsonData, err := os.ReadFile(backupFilePath(backupDataDir, bid))
	if err != nil {
		log.Error("error reading file :: ", err)
		return nil, err
	}
	err = json.Unmarshal(jsonData, &data)
	if err != nil {
		log.Error("error unmarshaling JSON :: ", err)
		return nil, err
	}
	return data, nil
}

func DeleteEnvDataBackupFile(bid uint64, namespace string) error {
	backupDataDir, err := getDataBackupPath(namespace)
	if err != nil {
		log.Error("invalid backup directory :: ", err)
		return err
	}
	err = os.Remove(filepath.Join(backupDataDir, fmt.Sprintf("%d.json", bid)))
	if err != nil {
		log.Error("error while deleting backup file :: ", err)
		return err
	}
	return nil
}

func backupFilePath(dir string, bid int64) string {
	return filepath.Join(dir, fmt.Sprintf("%d.json", bid))
}

// getDataBackupPath returns <DB_BACKUP_PATH>/<namespace>. The namespace must
// be a valid Kubernetes namespace name, so it cannot contain path separators
// or "..".
func getDataBackupPath(namespace string) (string, error) {
	if errs := validation.IsDNS1123Label(namespace); len(errs) > 0 {
		return "", fmt.Errorf("%w %q: %s", ErrInvalidNamespace, namespace, strings.Join(errs, "; "))
	}
	dbBackupPath := os.Getenv("DB_BACKUP_PATH")
	if dbBackupPath == "" {
		dbBackupPath = DefaultDBBackupPath
	}
	return filepath.Join(dbBackupPath, namespace), nil
}
