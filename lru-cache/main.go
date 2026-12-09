package main

import "fmt"

const SIZE = 5

type Node struct {
	Val   string
	Right *Node
	Left  *Node
}

type Queue struct {
	Head   *Node
	Tail   *Node
	Length int
}

type Cache struct {
	Queue Queue
	Hash  Hash
}

func NewCache() Cache {
	return Cache{Queue: NewQueue(), Hash: Hash{}}
}

func NewQueue() Queue {
	head := &Node{}
	tail := &Node{}

	head.Right = tail
	tail.Left = head

	return Queue{Head: head, Tail: tail, Length: 0}
}

func (q *Queue) Display() {
	fmt.Print("Cache: ")
	node := q.Head.Right
	fmt.Printf("%d - [", q.Length)
	for i := 0; i < q.Length; i++ {
		fmt.Printf("{%s}", node.Val)
		if i < q.Length-1 {
			fmt.Print("<->")
		}
		node = node.Right
	}
	fmt.Println("]")
}

func (c *Cache) Check(str string) {
	node := &Node{}

	if val, ok := c.Hash[str]; ok {
		node = c.Remove(val)
	} else {
		node = &Node{Val: str}
	}

	c.Add(node)
	c.Hash[str] = node
}

func (c *Cache) Remove(node *Node) *Node {
	fmt.Printf("Removing %s from cache\n", node.Val)
	left := node.Left
	right := node.Right

	right.Left = left
	left.Right = right

	c.Queue.Length--
	delete(c.Hash, node.Val)
	return node
}

func (c *Cache) Add(node *Node) {
	fmt.Printf("Adding %s to cache\n", node.Val)

	temp := c.Queue.Head.Right
	c.Queue.Head.Right = node
	node.Left = c.Queue.Head
	node.Right = temp
	temp.Left = node

	c.Queue.Length++
	if c.Queue.Length > SIZE {
		c.Remove(c.Queue.Tail.Left)
	}
}

func (c *Cache) Display() {
	c.Queue.Display()
}

type Hash map[string]*Node

func main() {
	fmt.Println("START CACHE")
	cache := NewCache()

	for _, word := range []string{"parrot", "avocado", "dragonfruit", "tree", "potato", "tomato", "tree", "dog"} {
		cache.Check(word)
		cache.Display()
	}

}
