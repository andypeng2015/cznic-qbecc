// Copyright 2026 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !qbecc.probes

package qbecc // import "modernc.org/qbecc/lib"

const probes = false

func (c *tux) probeIncr(n any, v bool) {}

func dumpProbeReport() {}
