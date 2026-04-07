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

package repository

import (
	"github.com/berrybytes/01cloud-backup/internal/model"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepo(db *gorm.DB) RepoInterface {
	return &Repository{DB: db}
}

type RepoInterface interface {
	GetEnvironmentByID(eid uint64) (*model.Environment, error)
	UpdateEnvironment(data *model.Environment) (*model.Environment, error)
	GetEnvironmentAddons(eid uint64) ([]model.Environment, error)
}
