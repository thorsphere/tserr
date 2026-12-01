// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tserr

// Import packages
import (
	"encoding/json" // Import the json package to validate error envelopes.
	"errors"        // Import the errors package to inspect wrapped causes.
	"fmt"           // Import the fmt package to format errors.
	"strconv"       // Import the strconv package for a typed error cause.
	"testing"       // Import the testing package to report test failures.
)

// errNil and errNNil hold standard error strings when tests fail
var (
	// a function under test returns nil, but an error is expected
	errNil string = "nil returned, but error expected"
)

// TestErrorfNil tests the return value of errorf if nil is provided.
// The test fails if errorf returns nil.
func TestErrorfNil(t *testing.T) {
	err := errorf(nil)
	if err == nil {
		t.Error(errNil)
	}
}

// TestErrorfJSON verifies JSON escaping and preservation of wrapped causes.
func TestErrorfJSON(t *testing.T) {
	// Include characters that require JSON escaping or replacement.
	value := "quote\" slash\\ newline\n tab\t control\x00 <>& \u2028\xff"
	// Use a typed cause containing quotes to exercise errors.As and escaping.
	cause := &strconv.NumError{Func: "Atoi", Num: "not\na number", Err: strconv.ErrSyntax}
	// Use a second cause to check that multiple %w operands survive.
	other := errors.New("second\ncause")
	// Define cases for nil definitions, plain messages, and wrapped causes.
	tests := []struct {
		name   string  // The subtest name.
		def    *errmsg // The error definition passed to errorf.
		args   []any   // The arguments used to format the message.
		want   errmsg  // The expected JSON envelope content.
		causes []error // The causes that errors.Is should find.
	}{
		{name: "nil definition", args: []any{"ignored"}, want: nilPtr},
		{name: "escaped characters", def: &errmsg{1, 400, "%s"}, args: []any{value}, want: errmsg{1, 400, value}},
		{name: "one cause", def: &errmsg{2, 400, "parse: %w"}, args: []any{cause}, want: errmsg{2, 400, "parse: " + cause.Error()}, causes: []error{cause, strconv.ErrSyntax}},
		{name: "multiple causes", def: &errmsg{3, 400, "%w; %w"}, args: []any{cause, other}, want: errmsg{3, 400, cause.Error() + "; " + other.Error()}, causes: []error{cause, other}},
	}
	// Run the same JSON and error-chain checks for each case.
	for _, tc := range tests {
		// Report failures under the name of the case.
		t.Run(tc.name, func(t *testing.T) {
			// Format the error using the definition and arguments under test.
			err := errorf(tc.def, tc.args...)
			// Check the serialized envelope against encoding/json's output.
			testEqualJson(t, err, &tc.want)
			// Verify that one unwrap yields the original, unescaped message.
			if inner := errors.Unwrap(err); inner == nil || inner.Error() != tc.want.M {
				// Report the underlying message if it was lost or changed.
				t.Errorf("errors.Unwrap() = %v, want %q", inner, tc.want.M)
			}
			// Check that every expected cause is reachable.
			for _, want := range tc.causes {
				// Match causes by identity, including nested causes.
				if !errors.Is(err, want) {
					// Report any cause the error chain no longer exposes.
					t.Errorf("errors.Is(%v, %v) = false", err, want)
				}
			}
			// Check typed cause lookup in cases with wrapped errors.
			if len(tc.causes) != 0 {
				// Capture the typed cause for comparison with the original.
				var got *strconv.NumError
				// Verify that errors.As returns the original typed cause.
				if !errors.As(err, &got) || got != cause {
					// Report an absent or different typed cause.
					t.Errorf("errors.As() matched %v, want %v", got, cause)
				}
			}
		})
	}
}

// TestNil tests the return value of NilPtr():
// - checks if returned value is not nil
// - checks if returned error message is in valid JSON format
// - checks if returned error message matches expected error message
func TestNil(t *testing.T) {
	// call NilPtr and retrieve error
	err := NilPtr()
	// If error is nil, then test fails immediately
	if err == nil {
		t.Fatal(errNil)
	}
	// check returned error message if it is in valid JSON format
	testValidJson(t, err)
	// check returned error message if it equals the expected error message
	testEqualJson(t, err, &nilPtr)
}

// testValidJson tests if the error messag eis in valid JSON format
// and returns an error if not
func testValidJson(t *testing.T, e error) {
	// Panic if t is nil
	if t == nil {
		panic("nil pointer")
	}
	// convert error to []byte type and check for valid JSON format using
	// the encoding/json standard library package
	if !json.Valid(fmt.Appendf(nil, "%v", e)) {
		// report error in case the error message is not in valid JSON format
		t.Error("not in valid json format")
	}
}

// testEqualJson tests if the error message in e equals the expected error message
// in emsg. The expected error message is constructed by using Marshal of the
// encoding/json standard library package. It returns an error if the expected
// error message does not equal the actual error message
func testEqualJson(t *testing.T, e error, emsg *errmsg) {
	// Panic if t is nil
	if t == nil {
		panic("nil pointer")
	}
	// if pointer emsg is nil then test fails immediately
	if emsg == nil {
		t.Fatal("nil pointer")
	}
	// generate expected error message by using Marshal from the
	// encoding/json standard library package
	j, errj := json.Marshal(&errwrap{*emsg})
	// if Marshal returns an error, test fails immediately
	if errj != nil {
		t.Fatal(errj)
	}
	// return an error, if error messages do not match
	if fmt.Sprintf("%v", e) != string(j) {
		t.Errorf("%v does not equal %v", e, string(j))
	}
}
