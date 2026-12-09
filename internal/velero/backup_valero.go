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
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/berrybytes/01cloud-backup/internal/common"
	"github.com/berrybytes/01cloud-backup/internal/helper"
	"github.com/berrybytes/01cloud-backup/internal/model"
	log "github.com/sirupsen/logrus"
	vev1 "github.com/vmware-tanzu/velero/pkg/apis/velero/v1"
	"github.com/vmware-tanzu/velero/pkg/backup"
	"github.com/vmware-tanzu/velero/pkg/client"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type Client struct {
	client VeleroV1Interface
	path   string
}

const DefaultBackupTTL = 30 * 24 * time.Hour
const DefaultBackupNS = "velero"
const StatusCreating = "Creating"
const StatusRestoring = "Restoring"
const StatusFailed = "Failed"

// New creates new velero client with default options.
// If the client cannot be built, the returned Client fails every call with
// that error instead of panicking on a nil client.
func New(path string) *Client {
	clean, err := common.ValidateKubeconfigPath(path)
	if err != nil {
		// Keep the rejected path (never ""), so methods that later call
		// common.GetClientset(v.path) are rejected too instead of falling
		// back to the in-cluster config.
		log.Error("rejected kube config path :: ", err)
		return &Client{client: NewUnavailableVeleroV1(err), path: path}
	}
	path = clean
	config, err := client.Config(path, "", "", 0, 0)
	if err != nil {
		log.Error("error building kube config :: ", err)
		return &Client{client: NewUnavailableVeleroV1(err), path: path}
	}
	vc, err := NewVeleroV1ForConfig(config)
	if err != nil {
		log.Error("error creating velero client :: ", err)
		return &Client{client: NewUnavailableVeleroV1(err), path: path}
	}
	return &Client{client: vc, path: path}
}

// ensureLabels initializes the label map so writes cannot panic on a Backup
// that was created without labels.
func ensureLabels(b *vev1.Backup) {
	if b.Labels == nil {
		b.Labels = map[string]string{}
	}
}

// GetManifest to actually get Kubernetes manifest setting for backup implementation
func getManifest(message *model.BackupMessage) *vev1.Backup {
	return &vev1.Backup{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Backup",
			APIVersion: "velero.io/v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: message.Name,
			Labels: map[string]string{
				"namespace":                  message.Namespace,
				"velero.io/storage-location": "default",
				"bid":                        fmt.Sprint(message.ID),
				"preserve":                   "false",
			},
			Annotations: map[string]string{
				"triggered_by":      message.TriggeredBy,
				"triggered_by_name": message.TriggeredByName,
				"remarks":           message.Remarks,
			},
		},
		Spec: vev1.BackupSpec{
			IncludedNamespaces: []string{message.Namespace},
			StorageLocation:    "default",
			TTL:                metav1.Duration{Duration: DefaultBackupTTL},
		},
	}
}

func getRestoreManifest(message *model.BackupMessage) *vev1.Restore {
	restorePvs := true
	return &vev1.Restore{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Backup",
			APIVersion: "velero.io/v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: fmt.Sprintf("%s.restore.%s", message.Name, time.Now().Format("2006-01-02-15-04-05")),
			Labels: map[string]string{
				"namespace": message.Namespace,
				"backup":    message.Name,
			},
			Annotations: map[string]string{
				"triggered_by":      message.TriggeredBy,
				"triggered_by_name": message.TriggeredByName,
				"remarks":           message.Remarks,
			},
		},
		Spec: vev1.RestoreSpec{
			BackupName:         message.Name,
			IncludedNamespaces: []string{message.Namespace},
			RestorePVs:         &restorePvs,
		},
	}
}

// func getScheduleManifest(message *model.BackupSetting) *vev1.Schedule {
// 	return &vev1.Schedule{
// 		TypeMeta: metav1.TypeMeta{
// 			Kind:       "Backup",
// 			APIVersion: "velero.io/v1",
// 		},
// 		ObjectMeta: metav1.ObjectMeta{
// 			Name: message.Namespace,
// 			Labels: map[string]string{
// 				"namespace": message.Namespace,
// 			},
// 			Annotations: map[string]string{
// 				"triggered_by_name": message.LastUpdatedBy,
// 				"emails":            message.Emails,
// 				"schedule_type":     message.ScheduleType,
// 			},
// 		},
// 		Spec: vev1.ScheduleSpec{
// 			Template: vev1.BackupSpec{
// 				IncludedNamespaces: []string{message.Namespace},
// 				TTL:                metav1.Duration{Duration: DefaultBackupTTL},
// 			},
// 			Schedule: message.Schedule,
// 		},
// 	}
// }

