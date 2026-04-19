package main

import (
	"log"
	"sync"
	"time"
)

// starting workers to handle writing logs to db from the log channel 
func StartWorkerPool(workerCount int, auditChan <-chan string, wg *sync.WaitGroup) {
	for i := 1; i <= workerCount; i++ {
		wg.Add(1) 
		go func(id int) {
			defer wg.Done() 
			for msg := range auditChan {
				// simulating time for writing to db 
				time.Sleep(100 * time.Millisecond)
				log.Printf("[Worker %d] AUDIT: %s", id, msg)
			}
			log.Printf("[Worker %d] Shutting down clean.", id)
		}(i)
	}
}