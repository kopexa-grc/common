// Copyright (c) Kopexa GmbH
// SPDX-License-Identifier: BUSL-1.1

package azurestore

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blockblob"
	"github.com/stretchr/testify/require"

	"github.com/kopexa-grc/common/blob/driver"
)

// newSigningBlob is a block blob that can sign URLs offline; the account key
// is Azurite's well-known development key.
func newSigningBlob(t *testing.T) *BlockBlob {
	t.Helper()

	cred, err := azblob.NewSharedKeyCredential("devstoreaccount1",
		"Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==")
	require.NoError(t, err)

	client, err := blockblob.NewClientWithSharedKeyCredential(
		"http://127.0.0.1:10000/devstoreaccount1/files/report.png", cred, nil)
	require.NoError(t, err)

	return &BlockBlob{BlobClient: client, credential: cred, containerName: "files", blobName: "report.png"}
}

// A GET URL can fix the Content-Type the storage answers with (rsct), so an
// object is never served as the type its uploader stored, e.g. HTML put
// under an image's key.
func TestBlockBlobSignedURLResponseContentType(t *testing.T) {
	b := newSigningBlob(t)

	signed, err := b.SignedURL(context.Background(), &driver.SignedURLOptions{
		Expiry:              time.Minute,
		Method:              http.MethodGet,
		ContentDisposition:  "inline",
		ResponseContentType: "image/png",
	})
	require.NoError(t, err)

	u, err := url.Parse(signed)
	require.NoError(t, err)
	require.Equal(t, "image/png", u.Query().Get("rsct"))
	require.Equal(t, "inline", u.Query().Get("rscd"))

	plain, err := b.SignedURL(context.Background(), &driver.SignedURLOptions{
		Expiry: time.Minute,
		Method: http.MethodGet,
	})
	require.NoError(t, err)

	u, err = url.Parse(plain)
	require.NoError(t, err)
	require.False(t, u.Query().Has("rsct"), "without it the stored type is served")
}
