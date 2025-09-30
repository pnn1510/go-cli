package main

import "fmt"

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head   *Node
	length int
}

func (list *LinkedList) insertAtHead(data int) {
	current := &Node{data, nil}

	if list.head == nil {
		list.head = current
	} else {
		next := list.head
		list.head = current
		current.next = next
	}
	list.length += 1
}

func (list *LinkedList) insertAtTail(data int) {
	newNode := &Node{data, nil}

	if list.head == nil {
		list.head = newNode
		return
	}
	current := list.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
	list.length += 1
}

func (list *LinkedList) printList() {
	current := list.head
	for current != nil {
		fmt.Printf("%v -> ", current.data)
		current = current.next
	}
	fmt.Println("nil")
}

func (list *LinkedList) reverseList() {
	var prv, current, next *Node
	prv = nil
	current = list.head
	for current != nil {
		next = current.next
		current.next = prv
		prv = current
		current = next
	}
	list.head = prv
}

func linkedListExample() {
	list := LinkedList{nil, 0}
	list.insertAtTail(1)
	list.insertAtTail(2)
	list.insertAtTail(3)
	// list.insertAtHead(1)
	// list.insertAtHead(2)
	// list.insertAtHead(3)
	list.printList()
	// list.reverseList()
	// list.printList()
}
