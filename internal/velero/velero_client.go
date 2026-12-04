package velero

import (
	"context"
	"errors"

	vev1 "github.com/vmware-tanzu/velero/pkg/apis/velero/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// VeleroV1Interface is the subset of the velero.io/v1 API this service uses.
// Velero >= 1.11 no longer ships a generated typed clientset, so this wraps a
// controller-runtime client while keeping the old clientset's method shapes.
type VeleroV1Interface interface {
	Backups(namespace string) BackupInterface
	Restores(namespace string) RestoreInterface
	DeleteBackupRequests(namespace string) DeleteBackupRequestInterface
}

type BackupInterface interface {
	Create(ctx context.Context, b *vev1.Backup, opts metav1.CreateOptions) (*vev1.Backup, error)
	Get(ctx context.Context, name string, opts metav1.GetOptions) (*vev1.Backup, error)
	List(ctx context.Context, opts metav1.ListOptions) (*vev1.BackupList, error)
	Update(ctx context.Context, b *vev1.Backup, opts metav1.UpdateOptions) (*vev1.Backup, error)
}

type RestoreInterface interface {
	Create(ctx context.Context, r *vev1.Restore, opts metav1.CreateOptions) (*vev1.Restore, error)
	List(ctx context.Context, opts metav1.ListOptions) (*vev1.RestoreList, error)
}

type DeleteBackupRequestInterface interface {
	Create(ctx context.Context, d *vev1.DeleteBackupRequest, opts metav1.CreateOptions) (*vev1.DeleteBackupRequest, error)
}

// NewScheme returns a runtime scheme with the velero.io/v1 types registered.
func NewScheme() (*runtime.Scheme, error) {
	scheme := runtime.NewScheme()
	if err := vev1.AddToScheme(scheme); err != nil {
		return nil, err
	}
	return scheme, nil
}

// NewVeleroV1ForConfig builds a VeleroV1Interface from a rest config.
func NewVeleroV1ForConfig(config *rest.Config) (VeleroV1Interface, error) {
	scheme, err := NewScheme()
	if err != nil {
		return nil, err
	}
	c, err := ctrlclient.New(config, ctrlclient.Options{Scheme: scheme})
	if err != nil {
		return nil, err
	}
	return NewVeleroV1(c), nil
}

// NewVeleroV1 wraps an existing controller-runtime client (e.g. a fake client in tests).
func NewVeleroV1(c ctrlclient.Client) VeleroV1Interface {
	return &veleroV1{c: c}
}

type veleroV1 struct{ c ctrlclient.Client }

func (v *veleroV1) Backups(ns string) BackupInterface   { return &backups{c: v.c, ns: ns} }
func (v *veleroV1) Restores(ns string) RestoreInterface { return &restores{c: v.c, ns: ns} }
func (v *veleroV1) DeleteBackupRequests(ns string) DeleteBackupRequestInterface {
	return &deleteBackupRequests{c: v.c, ns: ns}
}

func listOptions(ns string, opts metav1.ListOptions) ([]ctrlclient.ListOption, error) {
	out := []ctrlclient.ListOption{ctrlclient.InNamespace(ns)}
	if opts.LabelSelector != "" {
		sel, err := labels.Parse(opts.LabelSelector)
		if err != nil {
			return nil, err
		}
		out = append(out, ctrlclient.MatchingLabelsSelector{Selector: sel})
	}
	if opts.Limit > 0 {
		out = append(out, ctrlclient.Limit(opts.Limit))
	}
	if opts.Continue != "" {
		out = append(out, ctrlclient.Continue(opts.Continue))
	}
	return out, nil
}

type backups struct {
	c  ctrlclient.Client
	ns string
}

func (b *backups) Create(ctx context.Context, obj *vev1.Backup, _ metav1.CreateOptions) (*vev1.Backup, error) {
	obj = obj.DeepCopy()
	obj.Namespace = b.ns
	if err := b.c.Create(ctx, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func (b *backups) Get(ctx context.Context, name string, _ metav1.GetOptions) (*vev1.Backup, error) {
	obj := &vev1.Backup{}
	if err := b.c.Get(ctx, ctrlclient.ObjectKey{Namespace: b.ns, Name: name}, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func (b *backups) List(ctx context.Context, opts metav1.ListOptions) (*vev1.BackupList, error) {
	lo, err := listOptions(b.ns, opts)
	if err != nil {
		return nil, err
	}
	list := &vev1.BackupList{}
	if err := b.c.List(ctx, list, lo...); err != nil {
		return nil, err
	}
	return list, nil
}

func (b *backups) Update(ctx context.Context, obj *vev1.Backup, _ metav1.UpdateOptions) (*vev1.Backup, error) {
	obj = obj.DeepCopy()
	obj.Namespace = b.ns
	if err := b.c.Update(ctx, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

type restores struct {
	c  ctrlclient.Client
	ns string
}

func (r *restores) Create(ctx context.Context, obj *vev1.Restore, _ metav1.CreateOptions) (*vev1.Restore, error) {
	obj = obj.DeepCopy()
	obj.Namespace = r.ns
	if err := r.c.Create(ctx, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func (r *restores) List(ctx context.Context, opts metav1.ListOptions) (*vev1.RestoreList, error) {
	lo, err := listOptions(r.ns, opts)
	if err != nil {
		return nil, err
	}
	list := &vev1.RestoreList{}
	if err := r.c.List(ctx, list, lo...); err != nil {
		return nil, err
	}
	return list, nil
}

type deleteBackupRequests struct {
	c  ctrlclient.Client
	ns string
}

func (d *deleteBackupRequests) Create(
	ctx context.Context, obj *vev1.DeleteBackupRequest, _ metav1.CreateOptions,
) (*vev1.DeleteBackupRequest, error) {
	obj = obj.DeepCopy()
	obj.Namespace = d.ns
	if err := d.c.Create(ctx, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

// NewUnavailableVeleroV1 returns a VeleroV1Interface whose every call fails
// with err. It stands in for a client that could not be constructed.
func NewUnavailableVeleroV1(err error) VeleroV1Interface {
	if err == nil {
		err = errors.New("velero client unavailable")
	}
	return unavailable{err: err}
}

type unavailable struct{ err error }

func (u unavailable) Backups(string) BackupInterface   { return u }
func (u unavailable) Restores(string) RestoreInterface { return unavailableRestores(u) }
func (u unavailable) DeleteBackupRequests(string) DeleteBackupRequestInterface {
	return unavailableDeleteRequests(u)
}

func (u unavailable) Create(context.Context, *vev1.Backup, metav1.CreateOptions) (*vev1.Backup, error) {
	return nil, u.err
}

func (u unavailable) Get(context.Context, string, metav1.GetOptions) (*vev1.Backup, error) {
	return nil, u.err
}

func (u unavailable) List(context.Context, metav1.ListOptions) (*vev1.BackupList, error) {
	return nil, u.err
}

func (u unavailable) Update(context.Context, *vev1.Backup, metav1.UpdateOptions) (*vev1.Backup, error) {
	return nil, u.err
}

type unavailableRestores unavailable

func (u unavailableRestores) Create(context.Context, *vev1.Restore, metav1.CreateOptions) (*vev1.Restore, error) {
	return nil, u.err
}

func (u unavailableRestores) List(context.Context, metav1.ListOptions) (*vev1.RestoreList, error) {
	return nil, u.err
}

type unavailableDeleteRequests unavailable

func (u unavailableDeleteRequests) Create(
	context.Context, *vev1.DeleteBackupRequest, metav1.CreateOptions,
) (*vev1.DeleteBackupRequest, error) {
	return nil, u.err
}
