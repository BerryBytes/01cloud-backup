package velero

import (
	"context"
	"errors"
	"testing"

	"github.com/berrybytes/01cloud-backup/internal/common"
	"github.com/berrybytes/01cloud-backup/internal/model"
	vev1 "github.com/vmware-tanzu/velero/pkg/apis/velero/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func newFakeVeleroV1(t *testing.T, objs ...ctrlclient.Object) VeleroV1Interface {
	t.Helper()
	scheme, err := NewScheme()
	if err != nil {
		t.Fatal(err)
	}
	return NewVeleroV1(fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build())
}

func seedBackup(name string, labels map[string]string) *vev1.Backup {
	return &vev1.Backup{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: DefaultBackupNS, Labels: labels}}
}

func TestBackups_CreateGet(t *testing.T) {
	ctx := context.Background()
	c := newFakeVeleroV1(t)
	in := &vev1.Backup{ObjectMeta: metav1.ObjectMeta{Name: "b1"}}

	created, err := c.Backups(DefaultBackupNS).Create(ctx, in, metav1.CreateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if created.Namespace != DefaultBackupNS {
		t.Errorf("created namespace = %q, want %q", created.Namespace, DefaultBackupNS)
	}
	if in.Namespace != "" {
		t.Errorf("Create mutated caller's object namespace to %q", in.Namespace)
	}
	got, err := c.Backups(DefaultBackupNS).Get(ctx, "b1", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "b1" || got.Namespace != DefaultBackupNS {
		t.Errorf("Get = %s/%s, want %s/b1", got.Namespace, got.Name, DefaultBackupNS)
	}
	if _, err := c.Backups(DefaultBackupNS).Get(ctx, "missing", metav1.GetOptions{}); err == nil {
		t.Error("Get(missing) error = nil, want not-found")
	}
}

func TestBackups_UpdatePersists(t *testing.T) {
	ctx := context.Background()
	c := newFakeVeleroV1(t, seedBackup("b1", map[string]string{"preserve": "false"}))

	b, err := c.Backups(DefaultBackupNS).Get(ctx, "b1", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	b.Labels["preserve"] = "true"
	if _, err := c.Backups(DefaultBackupNS).Update(ctx, b, metav1.UpdateOptions{}); err != nil {
		t.Fatal(err)
	}
	got, err := c.Backups(DefaultBackupNS).Get(ctx, "b1", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Labels["preserve"] != "true" {
		t.Errorf("preserve label = %q, want true", got.Labels["preserve"])
	}
}

func TestBackups_ListLabelSelector(t *testing.T) {
	ctx := context.Background()
	c := newFakeVeleroV1(t,
		seedBackup("a1", map[string]string{"namespace": "a"}),
		seedBackup("a2", map[string]string{"namespace": "a"}),
		seedBackup("b1", map[string]string{"namespace": "b"}),
		&vev1.Backup{ObjectMeta: metav1.ObjectMeta{Name: "other-ns", Namespace: "other",
			Labels: map[string]string{"namespace": "a"}}},
	)

	list, err := c.Backups(DefaultBackupNS).List(ctx, metav1.ListOptions{LabelSelector: "namespace=a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 2 {
		t.Fatalf("List(namespace=a) returned %d items, want 2", len(list.Items))
	}
	for i := range list.Items {
		if list.Items[i].Labels["namespace"] != "a" || list.Items[i].Namespace != DefaultBackupNS {
			t.Errorf("unexpected item %s/%s", list.Items[i].Namespace, list.Items[i].Name)
		}
	}

	if _, err := c.Backups(DefaultBackupNS).List(ctx, metav1.ListOptions{LabelSelector: "=bad=="}); err == nil {
		t.Error("List with invalid selector error = nil, want error")
	}
}

func TestListOptions(t *testing.T) {
	opts, err := listOptions("ns", metav1.ListOptions{LabelSelector: "bid=1", Limit: 1, Continue: "tok"})
	if err != nil {
		t.Fatal(err)
	}
	lo := &ctrlclient.ListOptions{}
	lo.ApplyOptions(opts)
	if lo.Namespace != "ns" || lo.Limit != 1 || lo.Continue != "tok" {
		t.Errorf("ListOptions = ns:%q limit:%d continue:%q", lo.Namespace, lo.Limit, lo.Continue)
	}
	if lo.LabelSelector == nil || lo.LabelSelector.String() != "bid=1" {
		t.Errorf("LabelSelector = %v, want bid=1", lo.LabelSelector)
	}
}

func TestRestores_CreateList(t *testing.T) {
	ctx := context.Background()
	c := newFakeVeleroV1(t)
	r := &vev1.Restore{ObjectMeta: metav1.ObjectMeta{Name: "r1", Labels: map[string]string{"namespace": "a"}}}

	if _, err := c.Restores(DefaultBackupNS).Create(ctx, r, metav1.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	list, err := c.Restores(DefaultBackupNS).List(ctx, metav1.ListOptions{LabelSelector: "namespace=a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Name != "r1" {
		t.Fatalf("Restores List = %+v, want [r1]", list.Items)
	}
}

func TestClient_PreserveAndAddLabelBackup(t *testing.T) {
	ctx := context.Background()
	vc := newFakeVeleroV1(t, seedBackup("b1", map[string]string{"preserve": "false", "bid": "7"}))
	client := &Client{client: vc}

	if err := client.PreserveBackup("b1", true); err != nil {
		t.Fatal(err)
	}
	if err := client.AddLabelBackup("b1", []model.Label{{Key: "team", Value: "infra"}}); err != nil {
		t.Fatal(err)
	}
	got, err := vc.Backups(DefaultBackupNS).Get(ctx, "b1", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Labels["preserve"] != "true" || got.Labels["team"] != "infra" {
		t.Errorf("labels = %v, want preserve=true team=infra", got.Labels)
	}

	found, err := client.GetBackupByID("7")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].Name != "b1" {
		t.Errorf("GetBackupByID(7) = %v, want [b1]", found)
	}

	if err := client.PreserveBackup("missing", true); err == nil {
		t.Error("PreserveBackup(missing) error = nil, want error")
	}
}

func TestDeleteBackupRequests_Create(t *testing.T) {
	ctx := context.Background()
	scheme, err := NewScheme()
	if err != nil {
		t.Fatal(err)
	}
	fc := fake.NewClientBuilder().WithScheme(scheme).Build()
	c := NewVeleroV1(fc)

	req := &vev1.DeleteBackupRequest{ObjectMeta: metav1.ObjectMeta{Name: "b1-del"},
		Spec: vev1.DeleteBackupRequestSpec{BackupName: "b1"}}
	created, err := c.DeleteBackupRequests(DefaultBackupNS).Create(ctx, req, metav1.CreateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if created.Namespace != DefaultBackupNS {
		t.Errorf("namespace = %q, want %q", created.Namespace, DefaultBackupNS)
	}
	got := &vev1.DeleteBackupRequest{}
	if err := fc.Get(ctx, ctrlclient.ObjectKey{Namespace: DefaultBackupNS, Name: "b1-del"}, got); err != nil {
		t.Fatal(err)
	}
	if got.Spec.BackupName != "b1" {
		t.Errorf("BackupName = %q, want b1", got.Spec.BackupName)
	}
}

func TestClient_LabelWritesOnNilLabels(t *testing.T) {
	ctx := context.Background()
	vc := newFakeVeleroV1(t, seedBackup("nolabels", nil))
	client := &Client{client: vc}

	if err := client.PreserveBackup("nolabels", true); err != nil {
		t.Fatal(err)
	}
	if err := client.AddLabelBackup("nolabels", []model.Label{{Key: "team", Value: "infra"}}); err != nil {
		t.Fatal(err)
	}
	if err := client.UpdateScheduleBackupID("nolabels", "42"); err != nil {
		t.Fatal(err)
	}
	got, err := vc.Backups(DefaultBackupNS).Get(ctx, "nolabels", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Labels["preserve"] != "true" || got.Labels["team"] != "infra" || got.Labels["bid"] != "42" {
		t.Errorf("labels = %v, want preserve=true team=infra bid=42", got.Labels)
	}
}

func TestNew_UnbuildableClientReturnsErrors(t *testing.T) {
	base := t.TempDir()
	t.Setenv("KUBECONFIG_BASE_DIR", base)
	client := New(base + "/missing-kubeconfig")

	if _, err := client.List("ns", 0, 0); err == nil {
		t.Error("List error = nil, want config error")
	}
	if err := client.PreserveBackup("b1", true); err == nil {
		t.Error("PreserveBackup error = nil, want config error")
	}
	if _, err := client.RestoreList("ns", 0, 0); err == nil {
		t.Error("RestoreList error = nil, want config error")
	}
}

func TestNew_PathOutsideBaseIsRejected(t *testing.T) {
	t.Setenv("KUBECONFIG_BASE_DIR", t.TempDir())
	client := New("/etc/passwd")

	if _, err := client.List("ns", 0, 0); !errors.Is(err, common.ErrInvalidKubeconfigPath) {
		t.Errorf("List error = %v, want ErrInvalidKubeconfigPath", err)
	}
	// The rejected path must be kept: an empty path would make later
	// common.GetClientset(v.path) calls use the in-cluster config.
	if client.path != "/etc/passwd" {
		t.Fatalf("client.path = %q, want the rejected path kept", client.path)
	}
	if _, err := common.GetClientset(client.path); !errors.Is(err, common.ErrInvalidKubeconfigPath) {
		t.Errorf("GetClientset(client.path) error = %v, want ErrInvalidKubeconfigPath", err)
	}
}

func TestUnavailableVeleroV1(t *testing.T) {
	ctx := context.Background()
	want := errors.New("boom")
	c := NewUnavailableVeleroV1(want)

	if _, err := c.Backups("ns").Get(ctx, "x", metav1.GetOptions{}); !errors.Is(err, want) {
		t.Errorf("Backups.Get err = %v", err)
	}
	if _, err := c.Backups("ns").Update(ctx, &vev1.Backup{}, metav1.UpdateOptions{}); !errors.Is(err, want) {
		t.Errorf("Backups.Update err = %v", err)
	}
	if _, err := c.Restores("ns").Create(ctx, &vev1.Restore{}, metav1.CreateOptions{}); !errors.Is(err, want) {
		t.Errorf("Restores.Create err = %v", err)
	}
	if _, err := c.DeleteBackupRequests("ns").Create(ctx, &vev1.DeleteBackupRequest{}, metav1.CreateOptions{}); !errors.Is(err, want) {
		t.Errorf("DeleteBackupRequests.Create err = %v", err)
	}
	if _, err := NewUnavailableVeleroV1(nil).Backups("ns").List(ctx, metav1.ListOptions{}); err == nil {
		t.Error("nil-error fallback returned nil error")
	}
}
