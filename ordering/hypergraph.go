package ordering

import (
	"container/list"
	"fmt"
	"math"
	"sort"

	"github.com/gitferry/bamboo/crypto"
	"github.com/gitferry/bamboo/identity"
	"github.com/gitferry/bamboo/message"
)

type HypergraphOrderer struct {
	simulator *Simulator
	n         int
	f         int
	gamma     float64
	delta     int
	threshold int
}

func NewHypergraphOrderer(config Config) *HypergraphOrderer {
	n := config.NReplicas
	f := config.F
	if n == 0 {
		n = 4
	}
	if f == 0 {
		f = (n - 1) / 3
	}

	gamma := config.Gamma
	if gamma <= 0 {
		gamma = 1.0
	}

	phi := config.Phi
	if phi <= 0 {
		phi = 0.1
	}

	threshold := int(float64(n)*(1-gamma)) + f + 1
	if threshold < 1 {
		threshold = 1
	}

	delta := calculateDeltaHyper(config.TxIntervalMs, config.MaxDelayMs, phi)

	return &HypergraphOrderer{
		simulator: NewSimulator(n, config.TxIntervalMs, config.MaxDelayMs, config.Seed),
		n:         n,
		f:         f,
		gamma:     gamma,
		delta:     delta,
		threshold: threshold,
	}
}

func calculateDeltaHyper(genParam, networkParam int, phi float64) int {
	if genParam <= 0 {
		return 5
	}
	deltaOpt := phi * float64(networkParam) / float64(genParam)
	result := int(math.Round(deltaOpt))
	if result < 1 {
		return 1
	}
	return result
}

func (ho *HypergraphOrderer) Order(txns []*message.Transaction) []*message.Transaction {
	if len(txns) == 0 {
		return txns
	}

	proposals := ho.simulator.Simulate(txns)

	nodeOrderings := ho.proposalsToOrderings(proposals, len(txns))

	finalOrder := ho.sort(nodeOrderings)

	return ho.mapTxnsByOrder(txns, finalOrder)
}

func (ho *HypergraphOrderer) proposalsToOrderings(proposals Proposal, nTxns int) [][]int {
	orderings := make([][]int, ho.n)
	for r := 0; r < ho.n; r++ {
		replicaID := identity.NodeID(fmt.Sprintf("replica_%d", r+1))
		if ol, ok := proposals[replicaID]; ok {
			orderings[r] = ho.timestampsToIndices(ol.Timestamps)
		} else {
			orderings[r] = make([]int, nTxns)
			for i := 0; i < nTxns; i++ {
				orderings[r][i] = i
			}
		}
	}
	return orderings
}

func (ho *HypergraphOrderer) timestampsToIndices(timestamps []int64) []int {
	n := len(timestamps)
	type idxTime struct {
		idx       int
		timestamp int64
	}
	items := make([]idxTime, n)
	for i, ts := range timestamps {
		items[i] = idxTime{idx: i, timestamp: ts}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].timestamp < items[j].timestamp
	})
	indices := make([]int, n)
	for rank, item := range items {
		indices[item.idx] = rank
	}
	return indices
}

func (ho *HypergraphOrderer) sort(nodeOrderings [][]int) []int {
	nTxns := len(nodeOrderings[0])

	pref := ho.computePairwisePreferences(nodeOrderings, nTxns)

	clusters := ho.detectCondorcetClusters(pref, nTxns)

	hypergraph := ho.buildHypergraph(pref, clusters, nTxns)

	finalOrder := ho.extractFinalOrdering(hypergraph)

	return finalOrder
}

func (ho *HypergraphOrderer) computePairwisePreferences(orderings [][]int, nTxns int) [][]int {
	nNodes := len(orderings)

	pos := make([][]int, nNodes)
	for node := 0; node < nNodes; node++ {
		pos[node] = make([]int, nTxns)
		for rank, tx := range orderings[node] {
			pos[node][tx] = rank
		}
	}

	pref := make([][]int, nTxns)
	for i := 0; i < nTxns; i++ {
		pref[i] = make([]int, nTxns)
	}

	for i := 0; i < nTxns; i++ {
		for j := i + 1; j < nTxns; j++ {
			countIJ := 0
			for node := 0; node < nNodes; node++ {
				if pos[node][i] < pos[node][j] {
					countIJ++
				}
			}
			countJI := nNodes - countIJ
			pref[i][j] = countIJ
			pref[j][i] = countJI
		}
	}

	return pref
}

