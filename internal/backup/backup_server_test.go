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

// var clientInterface ClientInterface

// func dialer() func(context.Context, string) (net.Conn, error) {
// 	listener := bufconn.Listen(1024 * 1024)

// 	server := grpc.NewServer()
// 	clientInterface = &TestCient{}
// 	var vc ClientSelectInterface = &SelectClient{}
// 	var fc helper.FirestoreClientInterface = &TestFsClient{}

// 	pb.RegisterBackupServer(server, &Server{client: vc, fsClient: fc})

// 	go func() {
// 		if err := server.Serve(listener); err != nil {
// 			log.Fatal(err)
// 		}
// 	}()

// 	return func(context.Context, string) (net.Conn, error) {
// 		return listener.Dial()
// 	}
// }

// type SelectClient struct {
// }

// func (t *SelectClient) getClient(path string) ClientInterface {
// 	return clientInterface
// }

// type TestFsClient struct {
// }

// func (t *TestFsClient) CreateFirestoreClient() {
// }

// func (t *TestFsClient) CloseFirestoreClient() {
// }

// func (t *TestFsClient) StoreMessage(data *model.BackupMessage) *model.BackupMessage {
// 	return data
// }

// func (t *TestFsClient) GetMessages(namespace string, offset, limit int64) []*model.BackupMessage {
// 	return nil
// }

// func (t *TestFsClient) GetMessage(id int64) *model.BackupMessage {
// 	return &model.BackupMessage{ID: id}
// }

// func (t *TestFsClient) UpdateMessage(data *model.BackupMessage) error {
// 	return nil
// }

// func (t *TestFsClient) DeleteMessage(id int64) error {
// 	return nil
// }

// func (t *TestFsClient) GetSetting(id string) *model.BackupSetting {
// 	return &model.BackupSetting{Namespace: id}
// }

// func (t *TestFsClient) UpdateSetting(data *model.BackupSetting) error {
// 	return nil
// }

// func (t *TestFsClient) DeleteSetting(id string) error {
// 	return nil
// }

// type TestCient struct {
// 	data    []*model.BackupMessage
// 	setting *model.BackupSetting
// }

// func (t *TestCient) List(namespace string, page, limit int64) ([]*model.BackupMessage, error) {
// 	return t.data, nil
// }

// func (t *TestCient) RestoreList(namespace string, page, limit int64) ([]*model.BackupMessage, error) {
// 	return t.data, nil
// }

// func (t *TestCient) Detail(namespace, name string) (*model.BackupMessage, error) {
// 	return &model.BackupMessage{}, nil
// }

// func (t *TestCient) Create(message *model.BackupMessage) (*model.BackupMessage, error) {
// 	if message.Namespace == "" {
// 		return nil, errors.New("namespace cannot be blank")
// 	}
// 	if len(message.Snapshot) > 64 {
// 		return nil, errors.New("snapshot cannot have more than 64 characters")
// 	}
// 	t.data = append(t.data, message)
// 	return message, nil
// }

// func (t *TestCient) Restore(namespace, name, trigger, environmentType string) error {
// 	return nil
// }

// func (t *TestCient) Delete(namespace, name string) error {
// 	if len(t.data) > 0 {
// 		t.data = t.data[:len(t.data)-1]
// 	}
// 	return nil
// }

// func (t *TestCient) GetSetting(namespace string) (*model.BackupSetting, error) {
// 	return t.setting, nil
// }

// func (t *TestCient) SaveSetting(namespace string, setting *model.BackupSetting) error {
// 	t.setting = setting
// 	return nil
// }
// func (t *TestCient) DeleteSetting(namespace string) error {
// 	t.setting = nil
// 	return nil
// }

// func TestServer_CreateBackup(t *testing.T) {
// 	tests := []struct {
// 		name      string
// 		namespace string
// 		snapshot  string
// 		status    string
// 		res       *pb.CreateBackupResponse
// 		errCode   codes.Code
// 		errMsg    string
// 	}{
// 		{
// 			"good backup request",
// 			"bkp1",
// 			"snapshot name",
// 			"prevented",
// 			&pb.CreateBackupResponse{Ok: true},
// 			codes.OK,
// 			"",
// 		},
// 		{
// 			"bad backup request",
// 			"",
// 			"snapshot name",
// 			"normal",
// 			nil,
// 			codes.InvalidArgument,
// 			"namespace cannot be blank",
// 		},
// 		{
// 			"bad backup request2",
// 			"bkp2",
// 			"very very long snapshot name with more than 64 characters should not be allowed here",
// 			"active",
// 			nil,
// 			codes.InvalidArgument,
// 			"snapshot cannot have more than 64 characters",
// 		},
// 	}

// 	ctx := context.Background()

// 	conn, err := grpc.DialContext(ctx, "", grpc.WithInsecure(), grpc.WithContextDialer(dialer()))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()

