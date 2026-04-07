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
)

func (r *Repository) GetEnvironmentByID(eid uint64) (*model.Environment, error) {
	data := &model.Environment{}
	err := r.DB.Model(&model.Environment{}).
		Preload("CronJob").
		Preload("Storage").
		Preload("InitContainers").
		Where("id = ?", eid).Take(&data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (r *Repository) UpdateEnvironment(data *model.Environment) (*model.Environment, error) {
	err := r.DB.Model(data).Save(&data).Error
	if err != nil {
		return nil, err
	}
	if len(data.Storage) > 0 {
		r.DB.Model(data.Storage).Save(&data.Storage)
	}
	if len(data.CronJob) > 0 {
		r.DB.Model(data.CronJob).Save(&data.CronJob)
	}
	if len(data.InitContainers) > 0 {
		r.DB.Model(data.InitContainers).Save(&data.InitContainers)
	}
	return data, nil
}

func (r *Repository) GetEnvironmentAddons(eid uint64) ([]model.Environment, error) {
	datas := []model.Environment{}
	err := r.DB.Model(&model.Environment{}).Where("parent_id = ?", eid).Find(&datas).Error
	if err != nil {
		return nil, err
	}
	return datas, err
}
