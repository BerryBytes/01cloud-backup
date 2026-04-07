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

package backup

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/berrybytes/01cloud-backup/internal/common"
	"github.com/berrybytes/01cloud-backup/internal/helper"
	"github.com/berrybytes/01cloud-backup/internal/model"
	"github.com/berrybytes/01cloud-backup/internal/repository"
	"github.com/berrybytes/01cloud-backup/internal/velero"
	pb "github.com/berrybytes/01cloud-backup/pkg/proto/backup"
	"github.com/gorhill/cronexpr"
	log "github.com/sirupsen/logrus"
)

// The server type grpc connection uses to perform action
type Server struct {
	pb.UnimplementedBackupServer
	client ClientSelectInterface
	repo   repository.RepoInterface
}

// The interface for client to perform actual backup action
type ClientInterface interface {
	Create(message *model.BackupMessage) (*model.BackupMessage, error)
	List(namespace string, page, limit int64) ([]*model.BackupMessage, error)
	Detail(namespace, name string) (*model.BackupMessage, error)
	Restore(namespace, name, triggered string, environmentType string) error
	RestoreList(namespace string, page, limit int64) ([]*model.BackupMessage, error)
	Delete(namespace, name string) error
	GetSetting(namespace string) (*model.BackupSetting, error)
	SaveSetting(namespace string, data *model.BackupSetting) error
	GetBackupByID(id string) ([]*model.BackupMessage, error)
	PreserveBackup(name string, isPreserved bool) error
	UpdateScheduleBackupID(name, id string) error
	AddLabelBackup(name string, data []model.Label) error
}

// creating new server selecting the appropriate client
func NewServer() *Server {
	var cl ClientSelectInterface = &csi{}
	repo := repository.NewRepo(helper.InitializeDB())
	return &Server{
		client: cl,
		repo:   repo,
	}
}

type ClientSelectInterface interface {
	getClient(path string) ClientInterface
}

type csi struct{}

func (c *csi) getClient(path string) ClientInterface {
	var vc ClientInterface = velero.New(path)
	return vc
}

func getRandomNumber() int64 {
	const MagicNum = 999999999999
	n, err := rand.Int(rand.Reader, big.NewInt(MagicNum))
	if err != nil {
		log.Print(err)
	}
	return (*n).Int64()
}

// The remote grpc create backup request
func (s *Server) CreateBackup(ctx context.Context, req *pb.CreateBackupRequest) (*pb.CreateBackupResponse, error) {
	log.Infof("Create backup received for %v", req.Backup.Namespace)
	m := &model.BackupMessage{}
	m.FromGrpc(req.Backup)
	m.ID = getRandomNumber()
	m.Name = fmt.Sprintf("%s-%s-backup", m.Namespace, time.Now().Format("2006-01-02-15-04-05"))
	message, err := s.client.getClient(req.Path).Create(m)
	if err != nil {
		log.Errorf("error in creating :: %v", err)
		return &pb.CreateBackupResponse{Ok: false}, err
	}
	log.Debug("create backup response :: ", message)
	id := helper.GetIDFromNamespace(m.Namespace)
	envID, _ := strconv.ParseUint(id, helper.ParseBase, helper.ParseInt64)
	env, err := s.repo.GetEnvironmentByID(envID)
	if err != nil {
		return &pb.CreateBackupResponse{Ok: false}, err
	}
	envWithAddons := &model.EnvironmentWithAddons{}
	addons, _ := s.repo.GetEnvironmentAddons(envID)
	envWithAddons.Addons = addons
	envWithAddons.Environment = env
	err = helper.StoreEnvDataForBackup(m.ID, m.Namespace, envWithAddons)
	if err != nil {
		return &pb.CreateBackupResponse{Ok: false}, err
	}
	return &pb.CreateBackupResponse{Ok: true}, nil
}

