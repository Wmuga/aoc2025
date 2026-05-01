package models

import (
	"errors"
	"io"
)

type Data[T any] struct {
	Res   T
	Error error
}

func ParseChan[T any](input []string, f func(string) (T, error)) <-chan Data[T] {
	c := make(chan Data[T], 1)

	go func() {
		defer func() {
			close(c)
		}()

		for _, line := range input {
			data, err := f(line)
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				c <- Data[T]{Error: err}
				return
			}
			c <- Data[T]{Res: data}
		}
	}()

	return c
}