// Takes backup message and creates the actual backup in the related area
func (v *Client) Create(message *model.BackupMessage) (*model.BackupMessage, error) {
	vBackup := getManifest(message)
	created, err := v.client.Backups(DefaultBackupNS).Create(context.Background(), vBackup, metav1.CreateOptions{})
	if err != nil {
		log.Error(err)
		return &model.BackupMessage{}, err
	}
	log.Info("created :: ", created)
	// TODO snapshot
	// es, err := newExternalSnapshot(v.path)
	// if err != nil {
	// 	log.Error(err)
	// 	return &model.BackupMessage{}, err
	// }
	// err = es.CreateVolumeSnapshot(message)
	// if err != nil {
	// 	log.Error(err)
	// 	return &model.BackupMessage{}, err
	// }
	js, _ := json.Marshal(created)
	m := &model.BackupMessage{
		ID:              message.ID,
		Name:            created.Name,
		Namespace:       message.Namespace,
		EnvironmentType: message.EnvironmentType,
		Snapshot:        string(created.UID),
		Details:         string(js),
		Created:         created.CreationTimestamp.Unix(),
		Status:          string(created.Status.Phase),
		TriggeredBy:     message.TriggeredBy,
		TriggeredByName: message.TriggeredByName,
		Remarks:         message.Remarks,
	}
	go v.sendStatus(message.Namespace, created.Name, message.EnvironmentType, StatusCreating)
	return m, nil
}

func (v *Client) sendStatus(namespace, name, environmentType, defaultStatus string) {
	const magicNum = 6
	ticker := time.NewTicker(time.Second * magicNum)
	exit := time.NewTicker(time.Minute * magicNum)
	defer ticker.Stop()
	defer exit.Stop()
	counter := 0
	lastStatus := ""
	const maxCounter = 3
	finalStatus := map[string]bool{"Completed": true, StatusFailed: true, "PartiallyFailed": true, "FailedValidation": true}
	for {
		select {
		case <-exit.C:
			return
		case <-ticker.C:
			m, err := v.Detail(namespace, name)
			if err != nil {
				if m == nil {
					m = &model.BackupMessage{}
				}
				m.Status = err.Error()
				if defaultStatus != "" {
					m.Status = defaultStatus
				}
			}
			m.EnvironmentType = environmentType
			helper.SendWebsocket(m)
			if lastStatus != m.Status {
				lastStatus = m.Status
				counter = 0
			} else if _, ok := finalStatus[lastStatus]; ok {
				counter++
			}
			if counter > maxCounter {
				setting, _ := v.GetSetting(m.Namespace)
				helper.CheckBackupStatus(m, defaultStatus, setting)
				return
			}
		}
	}
}

