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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/berrybytes/01cloud-backup/internal/model"
	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
)

var mutex = &sync.Mutex{}

const StatusRestoring string = "Restoring"

func websocketConn(env string) *websocket.Conn {
	url := os.Getenv("WS_SERVER") + "/ws-server?room=" + env + "&token=" + os.Getenv("API_SECRET")
	log.Infof("connecting to %s", url)

	var c *websocket.Conn
	var resp *http.Response
	var err error
	const magicNum = 3
	// Output: Retry for 3 times if failed
	for i := 1; i <= 3; i++ {
		c, resp, err = websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			if i == magicNum {
				log.Fatalf("Error in Websocket connection \n err ====> %v", err)
			}
			log.Printf("Retrying Websocket connection = %v", i)
			time.Sleep(magicNum * time.Second)
		} else {
			break
		}
		resp.Body.Close()
	}

	return c
}

func closeWebsocketConn(conn *websocket.Conn) {
	err := conn.Close()
	if err != nil {
		log.Fatal(err)
	}
	log.Info("Websocket Closed")
}

func emitLogs(message *model.BackupMessage, wsConn *websocket.Conn) {
	mutex.Lock()
	defer mutex.Unlock()
	mp := &map[string]interface{}{
		"type": "backup",
		"data": message,
	}
	if message.Status == StatusRestoring {
		mp = &map[string]interface{}{
			"type":      "fetch-status",
			"name":      "env",
			"data":      StatusRestoring,
			"namespace": message.Namespace,
		}
	}
	data, err := json.Marshal(mp)
	if err != nil {
		log.Error(err)
		return
	}
	err = wsConn.WriteMessage(websocket.BinaryMessage, data)
	if err != nil {
		log.Error(err)
		return
	}
}

func SendWebsocket(input *model.BackupMessage) {
	tag := TagEnv
	if input.EnvironmentType == TagHelm {
		tag = TagHelm
	}
	wsConn := websocketConn(fmt.Sprintf("%s-%s", tag, GetIDFromNamespace(input.Namespace)))
	defer closeWebsocketConn(wsConn)
	emitLogs(input, wsConn)
}

func CheckBackupStatus(input *model.BackupMessage, kind string, setting *model.BackupSetting) {
	if input.Status == "Completed" || input.Status == "Failed" {
		notifyBackup := model.NotifyBackup{
			Name:            input.Name,
			Namespace:       input.Namespace,
			Status:          input.Status,
			Message:         input.Details,
			TriggeredBy:     input.TriggeredBy,
			TriggeredByName: input.TriggeredByName,
			Type:            "manual",
			Created:         input.Created,
			Duration:        input.Duration,
			Completed:       input.Completed,
		}
		if setting.Emails != "" {
			notifyBackup.Emails = setting.Emails
		}
		notifyBackup.Resource = "Backup"
		if kind == "Restoring" {
			notifyBackup.Resource = "Restore"
		}
		data, err := json.Marshal(notifyBackup)
		if err != nil {
			log.Fatal(err)
		}
		reader := bytes.NewReader(data)
		url := os.Getenv("API_URL") + "/backup/notify?token=" + os.Getenv("API_SECRET")
		req, err := http.NewRequestWithContext(context.Background(), "POST", url, reader)
		if err != nil {
			log.Error(err)
		}
		req.Header.Set("Content-Type", "application/json")
		client := http.DefaultClient
		resp, err := client.Do(req)
		if err != nil {
			log.Error(err)
		}
		defer resp.Body.Close()
	}
}
