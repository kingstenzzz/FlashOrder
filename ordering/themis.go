package ordering

import (
	"github.com/gitferry/bamboo/crypto"
	"github.com/gitferry/bamboo/identity"
	"github.com/gitferry/bamboo/log"
	"github.com/gitferry/bamboo/message"
	themis "github.com/gitferry/bamboo/themis/go_src"
)

type ThemisOrderer struct {
	simulator *Simulator
	orderer   *themis.FairOrderer
	n         int
	f         int
}

func NewThemisOrderer(config Config) *ThemisOrderer {
	n := config.NReplicas
	f := config.F
	if n == 0 {
		n = 4
	}
	if f == 0 {
		f = (n - 1) / 3
	}

	return &ThemisOrderer{
		simulator: NewSimulator(n, config.TxIntervalMs, config.MaxDelayMs, config.Seed),
		orderer:   themis.NewFairOrderer(),
		n:         n,
		f:         f,
	}
}

func (to *ThemisOrderer) Order(txns []*message.Transaction) []*message.Transaction {
	if len(txns) == 0 {
		return txns
	}

	proposals := to.simulator.Simulate(txns)

	themisProposals := make(map[identity.NodeID]*themis.OrderedList)
	for nodeID, ol := range proposals {
		themisProposals[nodeID] = themis.NewOrderedList(ol.Cmds, ol.Timestamps)
	}

	orderedIDs, err := to.orderer.ComputeFairOrder(themisProposals, to.n, to.f)
	if err != nil {
		log.Warningf("Themis ordering failed: %v", err)
		return txns
	}

	return mapTxnsByID(txns, orderedIDs)
}

func mapTxnsByID(txns []*message.Transaction, ids []crypto.Identifier) []*message.Transaction {
	txMap := make(map[crypto.Identifier]*message.Transaction)
	for _, tx := range txns {
		txMap[crypto.MakeID(tx.ID)] = tx
	}

	result := make([]*message.Transaction, 0, len(ids))
	for _, id := range ids {
		if tx, ok := txMap[id]; ok {
			result = append(result, tx)
			delete(txMap, id)
		}
	}

	for _, tx := range txMap {
		result = append(result, tx)
	}

	return result
}
