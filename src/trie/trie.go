package trie

import (
	"slices"
	"strings"
)

type node[T any] struct {
	childrens map[string](*node[T])
	value     *T
}

func New[T any]() *node[T] {
	return &node[T]{}
}

func (root *node[T]) Insert(name string, value T) {
	elements := splitAndReverse(name)
	current := root

	for _, el := range elements {
		if current.childrens == nil {
			current.childrens = make(map[string]*node[T])
		}
		if current.childrens[el] == nil {
			current.childrens[el] = New[T]()
		}
		current = current.childrens[el]
	}

	current.value = &value
}

func (root *node[T]) GetLongest(name string) (value T, found bool) {
	elements := splitAndReverse(name)
	var lastMatching *T = nil
	current := root

	for _, el := range elements {
		child := current.childrens[el]
		if child == nil {
			return returnLongestResult(lastMatching, value)
		}

		if child.value != nil {
			lastMatching = child.value
		}

		current = child
	}

	return returnLongestResult(lastMatching, value)
}

func returnLongestResult[T any](lastMatching *T, value T) (T, bool) {
	if lastMatching != nil {
		return *lastMatching, true
	}
	return value, false
}

func splitAndReverse(name string) []string {
	list := strings.Split(name, ".")
	slices.Reverse(list)
	return list
}
