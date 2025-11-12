package observer

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Subject[T any] struct {
	observers []chan T
	mu        sync.Mutex
}

func (s *Subject[T]) AddObserver(obs chan T) {
	s.mu.Lock()
	s.observers = append(s.observers, obs)
	s.mu.Unlock()
}

func (s *Subject[T]) RemoveObserver(obs chan T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, observer := range s.observers {
		if obs == observer {
			s.observers = append(s.observers[:i], s.observers[i+1:]...)
			return
		}
	}
}

func (s *Subject[T]) Notify(message T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(5)*time.Second)
	var wg sync.WaitGroup
	defer cancel()

	wg.Add(len(s.observers))
	for _, observer := range s.observers {
		go func(ctx context.Context, ch chan T) {
			defer wg.Done()
			select {
			case ch <- message:
			case <-ctx.Done():
				slog.Error("notify timeout")
			}
		}(ctx, observer)
	}

	wg.Wait()
}
