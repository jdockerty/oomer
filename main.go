package main

import (
	"log"
	"os"
	"time"
)

const (
	// Size of each allocation step.
	chunkSize = 10 << 20 // 10 MiB

	// Pause between allocation steps, so memory grows steadily rather than all at once.
	chunkInterval = 100 * time.Millisecond

	// Safety cap for running without a memory limit, e.g. locally. If this much memory
	// has been allocated and the process is still alive, no limit was enforced.
	maxAllocation = 1 << 30 // 1 GiB

	// Linux page size; each page of a chunk is written to so it is actually backed by memory.
	pageSize = 4096
)

// main keeps allocating memory until the kernel OOM killer terminates the container
// for exceeding its memory limit. Kubernetes then reports the container's last state
// as 'Terminated' with reason 'OOMKilled' (exit code 137).
//
// Simply exiting with code 137 is not enough: Kubernetes reports that as reason 'Error',
// the same as any other SIGKILL, e.g. after a failed liveness probe.
func main() {
	var chunks [][]byte

	for allocated := 0; allocated < maxAllocation; allocated += chunkSize {
		chunk := make([]byte, chunkSize)
		// Freshly allocated memory is not resident until it is written to.
		for i := 0; i < len(chunk); i += pageSize {
			chunk[i] = 1
		}
		// Keep a reference so the garbage collector cannot free it.
		chunks = append(chunks, chunk)

		log.Printf("allocated %d MiB", (allocated+chunkSize)>>20)
		time.Sleep(chunkInterval)
	}

	log.Printf("allocated %d MiB without being OOMKilled, is a memory limit set?", maxAllocation>>20)
	os.Exit(1)
}
