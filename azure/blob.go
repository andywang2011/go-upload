package azure

import (
	"context"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

var newAzureBlockBlob = func(b *azureBackend, key string) blockBlobAPI {
	return b.client.ServiceClient().NewContainerClient(b.container).NewBlockBlobClient(key)
}

var azurePing = func(b *azureBackend, ctx context.Context) error {
	pager := b.client.NewListBlobsFlatPager(b.container, &azblob.ListBlobsFlatOptions{
		MaxResults: int32Ptr(1),
	})
	_, err := pager.NextPage(ctx)
	return err
}
