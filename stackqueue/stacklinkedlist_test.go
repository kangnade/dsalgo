package stackqueue

import "testing"

// Here we use Go's pointer auto dereference
func TestIsEmpty(t *testing.T){
	s := &Stack[int]{}
	if !s.IsEmpty(){
		t.Error("Expected a new stack to be empty")
	}

	s.Push(1)
	if s.IsEmpty(){
		t.Error("Expected the stack to be non-empty after 1 push")
	}
}

func TestSize(t *testing.T){
	s := &Stack[int]{}

	if(s.Size() != 0){
		t.Errorf("Expected Size: 0. But got: %d\n", s.Size())
	}

	// push twice
	s.Push(1)
	s.Push(2)
	if(s.Size() != 2){
		t.Errorf("Expected Size: 2. But got: %d\n", s.Size())
	}
}

func TestPush(t *testing.T){
	s := &Stack[string]{}

	s.Push("Hello")
	s.Push("World")

	if s.Size() != 2{
		t.Errorf("Expected Size: 2. But got: %d\n", s.Size())
	}

	top, _ := s.Peek()
	if top != "World"{
		t.Errorf("Expected World. But got: %s\n", top)
	}
}

func TestPop(t *testing.T){
	s := &Stack[int]{}

	_, err := s.Pop()
	if err == nil{
		t.Error("Expected an error message: Pop from empty stack")
	}

	s.Push(1)
	s.Push(2)

	val, err := s.Pop()
	if err != nil{
		t.Errorf("Unexpected error occurred: %v\n", err)
	}

	if val != 2{
		t.Errorf("Expected value: 2. But got value: %d\n", val)
	}

	if s.Size() != 1{
		t.Errorf("Expected size: 1. But got size: %d\n", s.Size())
	}
}

func TestPeek(t *testing.T){
	s := &Stack[int]{}

	// peek from empty Stack give error
	_, err := s.Peek()
	if err == nil{
		t.Error("Expected error message: Peek from empty Stack")
	}

	s.Push(69)
	val, err := s.Peek()

	if err != nil{
		t.Errorf("Unexpected error occurred: %v\n", err)
	}

	if val != 69{
		t.Errorf("Expected value: 69. But got value: %d\n", val)
	}

	if s.Size() != 1{
		t.Errorf("Expected size: 1. But got size: %d\n", s.Size())
	}
}

func TestToSlice(t *testing.T){

	// Empty Stack should return empty slice
	t.Run("Empty Stack should return empty slice", func(t *testing.T){
		s := &Stack[int]{}

		result := s.ToSlice()
		if len(result) != 0{
			t.Errorf("Expected an empty slice, but got non-empty slice: %v\n", result)
		}
	})

	// Slice order matches Stack's top down approach
	t.Run("Slice order should match Stack's", func(t *testing.T){
		s := &Stack[int]{}
		s.Push(1)
		s.Push(2)
		s.Push(3)

		// expected slice result is {3, 2, 1}
		expected := []int{3, 2, 1}
		result := s.ToSlice()

		if len(expected) != len(result){
			t.Errorf("Expected resulting slice len to be: %d, but got: %d\n", len(expected), len(result))
		}

		for i, val := range result{
			if val != expected[i]{
				t.Errorf("Expected %dth element: %d, but got: %d\n", i, expected[i], val)
			}
		}
	})

	// Stack unchanged after calling ToSlice
	t.Run("Stack should be unchanged after calling ToSlice", func(t *testing.T){
		s := &Stack[int]{}
		s.Push(1)
		s.Push(2)
		s.Push(3)

		s.ToSlice()

		if s.Size() != 3{
			t.Errorf("Expected size: 3. But got size: %d\n", s.Size())
		}

		top, _ := s.Peek()
		if top != 3{
			t.Errorf("Expected top to be 3 after ToSlice, but got: %d\n", top)
		}
	})
	// ToSlice works with string type
	t.Run("Slice should work with string type", func(t *testing.T){
		s := &Stack[string]{}
		s.Push("Go")
		s.Push("love")
		s.Push("I")

		expected := []string{"I", "love", "Go"}
		result := s.ToSlice()

		if len(expected) != len(result){
			t.Errorf("Expected resulting slice len to be: %d, but got: %d\n", len(expected), len(result))
		}

		for i, val := range result{
			if val != expected[i]{
				t.Errorf("Expected %dth element: %s, but got: %s\n", i, expected[i], val)
			}
		}
	})
}