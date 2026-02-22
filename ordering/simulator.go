package ordering

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gitferry/bamboo/crypto"
	"github.com/gitferry/bamboo/identity"
	"github.com/gitferry/bamboo/message"
)

type Simulator struct {
	nReplicas    int
	txIntervalMs int
	maxDelayMs   int
	rng          *rand.Rand
}

func NewSimulator(nReplicas, txIntervalMs, maxDelayMs int, seed int64) *Simulator {
	var rng *rand.Rand
	if seed != 0 {
		rng = rand.New(rand.NewSource(seed))
	} else {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return &Simulator{
		nReplicas:    nReplicas,
		txIntervalMs: txIntervalMs,
		maxDelayMs:   maxDelayMs,
		rng:          rng,
	}
}

func (s *Simulator) Simulate(txns []*message.Transaction) Proposal {
	nTxns := len(txns)
	baseTime := time.Now().UnixNano() / 1e6
	txInterval := int64(s.txIntervalMs)

	sendTimes := make([]int64, nTxns)
	for i := range txns {
		sendTimes[i] = baseTime + int64(i)*txInterval
	}

	delays := make([][]int64, s.nReplicas)
	for r := 0; r < s.nReplicas; r++ {
		delays[r] = make([]int64, nTxns)
		for t := 0; t < nTxns; t++ {
			delays[r][t] = int64(s.rng.Intn(s.maxDelayMs + 1))
		}
	}

	proposals := make(Proposal)
	for r := 0; r < s.nReplicas; r++ {
		replicaID := identity.NodeID(fmt.Sprintf("replica_%d", r+1))
		cmds := make([]crypto.Identifier, nTxns)
		timestamps := make([]int64, nTxns)

		for t := 0; t < nTxns; t++ {
			cmds[t] = crypto.MakeID(txns[t].ID)
			timestamps[t] = sendTimes[t] + delays[r][t]
		}

		proposals[replicaID] = &OrderedList{
			NodeID:     replicaID,
			Cmds:       cmds,
			Timestamps: timestamps,
		}
	}

	return proposals
}