// 	client := pb.NewBackupClient(conn)

// 	for _, tt := range tests {
// 		tt := tt
// 		t.Run(tt.name, func(t *testing.T) {
// 			request := &pb.CreateBackupRequest{Backup: &pb.BackupMessage{Name: tt.name, Namespace: tt.namespace, Snapshot: tt.snapshot}}

// 			response, err := client.CreateBackup(ctx, request)

// 			if response != nil {
// 				if response.GetOk() != tt.res.GetOk() {
// 					t.Error("response: expected", tt.res.GetOk(), "received", response.GetOk())
// 				}
// 			}

// 			if err != nil {
// 				if er, ok := status.FromError(err); ok {
// 					if er.Message() != tt.errMsg {
// 						t.Error("error message: expected", tt.errMsg, "received", er.Message())
// 					}
// 				}
// 			}
// 		})
// 	}
// }

// func TestServer_ListBackup(t *testing.T) {
// 	ctx := context.Background()

// 	conn, err := grpc.DialContext(ctx, "", grpc.WithInsecure(), grpc.WithContextDialer(dialer()))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()

// 	client := pb.NewBackupClient(conn)

// 	for i := 0; i < 5; i++ {
// 		request := &pb.CreateBackupRequest{Backup: &pb.BackupMessage{Namespace: "bkp", Name: fmt.Sprintf("backup %d", i)}}
// 		_, err = client.CreateBackup(ctx, request)
// 		if err != nil {
// 			t.Error("error not expected", err.Error())
// 		}
// 	}
// 	_, err = client.ListBackup(ctx, &pb.ListBackupRequest{})
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// }

// func TestServer_PreserveBackup(t *testing.T) {
// 	ctx := context.Background()

// 	conn, err := grpc.DialContext(ctx, "", grpc.WithInsecure(), grpc.WithContextDialer(dialer()))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()

// 	client := pb.NewBackupClient(conn)

// 	for i := 0; i < 5; i++ {
// 		request := &pb.CreateBackupRequest{Backup: &pb.BackupMessage{Id: 1, Namespace: "bkp", Name: fmt.Sprintf("backup %d", i)}}
// 		_, err = client.CreateBackup(ctx, request)
// 		if err != nil {
// 			t.Error("error not expected", err.Error())
// 		}
// 	}
// 	request := &pb.PreserveBackupRequest{Id: int64(3)}
// 	response, err := client.PreserveBackup(ctx, request)
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// 	assert.Equal(t, response.Ok, true)
// 	data, err := client.ListBackup(ctx, &pb.ListBackupRequest{})
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// 	if data != nil {
// 		for _, tt := range data.Backups {
// 			if tt.Id == int64(3) {
// 				assert.Equal(t, tt.Preserved, true)
// 			} else {
// 				assert.Equal(t, tt.Preserved, false)
// 			}
// 		}
// 	} else {
// 		t.Error("data should not be blank")
// 	}
// }

// func TestServer_DeleteBackup(t *testing.T) {
// 	ctx := context.Background()
// 	conn, err := grpc.DialContext(ctx, "", grpc.WithInsecure(), grpc.WithContextDialer(dialer()))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()

// 	client := pb.NewBackupClient(conn)

// 	for i := 0; i < 5; i++ {
// 		request := &pb.CreateBackupRequest{Backup: &pb.BackupMessage{Id: 1, Namespace: "bkp", Name: fmt.Sprintf("backup %d", i)}}
// 		_, err = client.CreateBackup(ctx, request)
// 		if err != nil {
// 			t.Error("error not expected", err.Error())
// 		}
// 	}
// 	request := &pb.DeleteBackupRequest{Id: int64(3)}
// 	response, err := client.DeleteBackup(ctx, request)
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// 	if response == nil {
// 		t.Error("data should not be blank")
// 	} else {
// 		assert.Equal(t, response.Ok, true)
// 	}
// 	_, err = client.ListBackup(ctx, &pb.ListBackupRequest{})
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// }

// func TestServer_GetSettingBackup(t *testing.T) {
// 	ctx := context.Background()
// 	conn, err := grpc.DialContext(ctx, "", grpc.WithInsecure(), grpc.WithContextDialer(dialer()))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer conn.Close()

// 	client := pb.NewBackupClient(conn)

// 	request := &pb.SaveSettingBackupRequest{Namespace: "bkp", JsonSetting: "{\"name\":\"scheduler\",\"schedule\":\"1 1 * * *\"}"}
// 	_, err = client.SaveSettingBackup(ctx, request)
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// 	reqGet := &pb.GetSettingBackupRequest{Namespace: "bkp"}
// 	resGet, err := client.GetSettingBackup(ctx, reqGet)
// 	if err != nil {
// 		t.Error("error not expected", err.Error())
// 	}
// 	if resGet == nil {
// 		t.Error("response data must not be nil")
// 	}
// }
