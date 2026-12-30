package server

import (
	"context"
	"testing"

	"github.com/distribution/distribution/v3"
	"github.com/opencontainers/go-digest"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	core "k8s.io/client-go/testing"

	imageapiv1 "github.com/openshift/api/image/v1"
	imagefakeclient "github.com/openshift/client-go/image/clientset/versioned/typed/image/v1/fake"

	registryclient "github.com/openshift/image-registry/pkg/dockerregistry/server/client"
	"github.com/openshift/image-registry/pkg/imagestream"
	"github.com/openshift/image-registry/pkg/testutil"
)

const ocpbugs163020ManifestDigest = digest.Digest("sha256:0000000000000000000000000000000000000000000000000000000000000001")

// newOCPBUGS163020NotFoundManifestService builds a manifestService whose
// ImageStream "user/app" does not exist. The fake ImageV1 client returns
// Kubernetes NotFound for both the ImageStream GET and the layers
// subresource GET, matching the real API behavior for a missing ImageStream.
//
// Do not replace this with testutil.NewFakeOpenShiftWithClient: its
// GetImageStreamLayers returns an empty ImageStreamLayers with a nil error,
// which would mask the defect and produce ErrImageStreamImageNotFoundCode.
func newOCPBUGS163020NotFoundManifestService(ctx context.Context) *manifestService {
	imageClient := &imagefakeclient.FakeImageV1{Fake: &core.Fake{}}
	imageClient.AddReactor("get", "imagestreams", func(action core.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewNotFound(imageapiv1.Resource("imagestreams"), "app")
	})

	client := registryclient.NewFakeRegistryAPIClient(nil, imageClient)
	return &manifestService{
		imageStream:      imagestream.New(ctx, "user", "app", client),
		registryOSClient: client,
	}
}

func TestManifestServiceImageStreamNotFound(t *testing.T) {
	ctx := testutil.WithTestLogger(context.Background(), t)
	ms := newOCPBUGS163020NotFoundManifestService(ctx)

	// HEAD /v2/<ns>/<repo>/manifests/<digest> is dispatched to
	// manifestService.Get; the not-found error must be the distribution value
	// that the handler maps to MANIFEST_UNKNOWN / HTTP 404.
	_, err := ms.Get(ctx, ocpbugs163020ManifestDigest)
	if _, ok := err.(distribution.ErrManifestUnknownRevision); !ok {
		t.Errorf("ms.Get: got %T %v, want distribution.ErrManifestUnknownRevision", err, err)
	}

	// Exists is used by manifest verification paths; it must map a missing
	// ImageStream to BLOB_UNKNOWN / HTTP 404.
	ok, err := ms.Exists(ctx, ocpbugs163020ManifestDigest)
	if ok {
		t.Errorf("ms.Exists: got ok=true, want false")
	}
	if err != distribution.ErrBlobUnknown {
		t.Errorf("ms.Exists: got %T %v, want distribution.ErrBlobUnknown", err, err)
	}
}
