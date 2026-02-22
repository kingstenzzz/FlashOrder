package ordering

import (
	"testing"
	"time"

	"github.com/gitferry/bamboo/message"
	"github.com/stretchr/testify/assert"
)

func TestSimulator_Simulate(t *testing.T) {
	simulator := NewSimulator(4, 10, 50, 42)

	txns := []*message.Transaction{
		{ID: "tx1", Timestamp: time.Now()},
		{ID: "tx2", Timestamp: time.Now()},
		{ID: "tx3", Timestamp: time.Now()},
	}

	proposals := simulator.Simulate(txns)

	assert.Equal(t, 4, len(proposals))

	for nodeID, ol := range proposals {
		assert.Equal(t, 3, len(ol.Cmds))
		assert.Equal(t, 3, len(ol.Timestamps))
		t.Logf("Node %s: timestamps=%v", nodeID, ol.Timestamps)
	}
}

func TestThemisOrderer_Order(t *testing.T) {
	config := Config{
		Algorithm:    AlgorithmThemis,
		NReplicas:    4,
		F:            1,
		TxIntervalMs: 10,
		MaxDelayMs:   50,
		Seed:         42,
	}

	orderer := NewThemisOrderer(config)

	txns := []*message.Transaction{
		{ID: "tx1", Timestamp: time.Now()},
		{ID: "tx2", Timestamp: time.Now()},
		{ID: "tx3", Timestamp: time.Now()},
	}

	result := orderer.Order(txns)

	assert.Equal(t, 3, len(result))
	t.Logf("Ordered transactions: %v", result)
}

func TestThemisOrderer_OrderWithDelay(t *testing.T) {
	config := Config{
		Algorithm:    AlgorithmThemis,
		NReplicas:    4,
		F:            1,
		TxIntervalMs: 5,
		MaxDelayMs:   100,
		Seed:         123,
	}

	orderer := NewThemisOrderer(config)

	txns := make([]*message.Transaction, 10)
	for i := 0; i < 10; i++ {
		txns[i] = &message.Transaction{
			ID:        string(rune('a' + i)),
			Timestamp: time.Now(),
		}
	}

	result := orderer.Order(txns)

	assert.Equal(t, 10, len(result))

	t.Logf("Original order: %v", txns[:])
	t.Logf("Ordered result: %v", result)
}

func TestNoneOrderer_Order(t *testing.T) {
	orderer := NewNoneOrderer()

	txns := []*message.Transaction{
		{ID: "tx1"},
		{ID: "tx2"},
		{ID: "tx3"},
	}

	result := orderer.Order(txns)

	assert.Equal(t, txns, result)
}

func TestNewOrderer(t *testing.T) {
	themisConfig := Config{Algorithm: AlgorithmThemis, NReplicas: 4}
	themisOrderer := NewOrderer(themisConfig)
	_, ok := themisOrderer.(*ThemisOrderer)
	assert.True(t, ok)

	noneConfig := Config{Algorithm: AlgorithmNone}
	noneOrderer := NewOrderer(noneConfig)
	_, ok = noneOrderer.(*NoneOrderer)
	assert.True(t, ok)

	hypergraphConfig := Config{Algorithm: AlgorithmHypergraph}
	hypergraphOrderer := NewOrderer(hypergraphConfig)
	_, ok = hypergraphOrderer.(*HypergraphOrderer)
	assert.True(t, ok)

	defaultConfig := Config{Algorithm: "unknown"}
	defaultOrderer := NewOrderer(defaultConfig)
	_, ok = defaultOrderer.(*NoneOrderer)
	assert.True(t, ok)
}

func TestThemisOrderer_EmptyInput(t *testing.T) {
	config := Config{
		Algorithm:    AlgorithmThemis,
		NReplicas:    4,
		F:            1,
		TxIntervalMs: 10,
		MaxDelayMs:   50,
		Seed:         42,
	}

	orderer := NewThemisOrderer(config)

	result := orderer.Order([]*message.Transaction{})
	assert.Equal(t, 0, len(result))

	result = orderer.Order(nil)
	assert.Nil(t, result)
}

func TestHypergraphOrderer_Order(t *testing.T) {
	config := Config{
		Algorithm:    AlgorithmHypergraph,
		NReplicas:    4,
		F:            1,
		TxIntervalMs: 10,
		MaxDelayMs:   50,
		Seed:         42,
		Gamma:        1.0,
		Phi:          0.1,
	}

	orderer := NewHypergraphOrderer(config)

	txns := []*message.Transaction{
		{ID: "tx1", Timestamp: time.Now()},
		{ID: "tx2", Timestamp: time.Now()},
		{ID: "tx3", Timestamp: time.Now()},
	}

	result := orderer.Order(txns)

	assert.Equal(t, 3, len(result))
	t.Logf("Hypergraph ordered transactions: %v", result)
}

func TestHypergraphOrderer_OrderWithHighConflict(t *testing.T) {
	config := Config{
		Algorithm:    AlgorithmHypergraph,
		NReplicas:    4,
		F:            1,
		TxIntervalMs: 5,
		MaxDelayMs:   100,
		Seed:         123,
		Gamma:        1.0,
		Phi:          0.1,
	}

	orderer := NewHypergraphOrderer(config)

	txns := make([]*message.Transaction, 10)
	for i := 0; i < 10; i++ {
		txns[i] = &message.Transaction{
			ID:        string(rune('a' + i)),
			Timestamp: time.Now(),
		}
	}

	result := orderer.Order(txns)

	assert.Equal(t, 10, len(result))
	t.Logf("Hypergraph ordered result: %v", result)
}

func TestHypergraphOrderer_EmptyInput(t *testing.T) {
	config := Config{
		Algorithm:    AlgorithmHypergraph,
		NReplicas:    4,
		F:            1,
		TxIntervalMs: 10,
		MaxDelayMs:   50,
		Seed:         42,
		Gamma:        1.0,
		Phi:          0.1,
	}

	orderer := NewHypergraphOrderer(config)

	result := orderer.Order([]*message.Transaction{})
	assert.Equal(t, 0, len(result))

	result = orderer.Order(nil)
	assert.Nil(t, result)
}
