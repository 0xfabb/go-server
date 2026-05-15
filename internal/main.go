package main

import (
	"fmt"
	"time"
)

func main() {
	q := types.Queue{}
	val := make(map[int]string)
	val[1] = "vansh0"
	val2 := make(map[int]string)
	val2[4] = "vansh3"
	val3 := make(map[int]string)
	val3[7] = "vansh6"

	q.enQueue(val)
	q.enQueue(val2)
	q.enQueue(val3)
	fmt.Println("======= QUEUE BEFORE CONSUMING =======")
	fmt.Println(q.items)

	q.consume()
	q.consume()

	fmt.Println("======= QUEUE AFTER CONSUMING =======")
	fmt.Println(q.items)

}

func (q *Queue) enQueue(item map[int]string) {
	q.items = append(q.items, item)
	fmt.Println("Added an item to the queue")
}

func (q *Queue) consume() map[int]string {
	if len(q.items) == 0 {
		return nil
	}
	first := q.items[0]
	time.Sleep(2 * time.Second)
	fmt.Println("Removed an item from the queue")
	q.items = q.items[1:]

	return first
}
