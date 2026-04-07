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

package model

import (
	"fmt"
	"strconv"

	pb "github.com/berrybytes/01cloud-backup/pkg/proto/backup"
)

// The actual Backup Message that emits out from grpc
type BackupMessage struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Namespace       string  `json:"namespace"`
	EnvironmentType string  `json:"environment_type"`
	Snapshot        string  `json:"snapshot"`
	Preserved       bool    `json:"preserved"`
	Label           []Label `json:"label"`
	Created         int64   `json:"created"`
	Completed       int64   `json:"completed"`
	Restored        int64   `json:"restored"`
	Duration        int64   `json:"duration"`
	Status          string  `json:"status"`
	Details         string  `json:"details"`
	TriggeredBy     string  `json:"triggered_by"`
	TriggeredByName string  `json:"triggered_by_name"`
	Remarks         string  `json:"remarks"`
}

type BackupSetting struct {
	Enabled       bool   `json:"enabled"`
	Namespace     string `json:"namespace"`
	Schedule      string `json:"schedule"`
	ScheduleType  string `json:"schedule_type"`
	Retention     string `json:"retention"`
	Emails        string `json:"emails"`
	Details       string `json:"details"`
	LastUpdated   int64  `json:"last_updated"`
	LastUpdatedBy string `json:"last_updated_by"`
}

type Label struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type AddLabel struct {
	ID    int64   `json:"id"`
	Path  string  `json:"path"`
	Label []Label `json:"label"`
}

// convert grpc message to Backup message
func (m *BackupMessage) FromGrpc(pbm *pb.BackupMessage) {
	m.ID = pbm.Id
	m.Namespace = pbm.Namespace
	m.Name = pbm.Name
	m.EnvironmentType = pbm.EnvironmentType
	m.Snapshot = pbm.Snapshot
	m.Preserved = pbm.Preserved
	m.Created = pbm.Created
	m.Restored = pbm.Restored
	m.Status = pbm.Status
	m.Duration = pbm.Duration
	m.TriggeredByName = pbm.TriggeredByName
	m.TriggeredBy = fmt.Sprint(pbm.TriggeredBy)
	m.Remarks = pbm.Remarks
	for _, data := range pbm.Label {
		label := Label{
			Key:   data.Key,
			Value: data.Value,
		}
		m.Label = append(m.Label, label)
	}
}

// convert Backup message to grpc message
func (m *BackupMessage) ToGrpc(pbm *pb.BackupMessage) {
	base := 10
	bitSize := 64
	pbm.Id = m.ID
	pbm.Namespace = m.Namespace
	pbm.Name = m.Name
	pbm.EnvironmentType = m.EnvironmentType
	pbm.Snapshot = m.Snapshot
	pbm.Preserved = m.Preserved
	pbm.Created = m.Created
	pbm.Restored = m.Restored
	pbm.Status = m.Status
	pbm.Duration = m.Duration
	pbm.TriggeredByName = m.TriggeredByName
	triggerBy, _ := strconv.ParseInt(m.TriggeredBy, base, bitSize)
	pbm.TriggeredBy = triggerBy
	pbm.Remarks = m.Remarks
	for _, data := range m.Label {
		label := pb.Label{
			Key:   data.Key,
			Value: data.Value,
		}
		pbm.Label = append(pbm.Label, &label)
	}
}

func (m *Label) FromGrpc(pbm *pb.Label) {
	m.Key = pbm.Key
	m.Value = pbm.Value
}

type NotifyBackup struct {
	Name            string `json:"name"`
	Namespace       string `json:"namespace"`
	Resource        string `json:"resource"`
	Status          string `json:"status"`
	Message         string `json:"message"`
	Emails          string `json:"emails"`
	TriggeredBy     string `json:"triggered_by"`
	TriggeredByName string `json:"triggered_by_name"`
	Type            string `json:"type"`
	Created         int64  `json:"created"`
	Duration        int64  `json:"duration"`
	Completed       int64  `json:"completed"`
}
