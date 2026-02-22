package mempool

import (
	"time"

	"github.com/gitferry/bamboo/config"
	"github.com/gitferry/bamboo/message"
	"github.com/gitferry/bamboo/ordering"
)

type Producer struct {
	mempool *MemPool
	orderer ordering.Orderer
}

func NewProducer() *Producer {
	foConfig := config.GetConfig().FairOrdering
	orderingConfig := ordering.Config{
		Algorithm:    ordering.Algorithm(foConfig.Algorithm),
		NReplicas:    foConfig.NReplicas,
		F:            foConfig.F,
		TxIntervalMs: foConfig.TxIntervalMs,
		MaxDelayMs:   foConfig.MaxDelayMs,
		Seed:         foConfig.Seed,
		Gamma:        foConfig.Gamma,
		Phi:          foConfig.Phi,
	}
	return &Producer{
		mempool: NewMemPool(),
		orderer: ordering.NewOrderer(orderingConfig),
	}
}

func (pd *Producer) GeneratePayload() ([]*message.Transaction, time.Duration) {
	txns := pd.mempool.some(config.Configuration.BSize)
	start := time.Now()
	result := pd.orderer.Order(txns)
	elapsed := time.Since(start)
	return result, elapsed
}

func (pd *Producer) AddTxn(txn *message.Transaction) {
	pd.mempool.addNew(txn)
}

func (pd *Producer) CollectTxn(txn *message.Transaction) {
	pd.mempool.addOld(txn)
}

func (pd *Producer) TotalReceivedTxNo() int64 {
	return pd.mempool.totalReceived
}
