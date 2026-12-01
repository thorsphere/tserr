// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package tserr provides a small, opinionated toolkit for structured error
// messages in JSON format, with an HTTP-status-code-aligned code.
//
// Each function returns an error whose string is JSON like:
//
//	{"error":{"id":<int>,"code":<int>,"message":"<string>"}}
//
// - `id` is a package-level error identifier (incremental, `0` = nil pointer).
// - `code` is a related HTTP status code (e.g. 400, 404, 409, 500).
// - `message` is a pre-defined message template (supports fmt-style verbs).
//
// Two patterns exist:
// 1. Single-arg errors via direct function params, e.g. `tserr.Empty("path")`.
// 2. Multi-arg errors via struct pointer args, e.g.:
//
//	err := tserr.EqualStr(&tserr.EqualStrArgs{
//	    Var: "name", Actual: "foo", Want: "bar",
//	})
//
// If a multi-arg struct pointer is nil, `tserr.NilPtr()` is returned.
// Otherwise the template is formatted and wrapped as JSON.
package tserr

// Import packages
import (
	"encoding/json" // Import the json package to encode error messages.
	"fmt"           // Import the fmt package to format and wrap errors.
)

// Struct errmsg contains content of the error message.
//   - Id: consecutively numbered error id as integer; JSON element "id"
//     NilPtr() always returns id 0.
//   - C: relating HTTP status code as integer; JSON element "code"
//   - M: error message as string, which may contain verbs; JSON element "message"
type errmsg struct {
	Id int    `json:"id"`      // id
	C  int    `json:"code"`    // error code (HTTP status code)
	M  string `json:"message"` // error message
}

// Struct errwrap is the root element holding the error message.
type errwrap struct {
	E errmsg `json:"error"` // root element
}

// jsonError holds the JSON representation and the underlying formatted error.
type jsonError struct {
	text string // The serialized JSON envelope returned to callers.
	err  error  // The formatted error, including any causes wrapped with %w.
}

// Error returns the serialized JSON envelope.
func (e *jsonError) Error() string {
	// Return the encoded envelope without reformatting it.
	return e.text
}

// Unwrap returns the formatted error underlying the JSON envelope.
func (e *jsonError) Unwrap() error {
	// Preserve access to the formatted message and its wrapped causes.
	return e.err
}

// errorf returns the JSON formatted error based on the provided pointer to
// the error message provided as struct errmsg. The error message may contain
// verbs. The contents of the verbs is provided by optional additional arguments.
func errorf(e *errmsg, a ...any) error {
	// If no message was supplied, use the nil pointer definition directly.
	if e == nil {
		// Use nilPtr without calling NilPtr, which delegates to errorf.
		e = &nilPtr
		// Ignore arguments intended for the missing message definition.
		a = nil
	}
	// Format the message and retain the causes supplied through %w.
	err := fmt.Errorf(e.M, a...)
	// Encode the envelope so quotes and control characters are escaped as JSON.
	data, marshalErr := json.Marshal(errwrap{E: errmsg{Id: e.Id, C: e.C, M: err.Error()}})
	// Defend against encoding failures if the envelope gains unsupported fields.
	if marshalErr != nil {
		// Keep the original ID, code, and error chain even if encoding fails.
		return &jsonError{text: fmt.Sprintf(`{"error":{"id":%d,"code":%d,"message":"could not encode error message"}}`, e.Id, e.C), err: err}
	}
	// Return the encoded envelope with the original formatted error attached.
	return &jsonError{text: string(data), err: err}
}
