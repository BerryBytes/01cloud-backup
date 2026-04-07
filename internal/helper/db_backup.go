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
	"fmt"
	"os"

	"github.com/berrybytes/01cloud-backup/internal/model"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

func StoreEnvDataForBackup(bid int64, namespace string, data *model.EnvironmentWithAddons) error {
	backupDataDir := getDataBackupPath(namespace)
	if _, err := os.Stat(backupDataDir); os.IsNotExist(err) {
		err := os.MkdirAll(backupDataDir, os.ModeDir)
		if err != nil {
			log.Error("error creating directories :: ", err)
			return err
		}
	}
	backupFile := fmt.Sprintf("%s/%d.json", backupDataDir, bid)
	_, err := os.Create(backupFile)
	if err != nil {
		log.Error("error creating db backup file :: ", err)
		return err
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Error("error marshaling JSON:", err)
		return err
	}
	err = os.WriteFile(backupFile, jsonData, os.ModeAppend)
	if err != nil {
		log.Error("error writing JSON to file:", err)
		return err
	}
	return nil
}

func GetEnvDataFromBackupFile(bid int64, namespace string) (*model.EnvironmentWithAddons, error) {
	data := &model.EnvironmentWithAddons{}
	backupDataDir := getDataBackupPath(namespace)
	backupFile := fmt.Sprintf("%s/%d.json", backupDataDir, bid)
	jsonData, err := os.ReadFile(backupFile)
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
	backupDataDir := getDataBackupPath(namespace)
	backupFile := fmt.Sprintf("%s/%d.json", backupDataDir, bid)
	err := os.Remove(backupFile)
	if err != nil {
		log.Error("error while deleting backup file :: ", err)
		return err
	}
	return nil
}

func getDataBackupPath(namespace string) string {
	dbBackupPath := os.Getenv("DB_BACKUP_PATH")
	if dbBackupPath == "" {
		dbBackupPath = "/data/backup/database/"
	}
	backupDataDir := dbBackupPath + namespace
	return backupDataDir
}