func (ho *HypergraphOrderer) detectCondorcetClusters(pref [][]int, nTxns int) [][]int {
	txCanonicalPos := make([]int, nTxns)
	for tx := 0; tx < nTxns; tx++ {
		countBefore := 0
		for other := 0; other < nTxns; other++ {
			if other != tx && pref[other][tx] >= ho.threshold {
				countBefore++
			}
		}
		txCanonicalPos[tx] = countBefore
	}

	sortedTxs := make([]int, nTxns)
	for i := 0; i < nTxns; i++ {
		sortedTxs[i] = i
	}
	sort.Slice(sortedTxs, func(i, j int) bool {
		return txCanonicalPos[sortedTxs[i]] < txCanonicalPos[sortedTxs[j]]
	})

	if nTxns == 0 {
		return nil
	}

	clusters := make([][]int, 0)
	currentCluster := []int{sortedTxs[0]}

	for i := 1; i < nTxns; i++ {
		txPrev := sortedTxs[i-1]
		txCurr := sortedTxs[i]
		dist := txCanonicalPos[txCurr] - txCanonicalPos[txPrev]

		if dist < ho.delta {
			currentCluster = append(currentCluster, txCurr)
		} else {
			clusterCopy := make([]int, len(currentCluster))
			copy(clusterCopy, currentCluster)
			clusters = append(clusters, clusterCopy)
			currentCluster = []int{txCurr}
		}
	}
	clusterCopy := make([]int, len(currentCluster))
	copy(clusterCopy, currentCluster)
	clusters = append(clusters, clusterCopy)

	return clusters
}

type HyperedgeDep struct {
	From   int
	To     int
	Weight int
}

type Hypergraph struct {
	Hyperedges     [][]int
	HyperedgeDeps  []HyperedgeDep
	InternalOrders map[int][]int
}

func (ho *HypergraphOrderer) buildHypergraph(pref [][]int, clusters [][]int, nTxns int) *Hypergraph {
	hyperedges := make([][]int, 0)
	for _, c := range clusters {
		if len(c) > 0 {
			copied := make([]int, len(c))
			copy(copied, c)
			hyperedges = append(hyperedges, copied)
		}
	}

	clustered := make(map[int]bool)
	for _, he := range hyperedges {
		for _, tx := range he {
			clustered[tx] = true
		}
	}
	for tx := 0; tx < nTxns; tx++ {
		if !clustered[tx] {
			hyperedges = append(hyperedges, []int{tx})
		}
	}

	deps := make([]HyperedgeDep, 0)
	H := len(hyperedges)
	for i := 0; i < H; i++ {
		for j := i + 1; j < H; j++ {
			hi := hyperedges[i]
			hj := hyperedges[j]

			pij := 0
			pji := 0
			for _, txi := range hi {
				for _, txj := range hj {
					pij += pref[txi][txj]
					pji += pref[txj][txi]
				}
			}

			if float64(pij) > 1.2*float64(pji) {
				deps = append(deps, HyperedgeDep{From: i, To: j, Weight: pij})
			} else if float64(pji) > 1.2*float64(pij) {
				deps = append(deps, HyperedgeDep{From: j, To: i, Weight: pji})
			}
		}
	}

	internalOrders := make(map[int][]int)
	for idx, he := range hyperedges {
		if len(he) == 1 {
			internalOrders[idx] = []int{he[0]}
		} else {
			netPrefs := make([]int, len(he))
			for i, txi := range he {
				for j, txj := range he {
					if i != j {
						netPrefs[i] += pref[txi][txj] - pref[txj][txi]
					}
				}
			}

			type txNetPref struct {
				tx      int
				netPref int
			}
			items := make([]txNetPref, len(he))
			for i, tx := range he {
				items[i] = txNetPref{tx: tx, netPref: netPrefs[i]}
			}
			sort.Slice(items, func(i, j int) bool {
				return items[i].netPref > items[j].netPref
			})

			order := make([]int, len(items))
			for i, item := range items {
				order[i] = item.tx
			}
			internalOrders[idx] = order
		}
	}

	return &Hypergraph{
		Hyperedges:     hyperedges,
		HyperedgeDeps:  deps,
		InternalOrders: internalOrders,
	}
}

func (ho *HypergraphOrderer) topologicalSortHyperedges(hg *Hypergraph) []int {
	H := len(hg.Hyperedges)
	if H == 0 {
		return nil
	}

	adj := make([][]int, H)
	indeg := make([]int, H)

	for i := 0; i < H; i++ {
		adj[i] = make([]int, 0)
	}

	for _, dep := range hg.HyperedgeDeps {
		adj[dep.From] = append(adj[dep.From], dep.To)
		indeg[dep.To]++
	}

	q := list.New()
	for i := 0; i < H; i++ {
		if indeg[i] == 0 {
			q.PushBack(i)
		}
	}

	out := make([]int, 0, H)
	for q.Len() > 0 {
		u := q.Remove(q.Front()).(int)
		out = append(out, u)
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				q.PushBack(v)
			}
		}
	}

	if len(out) != H {
		seen := make(map[int]bool)
		for _, i := range out {
			seen[i] = true
		}
		for i := 0; i < H; i++ {
			if !seen[i] {
				out = append(out, i)
			}
		}
	}

	return out
}

func (ho *HypergraphOrderer) extractFinalOrdering(hg *Hypergraph) []int {
	heOrder := ho.topologicalSortHyperedges(hg)
	final := make([]int, 0)
	for _, idx := range heOrder {
		final = append(final, hg.InternalOrders[idx]...)
	}
	return final
}

func (ho *HypergraphOrderer) mapTxnsByOrder(txns []*message.Transaction, order []int) []*message.Transaction {
	result := make([]*message.Transaction, 0, len(order))
	for _, idx := range order {
		if idx >= 0 && idx < len(txns) {
			result = append(result, txns[idx])
		}
	}
	return result
}

func mapTxnsByIDHyper(txns []*message.Transaction, ids []crypto.Identifier) []*message.Transaction {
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