func (s *Server) ListBackup(ctx context.Context, req *pb.ListBackupRequest) (*pb.ListBackupResponse, error) {
	log.Infof("List backup received for %v", req.Namespace)
	backups, err := s.client.getClient(req.Path).List(req.Namespace, req.Page, req.Limit)
	if err != nil {
		log.Errorf("error in fetching :: %v", err)
		return &pb.ListBackupResponse{Ok: false}, err
	}
	res := []*pb.BackupMessage{}
	preserved := ListofPreserved(backups)
	nonPreservedCount := int(req.Limit) - len(preserved)
	nonCounter := 0
	for _, backup := range backups {
		b := &pb.BackupMessage{}
		if backup.ID == 0 {
			backup.ID = getRandomNumber()
			backup.ToGrpc(b)
			_ = s.client.getClient(req.Path).UpdateScheduleBackupID(backup.Name, fmt.Sprint(backup.ID))
		} else {
			backup.ToGrpc(b)
			if backup.Preserved {
				res = append(res, b)
			} else if nonCounter < nonPreservedCount {
				res = append(res, b)
				nonCounter++
			} else {
				_ = s.client.getClient(req.Path).Delete(b.Snapshot, b.Name)
			}
		}
	}
	if req.Limit != int64(common.GetBackupQuota(req.Namespace, req.Path)) {
		common.SetBackupQuota(req.Namespace, req.Path, req.Limit)
	}
	return &pb.ListBackupResponse{Ok: true, Backups: res}, nil
}

func (s *Server) RestoreListBackup(ctx context.Context, req *pb.RestoreListRequest) (*pb.RestoreListResponse, error) {
	log.Infof("List restores received for %v", req.Namespace)
	backups, err := s.client.getClient(req.Path).RestoreList(req.Namespace, req.Page, req.Limit)
	if err != nil {
		log.Errorf("error in fetching :: %v", err)
		return &pb.RestoreListResponse{Ok: false}, err
	}
	res := []*pb.BackupMessage{}
	for _, backup := range backups {
		b := &pb.BackupMessage{}
		backup.ToGrpc(b)
		res = append(res, b)
	}
	return &pb.RestoreListResponse{Ok: true, Backups: res}, nil
}

func (s *Server) DetailBackup(ctx context.Context, req *pb.DetailBackupRequest) (*pb.DetailBackupResponse, error) {
	messages, err := s.client.getClient(req.Path).GetBackupByID(fmt.Sprint(req.Id))
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return &pb.DetailBackupResponse{Ok: false}, errors.New("backup not found")
	}
	b := &pb.BackupMessage{}
	for _, message := range messages {
		backup, err := s.client.getClient(req.Path).Detail(message.Namespace, message.Name)
		if err != nil {
			return &pb.DetailBackupResponse{Ok: false}, err
		}
		message.Status = backup.Status
		message.ToGrpc(b)
	}
	return &pb.DetailBackupResponse{Ok: true, Backup: b}, nil
}

func (s *Server) PreserveBackup(ctx context.Context, req *pb.PreserveBackupRequest) (*pb.PreserveBackupResponse, error) {
	limit := 100
	message, err := s.client.getClient(req.Path).GetBackupByID(fmt.Sprint(req.Id))
	if err != nil {
		return nil, err
	}
	if len(message) == 0 {
		return &pb.PreserveBackupResponse{Ok: false}, errors.New("backup not found")
	}
	backups, err := s.client.getClient(req.Path).List(message[0].Namespace, 1, int64(limit))
	if err != nil {
		log.Errorf("error in fetching :: %v", err)
		return &pb.PreserveBackupResponse{Ok: false}, err
	}
	if req.Preserve && len(ListofPreserved(backups)) >= (common.GetBackupQuota(message[0].Namespace, req.Path)-1) {
		return &pb.PreserveBackupResponse{Ok: false}, errors.New("preserved quota exceeded ")
	}
	err = s.client.getClient(req.Path).PreserveBackup(message[0].Name, req.Preserve)
	if err != nil {
		return &pb.PreserveBackupResponse{Ok: false}, err
	}
	return &pb.PreserveBackupResponse{Ok: true}, nil
}

func (s *Server) AddLabelBackup(ctx context.Context, req *pb.AddLabelRequest) (*pb.AddLabelResponse, error) {
	message, err := s.client.getClient(req.Path).GetBackupByID(fmt.Sprint(req.Id))
	if err != nil {
		return nil, err
	}
	if len(message) == 0 {
		return &pb.AddLabelResponse{Ok: false}, errors.New("backup not found")
	}
	label := []model.Label{}
	for _, data := range req.Label {
		l := &model.Label{}
		l.FromGrpc(data)
		label = append(label, *l)
	}

	err = s.client.getClient(req.Path).AddLabelBackup(message[0].Name, label)
	if err != nil {
		return &pb.AddLabelResponse{Ok: false}, err
	}
	return &pb.AddLabelResponse{Ok: true}, nil
}

