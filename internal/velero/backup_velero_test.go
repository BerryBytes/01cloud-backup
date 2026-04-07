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

package velero

import (
	"testing"

	"github.com/berrybytes/01cloud-backup/internal/helper"
	"github.com/berrybytes/01cloud-backup/internal/model"
	v1 "github.com/vmware-tanzu/velero/pkg/generated/clientset/versioned/typed/velero/v1"
	"github.com/vmware-tanzu/velero/pkg/generated/clientset/versioned/typed/velero/v1/fake"
	test "k8s.io/client-go/testing"
)

func NewTest() *Client {
	var conf v1.VeleroV1Interface = &fake.FakeVeleroV1{Fake: &test.Fake{}}
	return &Client{client: conf, path: ""}
}

func TestVeleroClient_Create(t *testing.T) {
	client := NewTest()
	tests := []struct {
		name    string
		message *model.BackupMessage
		want    *model.BackupMessage
		wantErr bool
	}{
		{
			"test",
			&model.BackupMessage{Name: "test", Namespace: "ns1", EnvironmentType: helper.TagHelm},
			&model.BackupMessage{},
			false,
		},
		{
			"test",
			&model.BackupMessage{Name: "test1", Namespace: "ns2", EnvironmentType: helper.TagEnv},
			&model.BackupMessage{},
			false,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.Create(tt.message)
			// scopelint:ignore
			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestVeleroClient_Delete(t *testing.T) {
	client := NewTest()
	tests := []struct {
		name    string
		id      int64
		wantErr bool
	}{
		{
			"test1",
			1,
			false,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if err := client.Delete(tt.name, tt.name); (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// func TestVeleroClient_GetSetting(t *testing.T) {
// 	client := NewTest()
// 	tests := []struct {
// 		name    string
// 		want    string
// 		wantErr bool
// 	}{
// 		{
// 			"hello",
// 			"{\"there\":\"world\"}",
// 			false,
// 		},
// 		{
// 			"there",
// 			"{\"there\":\"world\"}",
// 			false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		tt := tt
// 		t.Run(tt.name, func(t *testing.T) {
// 			_, err := client.GetSetting(tt.name)
// 			if (err != nil) != tt.wantErr {
// 				t.Errorf("GetSetting() error = %v, wantErr %v", err, tt.wantErr)
// 				return
// 			}
// 		})
// 	}
// }

func TestVeleroClient_List(t *testing.T) {
	client := NewTest()
	tests := []struct {
		name    string
		wantErr bool
	}{
		{
			"name",
			false,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.List(tt.name, 1, 1)
			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

// func TestVeleroClient_Restore(t *testing.T) {
// 	client := NewTest()
// 	tests := []struct {
// 		name            string
// 		environmentType string
// 		id              int64
// 		wantErr         bool
// 	}{
// 		{
// 			"name",
// 			helper.TagHelm,
// 			1,
// 			false,
// 		},
// 		{
// 			"name",
// 			helper.TagEnv,
// 			2,
// 			false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		tt := tt
// 		t.Run(tt.name, func(t *testing.T) {
// 			if err := client.Restore(tt.name, tt.name, tt.name, tt.environmentType); (err != nil) != tt.wantErr {
// 				t.Errorf("Preserve() error = %v, wantErr %v", err, tt.wantErr)
// 			}
// 		})
// 	}
// }

// func TestVeleroClient_SaveSetting(t *testing.T) {
// 	client := NewTest()
// 	type args struct {
// 		namespace string
// 		data      *model.BackupSetting
// 	}
// 	tests := []struct {
// 		name    string
// 		args    args
// 		wantErr bool
// 	}{
// 		{
// 			"name",
// 			args{
// 				namespace: "hello",
// 				data:      &model.BackupSetting{Namespace: "hello"},
// 			},
// 			false,
// 		},
// 		{
// 			"name",
// 			args{
// 				namespace: "there",
// 				data:      &model.BackupSetting{Namespace: "there"},
// 			},
// 			false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		tt := tt
// 		t.Run(tt.name, func(t *testing.T) {
// 			if err := client.SaveSetting(tt.args.namespace, tt.args.data); (err != nil) != tt.wantErr {
// 				t.Errorf("SaveSetting() error = %v, wantErr %v", err, tt.wantErr)
// 			}
// 		})
// 	}
// }