// Lists the backups available in the system
func (v *Client) List(namespace string, page, limit int64) ([]*model.BackupMessage, error) {
	recent := []*model.BackupMessage{}
	datas, err := v.client.Backups(DefaultBackupNS).List(context.Background(),
		metav1.ListOptions{LabelSelector: fmt.Sprintf("namespace=%s", namespace)})
	if err != nil {
		log.Error(err)
		return []*model.BackupMessage{}, err
	}

	sort.Slice(datas.Items, func(i, j int) bool {
		return !datas.Items[i].CreationTimestamp.Before(&datas.Items[j].CreationTimestamp)
	})
	for dataIndex := range datas.Items {
		js, _ := json.Marshal(datas.Items[dataIndex])
		start := datas.Items[dataIndex].Status.StartTimestamp
		comp := datas.Items[dataIndex].Status.CompletionTimestamp
		var duration, bid int64
		if start != nil && comp != nil {
			duration = comp.Unix() - start.Unix()
		}
		if id, ok := datas.Items[dataIndex].Labels["bid"]; ok {
			base := 10
			bitSize := 64
			bid, _ = strconv.ParseInt(id, base, bitSize)
		}
		isPreserved := false
		if preserve, ok := datas.Items[dataIndex].Labels["preserve"]; ok {
			isPreserved, _ = strconv.ParseBool(preserve)
		}
		labels := []model.Label{}
		for key, value := range datas.Items[dataIndex].Labels {
			label := model.Label{
				Key:   key,
				Value: value,
			}
			labels = append(labels, label)
		}
		recent = append(recent, &model.BackupMessage{
			ID:              bid,
			Name:            datas.Items[dataIndex].Name,
			Namespace:       namespace,
			Snapshot:        string(datas.Items[dataIndex].UID),
			Details:         string(js),
			Preserved:       isPreserved,
			Label:           labels,
			Created:         datas.Items[dataIndex].CreationTimestamp.Unix(),
			Status:          string(datas.Items[dataIndex].Status.Phase),
			Duration:        duration,
			TriggeredBy:     datas.Items[dataIndex].Annotations["triggered_by"],
			TriggeredByName: datas.Items[dataIndex].Annotations["triggered_by_name"],
			Remarks:         datas.Items[dataIndex].Annotations["remarks"],
		})
	}
	return recent, nil
}

// Lists the backups available in the system
func (v *Client) GetBackupByID(id string) ([]*model.BackupMessage, error) {
	datas, err := v.client.Backups(DefaultBackupNS).List(context.Background(),
		metav1.ListOptions{Limit: 1, LabelSelector: fmt.Sprintf("bid=%s", id)})
	if err != nil {
		log.Error(err)
		return []*model.BackupMessage{}, err
	}
	recent := []*model.BackupMessage{}
	sort.Slice(datas.Items, func(i, j int) bool {
		return !datas.Items[i].CreationTimestamp.Before(&datas.Items[j].CreationTimestamp)
	})
	for dataIndex := range datas.Items {
		js, _ := json.Marshal(datas.Items[dataIndex])
		start := datas.Items[dataIndex].Status.StartTimestamp
		comp := datas.Items[dataIndex].Status.CompletionTimestamp
		var duration int64
		if start != nil && comp != nil {
			duration = comp.Unix() - start.Unix()
		}
		namespace := ""
		if ns, ok := datas.Items[dataIndex].Labels["namespace"]; ok {
			namespace = ns
		}
		recent = append(recent, &model.BackupMessage{
			Name:            datas.Items[dataIndex].Name,
			Namespace:       namespace,
			Snapshot:        string(datas.Items[dataIndex].UID),
			Details:         string(js),
			Created:         datas.Items[dataIndex].CreationTimestamp.Unix(),
			Status:          string(datas.Items[dataIndex].Status.Phase),
			Duration:        duration,
			TriggeredBy:     datas.Items[dataIndex].Annotations["triggered_by"],
			TriggeredByName: datas.Items[dataIndex].Annotations["triggered_by_name"],
			Remarks:         datas.Items[dataIndex].Annotations["remarks"],
		})
	}
	return recent, nil
}

// Lists the backups available in the system
func (v *Client) PreserveBackup(name string, isPreserved bool) error {
	data, err := v.client.Backups(DefaultBackupNS).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	ensureLabels(data)
	data.Labels["preserve"] = fmt.Sprint(isPreserved)
	_, err = v.client.Backups(DefaultBackupNS).Update(context.Background(), data, metav1.UpdateOptions{})
	if err != nil {
		return err
	}
	return nil
}
func (v *Client) AddLabelBackup(name string, label []model.Label) error {
	data, err := v.client.Backups(DefaultBackupNS).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}
	ensureLabels(data)
	for _, i := range label {
		data.Labels[i.Key] = i.Value
	}
	_, err = v.client.Backups(DefaultBackupNS).Update(context.Background(), data, metav1.UpdateOptions{})
	if err != nil {
		return err
	}
	return nil
}