func (s *Server) RestoreBackup(ctx context.Context, req *pb.RestoreBackupRequest) (*pb.RestoreBackupResponse, error) {
	messages, err := s.client.getClient(req.Path).GetBackupByID(fmt.Sprint(req.Id))
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return &pb.RestoreBackupResponse{Ok: false}, errors.New("backup not found")
	}
	for _, message := range messages {
		err = s.client.getClient(req.Path).Restore(message.Namespace, message.Name, req.TriggeredByName, message.EnvironmentType)
		if err != nil {
			return &pb.RestoreBackupResponse{Ok: false}, err
		}
		env, err := helper.GetEnvDataFromBackupFile(req.Id, message.Namespace)
		if err != nil {
			return &pb.RestoreBackupResponse{Ok: false}, err
		}
		updatedEnv, err := s.repo.UpdateEnvironment(env.Environment)
		if err != nil {
			return &pb.RestoreBackupResponse{Ok: false}, err
		}
		for i := range env.Addons {
			addon := &env.Addons[i]
			_, err := s.repo.UpdateEnvironment(addon)
			if err != nil {
				log.Error("error updating addon environment :: ", err)
			}
		}
		log.Info("the updated env is :: ", updatedEnv)
	}
	return &pb.RestoreBackupResponse{Ok: true}, nil
}

func (s *Server) DeleteBackup(ctx context.Context, req *pb.DeleteBackupRequest) (*pb.DeleteBackupResponse, error) {
	messages, err := s.client.getClient(req.Path).GetBackupByID(fmt.Sprint(req.Id))
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return &pb.DeleteBackupResponse{Ok: false}, errors.New("backup not found")
	}
	for _, message := range messages {
		if message.Preserved {
			return nil, errors.New("cannot delete preserved backup ")
		}
		err := s.client.getClient(req.Path).Delete(message.Snapshot, message.Name)
		if err != nil {
			return &pb.DeleteBackupResponse{Ok: false}, err
		}
		err = helper.DeleteEnvDataBackupFile(uint64(message.ID), message.Namespace)
		if err != nil {
			return &pb.DeleteBackupResponse{Ok: false}, err
		}
	}
	return &pb.DeleteBackupResponse{Ok: true}, nil
}

func (s *Server) GetSettingBackup(ctx context.Context, req *pb.GetSettingBackupRequest) (*pb.GetSettingBackupResponse, error) {
	data, err := s.client.getClient(req.Path).GetSetting(req.Namespace)
	if err != nil {
		return &pb.GetSettingBackupResponse{Ok: false}, err
	}
	data.Emails = common.GetEmailNotification(req.Namespace, req.Path)
	d, err := json.Marshal(data)
	if err != nil {
		return &pb.GetSettingBackupResponse{Ok: false}, err
	}

	return &pb.GetSettingBackupResponse{Ok: true, JsonSetting: string(d)}, nil
}

func (s *Server) SaveSettingBackup(ctx context.Context, req *pb.SaveSettingBackupRequest) (*pb.SaveSettingBackupResponse, error) {
	setting := &model.BackupSetting{}
	err := json.Unmarshal([]byte(req.JsonSetting), setting)
	if err != nil {
		return &pb.SaveSettingBackupResponse{Ok: false}, err
	}
	setting.Namespace = req.Namespace
	err = common.SetEmailNotification(setting.Namespace, req.Path, setting.Emails)
	if err != nil {
		return nil, errors.New("unable to save email notification")
	}
	if setting.Enabled {
		exs, errs := cronexpr.Parse(setting.Schedule)
		if errs != nil {
			log.Error(errs)
			return nil, errs
		}
		t := 2
		dates := exs.NextN(time.Now(), uint(t))
		dateDiff := dates[1].Unix() - dates[0].Unix()
		if dateDiff < 6*60*60 {
			return nil, errors.New("scheduling expression must not be less than 6 hours")
		}
	}
	err = s.client.getClient(req.Path).SaveSetting(req.Namespace, setting)
	if err != nil {
		return &pb.SaveSettingBackupResponse{Ok: false}, err
	}
	return &pb.SaveSettingBackupResponse{Ok: true}, nil
}

func ListofPreserved(datas []*model.BackupMessage) []int {
	preservedIndex := []int{}
	for i, data := range datas {
		if data.Preserved {
			preservedIndex = append(preservedIndex, i)
		}
	}
	return preservedIndex
}
