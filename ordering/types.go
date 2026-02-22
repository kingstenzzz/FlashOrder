package ordering

import (
	"github.com/gitferry/bamboo/crypto"
	"github.com/gitferry/bamboo/identity"
)

type OrderedList struct {
	NodeID     identity.NodeID
	Cmds       []crypto.Identifier
	Timestamps []int64
}

type Proposal map[identity.NodeID]*OrderedList
