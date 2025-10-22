// Because go lang is a strictly typed language, we need to start with defining different types and structs.

package main

import (
	"fmt"
	"time"
)

type Task struct {
	ID          int        `json:"id"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func main() {
	// create a new task
	task1 := Task{
		ID:          1,
		Description: "Learning Go Programming Language",
		Completed:   false,
		CreatedAt:   time.Now(),
		CompletedAt: nil,
	}

	fmt.Printf("Task: %v\n", task1)

}
