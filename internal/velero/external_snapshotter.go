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
	"strings"
	"time"

	"github.com/berrybytes/01cloud-backup/internal/model"
	vs1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	snapshot "github.com/kubernetes-csi/external-snapshotter/client/v8/clientset/versioned"
	log "github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type ExternalSnapshot struct {
	clientset      *kubernetes.Clientset
	snapshotClient *snapshot.Clientset
}

// func newExternalSnapshot(kubeConfigPath string) (*ExternalSnapshot, error) {
// 	config, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}
// 	kubeClient, err := kubernetes.NewForConfig(config)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}
// 	snapshotClient, err := snapshot.NewForConfig(config)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}
// 	return &ExternalSnapshot{kubeClient, snapshotClient}, nil
// }

func (es *ExternalSnapshot) CreateVolumeSnapshot(message *model.BackupMessage) error {
	ctx := context.Background()
	// List persistentvolumeclaims and take volumesnapshot
	data, err := es.clientset.CoreV1().PersistentVolumeClaims(message.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return err
	}
	for i := range data.Items {
		result := getVolumeSnapshotManifest(message.Name, &data.Items[i])
		_, err = es.snapshotClient.SnapshotV1().VolumeSnapshots(message.Namespace).Create(ctx, &result, metav1.CreateOptions{})
		if err != nil {
			log.Error("Error while creating volumesnapshot :: ", err)
		}
	}
	return err
}

func (es *ExternalSnapshot) RestoreVolumeSnapshot(name, namespace string) {
	ctx := context.Background()
	// List deployments and delete if it exists
	deleteDeployStsandPVC(es.clientset, namespace)
	// Restore volumesnapshot
	vsList, err := es.snapshotClient.SnapshotV1().VolumeSnapshots(namespace).List(ctx, metav1.ListOptions{})
	if err == nil {
		for i := range vsList.Items {
			if strings.Contains(vsList.Items[i].Name, name) {
				pvc := getrestoreVolumesnapshotManifest(&vsList.Items[i])
				_, err = es.clientset.CoreV1().PersistentVolumeClaims(namespace).Create(ctx, pvc, metav1.CreateOptions{})
				if err != nil {
					log.Error("Error while restoring volumesnapshot :: ", err)
				}
			}
		}
	}
}

func deleteDeployStsandPVC(kubeClient *kubernetes.Clientset, namespace string) {
	deleteDeploymentIfExists(kubeClient, namespace)
	deleteStsIfExists(kubeClient, namespace)
	deletePVCIfExists(kubeClient, namespace)
}

func deleteDeploymentIfExists(kubeClient *kubernetes.Clientset, namespace string) {
	ctx := context.Background()
	deployList, err := kubeClient.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err == nil && len(deployList.Items) > 0 {
		for i := range deployList.Items {
			err = kubeClient.AppsV1().Deployments(namespace).Delete(ctx, deployList.Items[i].Name, metav1.DeleteOptions{})
			if err != nil {
				log.Error("error while deleting deployment :: ", err)
			}
		}
	}
}

func deleteStsIfExists(kubeClient *kubernetes.Clientset, namespace string) {
	ctx := context.Background()
	// List statefulsets and delete if it exists
	stsList, err := kubeClient.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
	if err == nil && len(stsList.Items) > 0 {
		for i := range stsList.Items {
			err = kubeClient.AppsV1().StatefulSets(namespace).Delete(ctx, stsList.Items[i].Name, metav1.DeleteOptions{})
			if err != nil {
				log.Error("error while deleting statefulset :: ", err)
			}
		}
	}
}

func deletePVCIfExists(kubeClient *kubernetes.Clientset, namespace string) {
	ctx := context.Background()
	duration := 5 * time.Second
	// List peristentvolumeclaims and delete if it exists
	pvcList, err := kubeClient.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
	if err == nil && len(pvcList.Items) > 0 {
		for i := range pvcList.Items {
			err = kubeClient.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, pvcList.Items[i].Name, metav1.DeleteOptions{})
			if err != nil {
				log.Error("error while deleting pvc :: ", err)
			}
		}
		time.Sleep(duration)
		for {
			pvcList, err = kubeClient.CoreV1().PersistentVolumeClaims(namespace).List(ctx, metav1.ListOptions{})
			if err != nil || len(pvcList.Items) == 0 {
				break
			}
			time.Sleep(duration)
		}
	} else {
		time.Sleep(duration)
	}
}

// GetManifest vloumesnapshot manifest
func getVolumeSnapshotManifest(name string, pvc *corev1.PersistentVolumeClaim) vs1.VolumeSnapshot {
	return vs1.VolumeSnapshot{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name + "-" + pvc.Name,
			Namespace: pvc.Namespace,
			Labels: map[string]string{
				"pvcName":    pvc.Name,
				"pvcStorage": pvc.Spec.Resources.Requests.Storage().String(),
			},
		},
		Spec: vs1.VolumeSnapshotSpec{
			VolumeSnapshotClassName: stringPtr("csi-cinder-snapclass-in-use-v1"),
			Source: vs1.VolumeSnapshotSource{
				PersistentVolumeClaimName: stringPtr(pvc.Name),
			},
		},
	}
}

// GetManifest restore volumesnapshot manifest
func getrestoreVolumesnapshotManifest(vs *vs1.VolumeSnapshot) *corev1.PersistentVolumeClaim {
	name, storage := "", "1Gi"
	if vs.Labels != nil {
		if pvcName, ok := vs.Labels["pvcName"]; ok {
			name = pvcName
		}
		if pvcStorage, ok := vs.Labels["pvcStorage"]; ok {
			storage = pvcStorage
		}
	}
	return &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: vs.Namespace,
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			DataSource: &corev1.TypedLocalObjectReference{
				APIGroup: stringPtr("snapshot.storage.k8s.io"),
				Kind:     "VolumeSnapshot",
				Name:     vs.Name,
			},
			AccessModes: []corev1.PersistentVolumeAccessMode{
				corev1.ReadWriteOnce,
			},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(storage),
				},
			},
		},
	}
}

func stringPtr(str string) *string {
	return &str
}
