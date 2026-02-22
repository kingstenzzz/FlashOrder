package ordering

import "github.com/gitferry/bamboo/message"

type NoneOrderer struct{}

func NewNoneOrderer() *NoneOrderer {
	return &NoneOrderer{}
}

func (no *NoneOrderer) Order(txns []*message.Transaction) []*message.Transaction {
	return txns
}
