package cache

type DllNode struct {
	Node     *Node
	Previous *DllNode
	Next     *DllNode
}

func CreateDllNode(n *Node) *DllNode {
	return &DllNode{
		Node: n,
	}
}

type DoublyLinkedList struct {
	Head *DllNode
	Tail *DllNode
	Size int64
}

func NewDoublyLinkedList() *DoublyLinkedList {
	return &DoublyLinkedList{}
}

func (dll *DoublyLinkedList) AddFront(node *DllNode) {
	if dll.Head == nil {
		dll.Head = node
		dll.Tail = node
	} else {
		node.Next = dll.Head
		dll.Head.Previous = node
		dll.Head = node
	}
	dll.Size++
}

func (dll *DoublyLinkedList) AddBack(node *DllNode) {
	if dll.Tail == nil {
		dll.Head = node
		dll.Tail = node
	} else {
		node.Previous = dll.Tail
		dll.Tail.Next = node
		dll.Tail = node
	}
	dll.Size++
}

func (dll *DoublyLinkedList) Remove(node *DllNode) {
	if node.Previous != nil {
		node.Previous.Next = node.Next
	} else {
		dll.Head = node.Next
	}
	if node.Next != nil {
		node.Next.Previous = node.Previous
	} else {
		dll.Tail = node.Previous
	}
	node.Previous = nil
	node.Next = nil
	dll.Size--
}

func (dll *DoublyLinkedList) MoveToFront(node *DllNode) {
	if node == dll.Head {
		return
	}
	dll.Remove(node)
	dll.AddFront(node)
}

func (dll *DoublyLinkedList) IsEmpty() bool {
	return dll.Size == 0
}

func (dll *DoublyLinkedList) GetSize() int64 {
	return dll.Size
}

// RemoveLastNode removes from back and returns the removed node's inner Node (for key cleanup).
func (dll *DoublyLinkedList) RemoveLastNode() *Node {
	if dll.Tail == nil {
		return nil
	}
	lastNode := dll.Tail
	dll.Remove(lastNode)
	return lastNode.Node
}