// Lists the backups available in the system
func (v *Client) RestoreList(namespace string, page, limit int64) ([]*model.BackupMessage, error) {
	datas, err := v.client.Restores(DefaultBackupNS).List(context.Background(),
		metav1.ListOptions{LabelSelector: fmt.Sprintf("namespace=%s", namespace)})
	if err != nil {
		log.Error(err)
		return []*model.BackupMessage{}, err
	}
	recent := []*model.BackupMessage{}
	sort.Slice(datas.Items, func(i, j int) bool {
		return !datas.Items[i].CreationTimestamp.Before(&datas.Items[j].CreationTimestamp)
	})
	for dataIndex := range datas.Items {
		js, _ := json.Marshal(datas.Items[dataIndex])
		recent = append(recent, &model.BackupMessage{
			Name:            datas.Items[dataIndex].Name,
			Namespace:       namespace,
			Snapshot:        string(datas.Items[dataIndex].UID),
			Details:         string(js),
			Created:         datas.Items[dataIndex].CreationTimestamp.Unix(),
			Status:          string(datas.Items[dataIndex].Status.Phase),
			TriggeredBy:     datas.Items[dataIndex].Annotations["triggered_by"],
			TriggeredByName: datas.Items[dataIndex].Annotations["triggered_by_name"],
			Remarks:         datas.Items[dataIndex].Annotations["remarks"],
		})
	}
	return recent, nil
}

func (v *Client) Detail(namespace, name string) (*model.BackupMessage, error) {
	data, err := v.client.Backups(DefaultBackupNS).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		log.Error(err)
		return nil, err
	}
	js, _ := json.Marshal(data)
	start := data.Status.StartTimestamp
	comp := data.Status.CompletionTimestamp
	var completed int64
	var duration int64
	if start != nil && comp != nil {
		completed = comp.Unix()
		duration = comp.Unix() - start.Unix()
	}
	triggered := data.Annotations["triggered_by_name"]
	if triggered == "" {
		triggered = "system"
	}
	return &model.BackupMessage{
		Name:            data.Name,
		Namespace:       namespace,
		Snapshot:        string(data.UID),
		Details:         string(js),
		Created:         data.CreationTimestamp.Unix(),
		Completed:       completed,
		Status:          string(data.Status.Phase),
		Duration:        duration,
		TriggeredBy:     data.Annotations["triggered_by"],
		TriggeredByName: triggered,
	}, nil
}

// Restore this specific backup
func (v *Client) Restore(namespace, name, triggered, environmentType string) error {
	kubeClient, err := common.GetClientset(v.path)
	if err != nil {
		return err
	}
	go func(kubeClient *kubernetes.Clientset, namespace, name, triggered, environmentType string) {
		deleteDeployStsandPVC(kubeClient, namespace)
		vBackup := getRestoreManifest(&model.BackupMessage{
			Namespace:       namespace,
			Name:            name,
			EnvironmentType: environmentType,
			TriggeredByName: triggered})
		if _, err := v.client.Restores(DefaultBackupNS).Create(context.Background(), vBackup, metav1.CreateOptions{}); err != nil {
			log.Error("error creating restore :: ", err)
			helper.SendWebsocket(&model.BackupMessage{
				Name:            name,
				Namespace:       namespace,
				EnvironmentType: environmentType,
				Status:          StatusFailed,
				Remarks:         err.Error(),
			})
			return
		}
		v.sendStatus(namespace, name, environmentType, StatusRestoring)
	}(kubeClient, namespace, name, triggered, environmentType)
	return nil
}

