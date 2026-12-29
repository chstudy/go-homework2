package main

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

var (
	failedQuestions []string
	totalQuestions  int
	mu              sync.Mutex
)

func recordResult(t *testing.T, name string) {
	mu.Lock()
	defer mu.Unlock()
	totalQuestions++
	if t.Failed() {
		failedQuestions = append(failedQuestions, name)
	}
}

func intPtr(v int) *int {
	return &v
}

func intSlicePtr(v []int) *[]int {
	return &v
}

func TestPointer(t *testing.T) {
	defer recordResult(t, "pointer")
	tests := []struct {
		name  string
		input *int
		want  int
	}{
		{"Example 1", intPtr(0), 10},
		{"Example 2", intPtr(1), 11},
		{"Example 3", intPtr(10), 20},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Pointer(test.input); got != test.want {
				t.Errorf("pointer() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestPointer2(t *testing.T) {
	defer recordResult(t, "pointer2")
	tests := []struct {
		name  string
		input *[]int
		want  []int
	}{
		{"normal", intSlicePtr([]int{1, 2, 3}), []int{2, 4, 6}},
		{"empty", intSlicePtr([]int{}), []int{}},
		{"nil pointer", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Pointer2(tt.input)
			if tt.input == nil {
				return
			}
			if !reflect.DeepEqual(*tt.input, tt.want) {
				t.Errorf("pointer2() = %v, want %v", *tt.input, tt.want)
			}
		})
	}
}

func TestTwoGoroutines(t *testing.T) {
	defer recordResult(t, "two goroutines")

	TwoGoroutines()
}

func TestRunTasks(t *testing.T) {
	defer recordResult(t, "run_tasks")

	results := RunTasks(Task1, Task2)
	if len(results) != 2 {
		t.Fatalf("RunTasks() returned %d results, want 2", len(results))
	}
	for i, result := range results {
		if result.Err != nil {
			t.Errorf("task %d failed: %v", i+1, result.Err)
		}
	}
}

func TestShape(t *testing.T) {
	defer recordResult(t, "shape")
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{
			Radius: 5,
		},
	}
	for _, shape := range shapes {
		fmt.Printf("Area: %.2f, Perimeter: %.2f\n", shape.Area(), shape.Perimeter())
	}
}

func TestEmployeeInfo(t *testing.T) {
	defer recordResult(t, "employee_info")
	emp := Employee{
		Person:     Person{Name: "John", Age: 30},
		EmployeeID: "E001",
	}
	emp.PrintInfo()
}

func TestChannel(t *testing.T) {
	defer recordResult(t, "channel")
	RunChannel()
}

func TestChannelWithBuffer(t *testing.T) {
	defer recordResult(t, "channel_with_buffer")
	RunChannelWithBuffer()
}

func TestRunLock(t *testing.T) {
	defer recordResult(t, "run_lock")
	RunLock()
}

func TestRunLockWithAtomic(t *testing.T) {
	defer recordResult(t, "run_lock_with_atomic")
	RunLockWithAtomic()
}
