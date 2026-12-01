// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tserr

// All tests for all exported error functions are implemented here, with the exception of NilPtr(). The
// test of NilPtr() exists in a separate source file. Each error function runs through up to three
// tests.
//
//     1) Test for all functions: returned error is not nil, holds an error message in valid
//        JSON format and equals the expected error message
//     2) Additional test for error functions with multiple arguments passed in a struct:
//        Check for returned error if pointer to argument struct is nil
//     3) Additional test for error functions with multiple arguments passed in a struct and
//        one argument is of type error: Check if return value is nil in case provided
//        error in argument struct is nil.
//
// The structure of all test functions follows the same pattern. For an example, please see
// tests for Check: TestCheck, TestCheckNil, TestCheckNilErr

// Import standard library packages
import (
	"fmt"     // fmt
	"testing" // testing
)

// test variables
var (
	strFoo   string  = "foo"                   // test variable of type string
	errFoo   error   = fmt.Errorf("foo error") // test variable of type error
	int64Foo int64   = 42                      // test variable of type int64
	intFoo   int     = 7                       // test variable of type int
	floatFoo float64 = 314                     // test variable of type float64
)

func TestCheckNil(t *testing.T) {
	if err := Check(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestCheck(t *testing.T) {
	a := CheckArgs{
		F:   strFoo,
		Err: errFoo,
	}
	em := &errmsgCheck
	err := Check(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.F, a.Err)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNotExistent(t *testing.T) {
	a := strFoo
	em := &errmsgNotExistent
	err := NotExistent(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestAlreadyExistent(t *testing.T) {
	a := strFoo
	em := &errmsgAlreadyExistent
	err := AlreadyExistent(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestOpNil(t *testing.T) {
	if err := Op(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestOp(t *testing.T) {
	a := OpArgs{
		Op:  strFoo,
		Fn:  strFoo,
		Err: errFoo,
	}
	em := &errmsgOp
	err := Op(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Op, a.Fn, a.Err)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNilFailed(t *testing.T) {
	a := strFoo
	em := &errmsgNilFailed
	err := NilFailed(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNilExpectedNil(t *testing.T) {
	if err := NilExpected(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestNilExpected(t *testing.T) {
	a := NilExpectedArgs{
		Op:  strFoo,
		Err: errFoo,
	}
	em := &errmsgNilExpected
	err := NilExpected(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Op, a.Err)),
	}
	testEqualJson(t, err, &emsg)
}

func TestEmpty(t *testing.T) {
	a := strFoo
	em := &errmsgEmpty
	err := Empty(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestEqualStrNil(t *testing.T) {
	if err := EqualStr(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestEqualStr(t *testing.T) {
	a := EqualStrArgs{
		Var:    strFoo,
		Actual: strFoo,
		Want:   strFoo,
	}
	em := &errmsgEqualStr
	err := EqualStr(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.Want)),
	}
	testEqualJson(t, err, &emsg)
}

func TestTypeNotMatchingNil(t *testing.T) {
	if err := TypeNotMatching(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestTypeNotMatching(t *testing.T) {
	a := TypeNotMatchingArgs{
		Actual: strFoo,
		Want:   strFoo,
	}
	em := &errmsgTypeNotMatching
	err := TypeNotMatching(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Actual, a.Want)),
	}
	testEqualJson(t, err, &emsg)
}

func TestForbidden(t *testing.T) {
	a := strFoo
	em := &errmsgForbidden
	err := Forbidden(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestReturnNil(t *testing.T) {
	if err := Return(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestReturn(t *testing.T) {
	a := ReturnArgs{
		Op:     strFoo,
		Actual: strFoo,
		Want:   strFoo,
	}
	em := &errmsgReturn
	err := Return(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Op, a.Actual, a.Want)),
	}
	testEqualJson(t, err, &emsg)
}

func TestHigherNil(t *testing.T) {
	if err := Higher(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestHigher(t *testing.T) {
	a := HigherArgs{
		Var:        strFoo,
		Actual:     int64Foo,
		LowerBound: int64Foo,
	}
	em := &errmsgHigher
	err := Higher(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.LowerBound)),
	}
	testEqualJson(t, err, &emsg)
}

func TestHigherfNil(t *testing.T) {
	if err := Higherf(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestHigherf(t *testing.T) {
	a := HigherfArgs{
		Var:        strFoo,
		Actual:     floatFoo,
		LowerBound: floatFoo,
	}
	em := &errmsgHigherf
	err := Higherf(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.LowerBound)),
	}
	testEqualJson(t, err, &emsg)
}

func TestEqualIntNil(t *testing.T) {
	if err := EqualInt(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestEqualInt(t *testing.T) {
	a := EqualIntArgs{
		Var:    strFoo,
		Actual: int64Foo,
		Want:   int64Foo,
	}
	em := &errmsgEqualInt
	err := EqualInt(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.Want)),
	}
	testEqualJson(t, err, &emsg)
}

func TestEqualNil(t *testing.T) {
	if err := Equal(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestEqual(t *testing.T) {
	a := EqualArgs{
		X: strFoo,
		Y: strFoo,
	}
	em := &errmsgEqual
	err := Equal(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.X, a.Y)),
	}
	testEqualJson(t, err, &emsg)
}

func TestLowerNil(t *testing.T) {
	if err := Lower(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestLower(t *testing.T) {
	a := LowerArgs{
		Var:         strFoo,
		Actual:      int64Foo,
		HigherBound: int64Foo,
	}
	em := &errmsgLower
	err := Lower(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.HigherBound)),
	}
	testEqualJson(t, err, &emsg)
}

func TestLowerfNil(t *testing.T) {
	if err := Lowerf(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestLowerf(t *testing.T) {
	a := LowerfArgs{
		Var:         strFoo,
		Actual:      floatFoo,
		HigherBound: floatFoo,
	}
	em := &errmsgLowerf
	err := Lowerf(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.HigherBound)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNotSet(t *testing.T) {
	a := strFoo
	em := &errmsgNotSet
	err := NotSet(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNotAvailableNil(t *testing.T) {
	if err := NotAvailable(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestNotAvailable(t *testing.T) {
	a := NotAvailableArgs{
		S:   strFoo,
		Err: errFoo,
	}
	em := &errmsgNotAvailable
	err := NotAvailable(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.S, a.Err)),
	}
	testEqualJson(t, err, &emsg)
}

func TestEqualfNil(t *testing.T) {
	if err := Equalf(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestEqualf(t *testing.T) {
	a := EqualfArgs{
		Var:    strFoo,
		Actual: floatFoo,
		Want:   floatFoo,
	}
	em := &errmsgEqualf
	err := Equalf(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Var, a.Actual, a.Want)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNonPrintable(t *testing.T) {
	a := strFoo
	em := &errmsgNonPrintable
	err := NonPrintable(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNotEqualNil(t *testing.T) {
	if err := NotEqual(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestNotEqual(t *testing.T) {
	a := NotEqualArgs{
		X: strFoo,
		Y: strFoo,
	}
	em := &errmsgNotEqual
	err := NotEqual(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.X, a.Y)),
	}
	testEqualJson(t, err, &emsg)
}

func TestDuplicate(t *testing.T) {
	a := strFoo
	em := &errmsgDuplicate
	err := Duplicate(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestLocked(t *testing.T) {
	a := strFoo
	em := &errmsgLocked
	err := Locked(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestMethodNotAllowedNil(t *testing.T) {
	if err := MethodNotAllowed(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	a := MethodNotAllowedArgs{
		Method:   strFoo,
		Resource: strFoo,
	}
	em := &errmsgMethodNotAllowed
	err := MethodNotAllowed(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Method, a.Resource)),
	}
	testEqualJson(t, err, &emsg)
}

func TestInvalidJson(t *testing.T) {
	a := errFoo
	em := &errmsgInvalidJson
	err := InvalidJson(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestInvalidFormatNil(t *testing.T) {
	if err := InvalidFormat(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestInvalidFormat(t *testing.T) {
	a := InvalidFormatArgs{
		F:      strFoo,
		Value:  strFoo,
		Detail: strFoo,
	}
	em := &errmsgInvalidFormat
	err := InvalidFormat(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.F, a.Value, a.Detail)),
	}
	testEqualJson(t, err, &emsg)
}

func TestInvalidTimestampFormat(t *testing.T) {
	a := errFoo
	em := &errmsgInvalidTimestampFormat
	err := InvalidTimestampFormat(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestStatusNotMatchingNil(t *testing.T) {
	if err := StatusNotMatching(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestStatusNotMatching(t *testing.T) {
	a := StatusNotMatchingArgs{
		Expected: intFoo,
		Actual:   intFoo,
	}
	em := &errmsgStatusNotMatching
	err := StatusNotMatching(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Expected, a.Actual)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNotFound(t *testing.T) {
	a := strFoo
	em := &errmsgNotFound
	err := NotFound(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestUnexpectedField(t *testing.T) {
	a := strFoo
	em := &errmsgUnexpectedField
	err := UnexpectedField(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestUnexpectedErrorNil(t *testing.T) {
	if err := UnexpectedError(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestUnexpectedError(t *testing.T) {
	a := UnexpectedErrorArgs{
		Expected: errFoo,
		Actual:   errFoo,
	}
	em := &errmsgUnexpectedError
	err := UnexpectedError(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Expected, a.Actual)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNoChanges(t *testing.T) {
	a := strFoo
	em := &errmsgNoChanges
	err := NoChanges(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestAborted(t *testing.T) {
	a := strFoo
	em := &errmsgAborted
	err := Aborted(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestNilParam(t *testing.T) {
	a := strFoo
	em := &errmsgNilParam
	err := NilParam(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestDuplicateKeyNil(t *testing.T) {
	if err := DuplicateKey(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestDuplicateKey(t *testing.T) {
	a := DuplicateKeyArgs{
		Key:      strFoo,
		Existing: strFoo,
	}
	em := &errmsgDuplicateKey
	err := DuplicateKey(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.Key, a.Existing)),
	}
	testEqualJson(t, err, &emsg)
}

func TestContextDone(t *testing.T) {
	a := errFoo
	em := &errmsgContextDone
	err := ContextDone(a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a)),
	}
	testEqualJson(t, err, &emsg)
}

func TestTooLargeNil(t *testing.T) {
	if err := TooLarge(nil); err == nil {
		t.Errorf("%s", errNil)
	}
}

func TestTooLarge(t *testing.T) {
	a := TooLargeArgs{
		F:        strFoo,
		Actual:   int64Foo,
		MaxBytes: int64Foo,
	}
	em := &errmsgTooLarge
	err := TooLarge(&a)
	if err == nil {
		t.Fatal(errNil)
	}
	testValidJson(t, err)
	emsg := errmsg{
		em.Id,
		em.C,
		fmt.Sprintf("%v", fmt.Errorf(em.M, a.F, a.Actual, a.MaxBytes)),
	}
	testEqualJson(t, err, &emsg)
}
