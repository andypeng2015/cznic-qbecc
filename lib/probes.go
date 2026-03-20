// Copyright 2026 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qbecc.probes

package qbecc // import "modernc.org/qbecc/lib"

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"
)

const probes = true

var (
	heatMapMu sync.Mutex
	// The actual counters: [TypeID][Depth]
	heatMap  = [maxTypes][maxDepth]uint64{}
	valueMap = [maxTypes][maxDepth]uint64{}
)

const (
	maxTypes = 256
	maxDepth = 8 // We likely don't care about performance beyond depth 8
)

// Global registry to map type pointers to small IDs
var (
	typeToID = make(map[uintptr]int)
	idToName = [maxTypes]string{}
	nextID   = 0
)

func (c *tux) probeIncr(n any, v bool) {
	typPtr := *(*uintptr)(unsafe.Pointer(&n))

	// Get or Assign ID (Mutex only on first sight of a type)
	heatMapMu.Lock()
	id, ok := typeToID[typPtr]
	if !ok && nextID < maxTypes {
		id = nextID
		typeToID[typPtr] = id
		idToName[id] = fmt.Sprintf("%T", n)
		nextID++
	}
	heatMapMu.Unlock()

	// Increment with Depth awareness
	d := c.loopDepth
	if d >= maxDepth {
		d = maxDepth - 1
	}

	if ok || id < maxTypes {
		atomic.AddUint64(&heatMap[id][d], 1)
		if v {
			atomic.AddUint64(&valueMap[id][d], 1)
		}
	}
}

func dumpProbeReport() {
	type entry struct {
		name  string
		total uint64
		score uint64
		depth [maxDepth]uint64
	}

	var table []entry

	heatMapMu.Lock()
	for _, id := range typeToID {
		e := entry{name: idToName[id]}
		for d := 0; d < maxDepth; d++ {
			count := atomic.LoadUint64(&heatMap[id][d])
			e.depth[d] = count
			e.total += count
			// Weighting: 4^depth
			e.score += count * (1 << (2 * uint(d)))
		}
		if e.total > 0 {
			table = append(table, e)
		}
	}
	heatMapMu.Unlock()

	// Sort by Score (Most impactful first)
	sort.Slice(table, func(i, j int) bool {
		return table[i].score > table[j].score
	})

	fmt.Printf("\n--- qbecc Expression Heatmap ---\n")
	fmt.Printf("%-35s %10s %10s | %s\n", "Node Type", "Total", "Score", "Depth (0..7)")
	fmt.Println(strings.Repeat("-", 80))

	for _, e := range table {
		depthStr := ""
		for d := 0; d < maxDepth; d++ {
			if e.depth[d] > 0 {
				depthStr += fmt.Sprintf("%d ", e.depth[d])
			} else {
				depthStr += ". "
			}
		}
		fmt.Printf("%-35s %10d %10d | %s\n",
			strings.TrimPrefix(e.name, "*cc."),
			e.total,
			e.score,
			depthStr,
		)
	}
	fmt.Printf("--------------------------------\n\n")

	table = table[:0]
	heatMapMu.Lock()
	for _, id := range typeToID {
		e := entry{name: idToName[id]}
		for d := 0; d < maxDepth; d++ {
			count := atomic.LoadUint64(&valueMap[id][d])
			e.depth[d] = count
			e.total += count
			// Weighting: 4^depth
			e.score += count * (1 << (2 * uint(d)))
		}
		if e.total > 0 {
			table = append(table, e)
		}
	}
	heatMapMu.Unlock()

	// Sort by Score (Most impactful first)
	sort.Slice(table, func(i, j int) bool {
		return table[i].score > table[j].score
	})

	fmt.Printf("\n--- qbecc Expression Valuemap ---\n")
	fmt.Printf("%-35s %10s %10s | %s\n", "Node Type", "Total", "Score", "Depth (0..7)")
	fmt.Println(strings.Repeat("-", 80))

	for _, e := range table {
		depthStr := ""
		for d := 0; d < maxDepth; d++ {
			if e.depth[d] > 0 {
				depthStr += fmt.Sprintf("%d ", e.depth[d])
			} else {
				depthStr += ". "
			}
		}
		fmt.Printf("%-35s %10d %10d | %s\n",
			strings.TrimPrefix(e.name, "*cc."),
			e.total,
			e.score,
			depthStr,
		)
	}
	fmt.Printf("--------------------------------\n\n")
}
