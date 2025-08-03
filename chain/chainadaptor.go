package chain

import (
	"context"

	"github.com/the-web3/wallet-sign-s6/protobuf/wallet"
)

type IChainAdaptor interface {
	GetChainSignMethod(ctx context.Context, req *wallet.ChainSignMethodRequest) (*wallet.ChainSignMethodResponse, error)
	GetChainSchema(ctx context.Context, req *wallet.ChainSchemaRequest) (*wallet.ChainSchemaResponse, error)
	CreateKeyPairsExportPublicKeyList(ctx context.Context, req *wallet.CreateKeyPairAndExportPublicKeyRequest) (*wallet.CreateKeyPairAndExportPublicKeyResponse, error)
	SignMessageSignature(ctx context.Context, req *wallet.SignMessageSignatureRequest) (*wallet.SignMessageSignatureResponse, error)
	SignBatchMessageSignature(ctx context.Context, req *wallet.SignBatchMessageSignatureRequest) (*wallet.SignBatchMessageSignatureResponse, error)
}
