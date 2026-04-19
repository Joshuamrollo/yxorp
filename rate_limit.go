package main

import (
	"sync"
	"time"
)

type Limiter struct {
	mu     sync.RWMutex
	counts map[string]int
	limit  int
}

// extremely basic rate limiter that limits users to n requests per minute
// todo: improve this to use token bucket or something like that
func NewLimiter(limitCount int) *Limiter {
	l := &Limiter{
		counts: make(map[string]int),
		limit: limitCount, 
	}
	
	/*
	clears counter every minute. 
	for range channel works like this- for loop code runs for every item in the channel and when 
	channel is empty then it sleeps and waits until item is added to channel
	*/
	go func() {
		for range time.Tick(1 * time.Minute) {
			l.mu.Lock()
			l.counts = make(map[string]int)
			l.mu.Unlock()
		}
	}()
	
	return l
}

func (l *Limiter) Allow(identity string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.counts[identity]++
	return l.counts[identity] <= l.limit
}