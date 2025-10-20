// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

var csmithBlacklist []string

var blacklist = map[string]struct{}{
	// GO EXEC FAIL:

	"va-arg-10.c": {}, //TODO https://gitlab.com/cznic/qbecc/-/issues/8
}