// delete this backup from system
func (v *Client) Delete(uid, name string) error {
	deleteRequest := backup.NewDeleteBackupRequest(name, uid)
	_, err := v.client.DeleteBackupRequests(DefaultBackupNS).Create(context.Background(), deleteRequest, metav1.CreateOptions{})
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

// the the existing settings for backup
func (v *Client) GetSetting(namespace string) (*model.BackupSetting, error) {
	kubeClient, err := common.GetClientset(v.path)
	if err != nil {
		log.Error("error on clientset :: ", err)
		return nil, err
	}
	data, err := kubeClient.BatchV1().CronJobs(namespace).Get(context.Background(), namespace+"-backup-schedule", metav1.GetOptions{})
	if err != nil {
		log.Debugf("No schedules :: %v ", err)
		return &model.BackupSetting{
			Enabled:   false,
			Namespace: namespace,
			Emails:    common.GetEmailNotification(namespace, v.path),
		}, nil
	}
	js, _ := json.Marshal(data)
	return &model.BackupSetting{
		Enabled:      true,
		Schedule:     data.Spec.Schedule,
		Details:      string(js),
		Emails:       common.GetEmailNotification(namespace, v.path),
		ScheduleType: data.Annotations["schedule_type"],
	}, nil
}

// update the setting for backup
func (v *Client) SaveSetting(namespace string, data *model.BackupSetting) error {
	if data.Schedule == "" {
		data.Schedule = "1 1 * * *"
	}
	kubeClient, err := common.GetClientset(v.path)
	if err != nil {
		log.Error("error on clientset :: ", err)
		return err
	}
	cj, err := kubeClient.BatchV1().CronJobs(namespace).Get(context.Background(), data.Namespace+"-backup-schedule", metav1.GetOptions{})
	if err != nil {
		if data.Enabled { // if enabled then create one
			cronjob := getScheduleManifest(data)
			_, err = kubeClient.BatchV1().CronJobs(namespace).Create(context.Background(), cronjob, metav1.CreateOptions{})
			if err != nil {
				return err
			}
		}
		return nil
	}
	// if existing case, update or delete
	if data.Enabled {
		_, err = kubeClient.BatchV1().CronJobs(namespace).Update(context.Background(), getScheduleManifest(data), metav1.UpdateOptions{})
		if err != nil {
			return err
		}
	} else {
		err = kubeClient.BatchV1().CronJobs(namespace).Delete(context.Background(), cj.Name, metav1.DeleteOptions{})
		if err != nil {
			return err
		}
	}
	return nil
}

// delete this backup from system
func (v *Client) UpdateScheduleBackupID(name, id string) error {
	backupData, err := v.client.Backups(DefaultBackupNS).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		log.Error(err)
		return err
	}
	ensureLabels(backupData)
	backupData.Labels["bid"] = id
	_, err = v.client.Backups(DefaultBackupNS).Update(context.Background(), backupData, metav1.UpdateOptions{})
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}

func getScheduleManifest(data *model.BackupSetting) *batchv1.CronJob {
	isSuspend := !data.Enabled
	cmd := fmt.Sprintf("curl -X POST -s '%s/environment/%d/schedule-backup?token=%s' --data-raw '{}'", os.Getenv("API_URL"),
		getIDFromNamespace(data.Namespace), os.Getenv("API_SECRET"))
	name := data.Namespace + "-backup-schedule"
	container := []corev1.Container{
		{
			Name:  name,
			Image: "alpine/curl",
			Command: []string{
				"bin/sh",
				"-c",
				cmd,
			},
			Resources: corev1.ResourceRequirements{
				Limits: corev1.ResourceList{
					corev1.ResourceCPU:    resource.MustParse("20m"),
					corev1.ResourceMemory: resource.MustParse("20Mi"),
				},
			},
		},
	}
	cronReq := &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: data.Namespace,
			Labels: map[string]string{
				"namespace": data.Namespace,
			},
			Annotations: map[string]string{
				"triggered_by_name":      data.LastUpdatedBy,
				"emails":                 data.Emails,
				"schedule_type":          data.ScheduleType,
				"io.kubernetes.job/type": "01cloud-backup",
			},
		},
		Spec: batchv1.CronJobSpec{
			Schedule: data.Schedule,
			Suspend:  &isSuspend,
			JobTemplate: batchv1.JobTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Name:      name,
					Namespace: data.Namespace,
					Annotations: map[string]string{
						"io.kubernetes.job/type": "01cloud-backup",
					},
				},
				Spec: batchv1.JobSpec{
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Name:      data.Namespace,
							Namespace: data.Namespace,
							Annotations: map[string]string{
								"io.kubernetes.job/type": "01cloud-backup",
							},
						},
						Spec: corev1.PodSpec{
							Containers:    container,
							RestartPolicy: corev1.RestartPolicyNever,
						},
					},
				},
			},
		},
	}
	return cronReq
}

func getIDFromNamespace(namespace string) uint {
	res := strings.Split(namespace, "-")
	nsRange := 3
	if len(res) >= nsRange {
		bitSize := 64
		base := 10
		envID, _ := strconv.ParseInt(res[len(res)-1], base, bitSize)
		return uint(envID)
	}
	return 0
}
