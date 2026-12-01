// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tserr

// NilPtr error function is self-used internally
// in the package, so it is provided in this separate source file.

// nilPtr error message is id 0 with error code 500 and a simple
// error message without verbs.
var (
	nilPtr = errmsg{0, 500, "nil pointer"}
)

// NilPtr just provides the error message and does not have arguments.
func NilPtr() error {
	return errorf(&nilPtr)
}
