package ordering

import "github.com/gitferry/bamboo/message"

type Algorithm string

const (
	AlgorithmNone       Algorithm = "none"
	AlgorithmThemis     Algorithm = "themis"
	AlgorithmHypergraph Algorithm = "hypergraph"
)

type Config struct {
	Algorithm    Algorithm `json:"algorithm"`
	NReplicas    int       `json:"n_replicas"`
	F            int       `json:"f"`
	TxIntervalMs int       `json:"tx_interval_ms"`
	MaxDelayMs   int       `json:"max_delay_ms"`
	Seed         int64     `json:"seed"`
	Gamma        float64   `json:"gamma"`
	Phi          float64   `json:"phi"`
}

type Orderer interface {
	Order(txns []*message.Transaction) []*message.Transaction
}

func NewOrderer(config Config) Orderer {
	switch config.Algorithm {
	case AlgorithmThemis:
		return NewThemisOrderer(config)
	case AlgorithmHypergraph:
		return NewHypergraphOrderer(config)
	case AlgorithmNone:
		fallthrough
	default:
		return NewNoneOrderer()
	}
}
