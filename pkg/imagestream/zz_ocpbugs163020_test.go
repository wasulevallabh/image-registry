package imagestream

import (
	"context"
	"testing"

	"github.com/opencontainers/go-digest"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	core "k8s.io/client-go/testing"

	imageapiv1 "github.com/openshift/api/image/v1"
	imagefakeclient "github.com/openshift/client-go/image/clientset/versioned/typed/image/v1/fake"

	registryclient "github.com/openshift/image-registry/pkg/dockerregistry/server/client"
	"github.com/openshift/image-registry/pkg/testutil"
)

const ocpbugs163020Digest = digest.Digest("sha256:0000000000000000000000000000000000000000000000000000000000000001")

// newOCPBUGS163020NotFoundImageStream builds an imageStream whose ImageV1
// client reports Kubernetes NotFound for both the normal ImageStream GET and
// the "layers" subresource GET. This is the API-level state of a repository
// whose ImageStream has not been created yet.
//
// Do not replace this with testutil.NewFakeOpenShiftWithClient: its
// GetImageStreamLayers returns an empty ImageStreamLayers with a nil error,
// which would send resolveUpstreamRef down the parent == "" branch and mask
// the defect.
func newOCPBUGS163020NotFoundImageStream(ctx context.Context) (*imageStream, *imagefakeclient.FakeImageV1) {
	imageClient := &imagefakeclient.FakeImageV1{Fake: &core.Fake{}}
	imageClient.AddReactor("get", "imagestreams", func(action core.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewNotFound(imageapiv1.Resource("imagestreams"), "app")
	})

	client := registryclient.NewFakeRegistryAPIClient(nil, imageClient)
	is := New(ctx, "user", "app", client)
	return is.(*imageStream), imageClient
}

func TestResolveUpstreamRefNotFound(t *testing.T) {
	ctx := testutil.WithTestLogger(context.Background(), t)
	is, _ := newOCPBUGS163020NotFoundImageStream(ctx)

	_, rErr := is.resolveUpstreamRef(ctx, ocpbugs163020Digest)
	if rErr == nil {
		t.Fatal("resolveUpstreamRef: got nil error, want ErrImageStreamNotFoundCode")
	}
	if rErr.Code() != ErrImageStreamNotFoundCode {
		t.Errorf("resolveUpstreamRef: got error code %q (%v), want %q", rErr.Code(), rErr, ErrImageStreamNotFoundCode)
	}
}

func TestGetImageOfImageStreamImageStreamNotFound(t *testing.T) {
	ctx := testutil.WithTestLogger(context.Background(), t)
	is, _ := newOCPBUGS163020NotFoundImageStream(ctx)

	_, rErr := is.GetImageOfImageStream(ctx, ocpbugs163020Digest)
	if rErr == nil {
		t.Fatal("GetImageOfImageStream: got nil error, want ErrImageStreamNotFoundCode")
	}
	if rErr.Code() != ErrImageStreamNotFoundCode {
		t.Errorf("GetImageOfImageStream: got error code %q (%v), want %q", rErr.Code(), rErr, ErrImageStreamNotFoundCode)
	}
}
