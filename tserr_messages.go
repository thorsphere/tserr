// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tserr

// Import Go standard package http
import "net/http" // http

// Error ids, error codes and error messages with their potential verbs.
var (
	errmsgCheck                  = errmsg{1, http.StatusPreconditionFailed, "check %v failed: %w"}
	errmsgNotExistent            = errmsg{2, http.StatusNotFound, "%v does not exist"}
	errmsgAlreadyExistent        = errmsg{3, http.StatusConflict, "%v already exists"}
	errmsgOp                     = errmsg{4, http.StatusUnprocessableEntity, "%v %v failed: %w"}
	errmsgNilFailed              = errmsg{5, http.StatusInternalServerError, "%v returned nil, but error expected"}
	errmsgNilExpected            = errmsg{6, http.StatusInternalServerError, "%v returned %w, but nil expected"}
	errmsgEmpty                  = errmsg{7, http.StatusBadRequest, "%v cannot be empty"}
	errmsgEqualStr               = errmsg{8, http.StatusInternalServerError, "value of %v is %v, but expected to be equal to %v"}
	errmsgTypeNotMatching        = errmsg{9, http.StatusMethodNotAllowed, "%v does not match type %v"}
	errmsgForbidden              = errmsg{10, http.StatusForbidden, "operation on %v forbidden"}
	errmsgReturn                 = errmsg{11, http.StatusInternalServerError, "%v returned %v, but %v expected"}
	errmsgHigher                 = errmsg{12, http.StatusInternalServerError, "value of %v is %d, but expected to be at least equal to or higher than %d"}
	errmsgHigherf                = errmsg{14, http.StatusInternalServerError, "value of %v is %g, but expected to be at least equal to or higher than %g"}
	errmsgEqualInt               = errmsg{15, http.StatusInternalServerError, "value of %v is %d, but expected to be equal to %d"}
	errmsgEqual                  = errmsg{16, http.StatusInternalServerError, "variable %v does not equal variable %v, but is expected to be equal"}
	errmsgLower                  = errmsg{17, http.StatusInternalServerError, "value of %v is %d, but expected to be lower than %d"}
	errmsgLowerf                 = errmsg{18, http.StatusInternalServerError, "value of %v is %g, but expected to be lower than %g"}
	errmsgNotSet                 = errmsg{19, http.StatusNotFound, "%v not set"}
	errmsgNotAvailable           = errmsg{20, http.StatusServiceUnavailable, "%v not available: %w"}
	errmsgEqualf                 = errmsg{21, http.StatusInternalServerError, "value of %v is %f, but expected to be equal to %f"}
	errmsgNonPrintable           = errmsg{22, http.StatusBadRequest, "%v contains non-printable runes, but only printable runes are allowed"}
	errmsgNotEqual               = errmsg{23, http.StatusInternalServerError, "variable %v equals variable %v, but not allowed to equal"}
	errmsgDuplicate              = errmsg{24, http.StatusForbidden, "%v is a duplicate and already exists"}
	errmsgLocked                 = errmsg{25, http.StatusLocked, "%v is locked"}
	errmsgMethodNotAllowed       = errmsg{26, http.StatusMethodNotAllowed, "method %v is not allowed for %v"}
	errmsgInvalidJson            = errmsg{27, http.StatusBadRequest, "invalid JSON: %w"}
	errmsgInvalidFormat          = errmsg{28, http.StatusBadRequest, "invalid format of %v %q: %v"}
	errmsgInvalidTimestampFormat = errmsg{29, http.StatusBadRequest, "invalid timestamp format: %w"}
	errmsgStatusNotMatching      = errmsg{30, http.StatusInternalServerError, "status does not match: expected %d, actual %d"}
	errmsgNotFound               = errmsg{31, http.StatusNotFound, "%v not found"}
	errmsgUnexpectedField        = errmsg{32, http.StatusBadRequest, "unexpected field %v"}
	errmsgUnexpectedError        = errmsg{33, http.StatusInternalServerError, "expected %w error, but received %w"}
	errmsgNoChanges              = errmsg{34, http.StatusNotFound, "no changes found: %v"}
	errmsgAborted                = errmsg{35, http.StatusPreconditionFailed, "%v aborted by user"}
	errmsgNilParam               = errmsg{36, http.StatusBadRequest, "%v cannot be nil"}
	errmsgDuplicateKey           = errmsg{37, http.StatusBadRequest, "duplicate key %q (already registered by %q)"}
	errmsgContextDone            = errmsg{38, http.StatusRequestTimeout, "context done: %w"}
	errmsgTooLarge               = errmsg{39, http.StatusRequestEntityTooLarge, "%v is %d bytes, but expected to be at most %d bytes"}
)
