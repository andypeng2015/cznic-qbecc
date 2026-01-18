// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

var csmithBlacklist []string

var blacklist = map[string]struct{}{
	// C COMPILE FAIL
	"pr20621-1.c": {}, // OOM
	"pr28982b.c":  {}, // OOM

}
