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
	"time"

	"github.com/jinzhu/gorm/dialects/postgres"
	"gorm.io/gorm"
)

type Environment struct {
	gorm.Model
	Name               string           `gorm:"size:255;not null;" json:"name"`
	ApplicationID      uint64           `gorm:"default:0" json:"application_id"`
	ResourceID         uint64           `gorm:"not null;" json:"resource_id"`
	PluginVersionID    uint64           `gorm:"not null;" json:"plugin_version_id"`
	Replicas           uint16           `gorm:"not null;" json:"replicas"`
	GitURL             string           `gorm:"size:255;null;" json:"git_url"`
	GitBranch          string           `gorm:"size:255;null;" json:"git_branch"`
	ImageTag           string           `gorm:"size:255;null;" json:"image_tag"`
	ImageURL           string           `gorm:"size:255;null;" json:"image_url"`
	ServiceType        int              `gorm:"default:0;" json:"service_type"` // template/git/image
	Variables          postgres.Jsonb   `sql:"json" json:"variables"`
	Version            postgres.Jsonb   `sql:"json" json:"version"`
	OtherVersion       postgres.Jsonb   `json:"other_version"`
	UserVariables      postgres.Jsonb   `sql:"json" json:"user_variables"`
	Active             bool             `gorm:"not null;" json:"active"`
	ApplyImmediately   bool             `gorm:"default:false;" json:"apply_immediately"`
	Attributes         postgres.Jsonb   `sql:"json" json:"attributes"`
	AutoScaler         postgres.Jsonb   `json:"auto_scaler"`
	Storage            []*Storage       `gorm:"foreignkey:EnvironmentID;association_foreignkey:ID"`
	CronJob            []*CronJob       `gorm:"foreignkey:EnvironmentID;association_foreignkey:ID"`
	InitContainers     []*InitContainer `gorm:"foreignkey:EnvironmentID;association_foreignkey:ID"`
	DeploymentStrategy postgres.Jsonb   `sql:"json" json:"deployment_strategy"`
	LoadBalancerID     uint64           `gorm:"default:0" json:"load_balancer_id"`
	ParentID           uint64           `gorm:"default:0" json:"parent_id"`
	ExternalSecret     postgres.Jsonb   `json:"external_secret"`
	Scripts            postgres.Jsonb   `json:"scripts"`
	OperatorPayload    postgres.Jsonb   `gorm:"null" json:"operator_payload"`
	Schedules          postgres.Jsonb   `gorm:"null" json:"schedules"`
	FileManagerEnabled *time.Time       `gorm:"default:null;" json:"file_manager_enabled"`
	ExternalLogging    postgres.Jsonb   `json:"external_logging"`
	ErrorMessage       postgres.Jsonb   `json:"error_message"`
	Setting            postgres.Jsonb   `json:"setting"`
}

type EnvironmentWithAddons struct {
	Environment *Environment  `json:"environment"`
	Addons      []Environment `json:"addons"`
}

type Storage struct {
	gorm.Model
	EnvironmentID uint    `json:"environment_id"`
	Name          string  `gorm:"size:255;not null;" json:"name"`
	VolumeName    *string `gorm:"size:255;null;" json:"volume_name"`
	AccessModes   *string `gorm:"size:255;null;" json:"access_modes"`
	MountPath     *string `gorm:"size:255;null;" json:"mount_path"`
	StorageType   *string `gorm:"size:255;null;" json:"storage_type"`
	AttachedTo    *string `gorm:"size:255;null;" json:"attached_to"`
	Capacity      uint64  `gorm:"not null;" json:"capacity"`
	UsedStorage   *uint64 `gorm:"default 0;" json:"used_storage"`
	Active        bool    `gorm:"default true;" json:"active"`
	UserID        uint    `gorm:"default:0;" json:"user_id"`
}

type CronJob struct {
	gorm.Model
	EnvironmentID              uint
	Image                      string         `gorm:"size:255;not null;" json:"image"`
	Name                       string         `gorm:"size:255;not null;" json:"name"`
	RestartPolicy              *string        `gorm:"size:255;null;" json:"restart_policy"`
	ConcurrentPolicy           *string        `gorm:"size:255;null;" json:"concurrent_policy"`
	Command                    string         `gorm:"not null;" json:"command"`
	Labels                     postgres.Jsonb `json:"labels"`
	Schedule                   string         `gorm:"size:255;not null;" json:"schedule"`
	StartingDeadlineSeconds    *int64         `gorm:"null;" json:"starting_deadline_seconds"`
	FailedJobsHistoryLimit     *int32         `gorm:"null;" json:"failed_jobs_history_limit"`
	SuccessfulJobsHistoryLimit *int32         `gorm:"null;" json:"successful_job_history_limit"`
	Suspend                    *bool          `gorm:"default false;" json:"suspend"`
	UserID                     uint64         `gorm:"default:0;" json:"user_id"`
}

type InitContainer struct {
	gorm.Model
	EnvironmentID uint
	Image         string `gorm:"size:255;not null;" json:"image"`
	Name          string `gorm:"size:255;not null;" json:"name"`
	Command       string `gorm:"not null;" json:"command"`
}
