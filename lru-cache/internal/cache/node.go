package cache

import "time"

type Value any

type Node struct {
	Key    string
	Value  Value
	Expiry time.Time
}

func (n *Node) HasExpired() bool {
	return n.Expiry.Before(time.Now())
}

func (n *Node) SetTTL(eTime time.Duration) {
	n.Expiry = time.Now().Add(eTime)
}

func (n *Node) SetValue(val any) {
	n.Value = val
}

func CreateNode(key string, val Value, eTime time.Duration) *Node {
	newNode := Node{Key: key}
	newNode.SetTTL(eTime)
	newNode.SetValue(val)
	return &newNode
}
