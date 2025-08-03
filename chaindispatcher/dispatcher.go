package chaindispatcher

import (
	"context"
	"runtime/debug"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ethereum/go-ethereum/log"

	"github.com/the-web3/wallet-sign-s6/chain"
	"github.com/the-web3/wallet-sign-s6/chain/bitcoin"
	"github.com/the-web3/wallet-sign-s6/chain/ethereum"
	"github.com/the-web3/wallet-sign-s6/chain/solana"
	"github.com/the-web3/wallet-sign-s6/config"
	"github.com/the-web3/wallet-sign-s6/protobuf/wallet"
)

type CommonRequest interface {
	GetChainName() string
}

type ChainType = string

type CommonReply = wallet.ChainSignMethodResponse

type ChainDispatcher struct {
	registry map[string]chain.IChainAdaptor
}

func NewChainDispatcher(conf *config.Config) (*ChainDispatcher, error) {
	dispatcher := ChainDispatcher{
		registry: make(map[ChainType]chain.IChainAdaptor),
	}
	chainAdaptorFactoryMap := map[ChainType]func(conf *config.Config) (chain.IChainAdaptor, error){
		bitcoin.ChainName:  bitcoin.NewChainAdaptor,
		ethereum.ChainName: ethereum.NewChainAdaptor,
		solana.ChainName:   solana.NewChainAdaptor,
	}
	supportedChains := []string{
		bitcoin.ChainName,
		ethereum.ChainName,
		solana.ChainName,
	}
	for _, c := range conf.Chains {
		if factory, ok := chainAdaptorFactoryMap[c]; ok {
			adaptor, err := factory(conf)
			if err != nil {
				log.Crit("failed to setup chain", "chain", c, "error", err)
			}
			dispatcher.registry[c] = adaptor
		} else {
			log.Error("unsupported chain", "chain", c, "supportedChains", supportedChains)
		}
	}
	return &dispatcher, nil
}

func (d *ChainDispatcher) Interceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
	defer func() {
		if e := recover(); e != nil {
			log.Error("panic error", "msg", e)
			log.Debug(string(debug.Stack()))
			err = status.Errorf(codes.Internal, "Panic err: %v", e)
		}
	}()

	pos := strings.LastIndex(info.FullMethod, "/")
	method := info.FullMethod[pos+1:]

	chainName := req.(CommonRequest).GetChainName()
	log.Info(method, "chain", chainName, "req", req)

	resp, err = handler(ctx, req)
	log.Debug("Finish handling", "resp", resp, "err", err)
	return
}

func (d *ChainDispatcher) preHandler(req interface{}) (resp *CommonReply) {
	chainName := req.(CommonRequest).GetChainName()
	log.Debug("chain", chainName, "req", req)
	if _, ok := d.registry[chainName]; !ok {
		return &CommonReply{}
	}
	return nil
}

func (d *ChainDispatcher) GetChainSignMethod(ctx context.Context, request *wallet.ChainSignMethodRequest) (*wallet.ChainSignMethodResponse, error) {
	resp := d.preHandler(request)
	if resp != nil {
		return &wallet.ChainSignMethodResponse{
			Code:    wallet.ReturnCode_ERROR,
			Message: "unsupport method",
		}, nil
	}
	return d.registry[request.ChainName].GetChainSignMethod(ctx, request)
}

func (d *ChainDispatcher) GetChainSchema(ctx context.Context, request *wallet.ChainSchemaRequest) (*wallet.ChainSchemaResponse, error) {
	resp := d.preHandler(request)
	if resp != nil {
		return &wallet.ChainSchemaResponse{
			Code:    wallet.ReturnCode_ERROR,
			Message: "unsupport method",
		}, nil
	}
	return d.registry[request.ChainName].GetChainSchema(ctx, request)
}

func (d *ChainDispatcher) CreateKeyPairsExportPublicKeyList(ctx context.Context, request *wallet.CreateKeyPairAndExportPublicKeyRequest) (*wallet.CreateKeyPairAndExportPublicKeyResponse, error) {
	resp := d.preHandler(request)
	if resp != nil {
		return &wallet.CreateKeyPairAndExportPublicKeyResponse{
			Code:    wallet.ReturnCode_ERROR,
			Message: "unsupport method",
		}, nil
	}
	return d.registry[request.ChainName].CreateKeyPairsExportPublicKeyList(ctx, request)
}

func (d *ChainDispatcher) SignMessageSignature(ctx context.Context, request *wallet.SignMessageSignatureRequest) (*wallet.SignMessageSignatureResponse, error) {
	resp := d.preHandler(request)
	if resp != nil {
		return &wallet.SignMessageSignatureResponse{
			Code:    wallet.ReturnCode_ERROR,
			Message: "unsupport method",
		}, nil
	}
	return d.registry[request.ChainName].SignMessageSignature(ctx, request)
}

func (d *ChainDispatcher) SignBatchMessageSignature(ctx context.Context, request *wallet.SignBatchMessageSignatureRequest) (*wallet.SignBatchMessageSignatureResponse, error) {
	resp := d.preHandler(request)
	if resp != nil {
		return &wallet.SignBatchMessageSignatureResponse{
			Code:    wallet.ReturnCode_ERROR,
			Message: "unsupport method",
		}, nil
	}
	return d.registry[request.ChainName].SignBatchMessageSignature(ctx, request)
}
