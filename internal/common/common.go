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

package common

import (
	"context"
	"fmt"
	"strconv"

	log "github.com/sirupsen/logrus"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func GetClientset(kubeconfig string) (*kubernetes.Clientset, error) {
	kubeconfig, err := ValidateKubeconfigPath(kubeconfig)
	if err != nil {
		return nil, err
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, err
	}
	kubeClient, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	return kubeClient, nil
}

func GetBackupQuota(ns, path string) int {
	magicNum := 100
	kubeClient, err := GetClientset(path)
	if err != nil {
		log.Error(err)
		return magicNum
	}
	namespace, err := kubeClient.CoreV1().Namespaces().Get(context.Background(), ns, metav1.GetOptions{})
	if err != nil {
		log.Error(err)
		return magicNum
	}
	if num, ok := namespace.Labels["app.01cloud.io/backup_quota"]; ok {
		base := 10
		bitSize := 64
		m, _ := strconv.ParseInt(num, base, bitSize)
		magicNum = int(m)
	}
	return magicNum
}

func SetBackupQuota(ns, path string, i int64) {
	kubeClient, err := GetClientset(path)
	if err != nil {
		log.Error(err)
		return
	}
	namespace, err := kubeClient.CoreV1().Namespaces().Get(context.Background(), ns, metav1.GetOptions{})
	if err != nil {
		log.Error(err)
		return
	}
	if namespace.Annotations["app.01cloud.io/backup_quota"] == fmt.Sprint(i) {
		return
	}
	namespace.Annotations["app.01cloud.io/backup_quota"] = fmt.Sprint(i)
	_, err = kubeClient.CoreV1().Namespaces().Update(context.Background(), namespace, metav1.UpdateOptions{})
	if err != nil {
		log.Error(err)
		return
	}
}

func SetEmailNotification(ns, path, emails string) error {
	kubeClient, err := GetClientset(path)
	if err != nil {
		return err
	}
	namespace, err := kubeClient.CoreV1().Namespaces().Get(context.Background(), ns, metav1.GetOptions{})
	if err != nil {
		return err
	}
	if namespace.Annotations["app.01cloud.io/backup_email"] == emails {
		return nil
	}
	namespace.Annotations["app.01cloud.io/backup_email"] = emails
	_, err = kubeClient.CoreV1().Namespaces().Update(context.Background(), namespace, metav1.UpdateOptions{})
	if err != nil {
		return err
	}
	return nil
}

func GetEmailNotification(ns, path string) string {
	emails := ""
	kubeClient, err := GetClientset(path)
	if err != nil {
		log.Error(err)
		return ""
	}
	namespace, err := kubeClient.CoreV1().Namespaces().Get(context.Background(), ns, metav1.GetOptions{})
	if err != nil {
		log.Error(err)
		return ""
	}
	if msg, ok := namespace.Annotations["app.01cloud.io/backup_email"]; ok {
		emails = msg
	}
	return emails
}
