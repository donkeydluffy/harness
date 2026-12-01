package golang_test

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lang/golang"
	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Inspector = golang.Lang{}

const inspectSrc = `package x

import (
	"testing"

	"github.com/stretchr/testify/assert"
	storemock "demo/internal/store/mock"
)

func TestA(t *testing.T) {
	got := 1
	if got != 1 {
		t.Fatalf("got %d", got)
	}
	assert.Equal(t, got, got)
	assert.True(t, true)
	storemock.New()
}

func TestB(t *testing.T) {
	t.Skip("later")
	if false {
		t.Error("never")
	}
	check(t, 1)
}

func check(tb testing.TB, n int) {
	if n != 1 {
		tb.Fatal(n)
	}
}

func notATest(x int) {}
`

func TestTests_IF_041(t *testing.T) {
	got := (golang.Lang{}).Tests("x_test.go", []byte(inspectSrc))
	want := []spec.TestFunc{
		{Name: "TestA", Line: 10, Assertions: []spec.Assertion{{Line: 13}, {Line: 15, Trivial: true}, {Line: 16, Trivial: true}}, Mocks: []string{"demo/internal/store/mock"}},
		{Name: "TestB", Line: 20, Assertions: []spec.Assertion{{Line: 23, Trivial: true}}, Skipped: true, Calls: []string{"check"}},
		{Name: "check", Line: 28, Assertions: []spec.Assertion{{Line: 30}}, Helper: true},
	}
	if !reflect.DeepEqual(got, want) {
		for _, f := range got {
			t.Logf("%+v", f)
		}
		t.Fatal("tests 不符")
	}
	if _, ok := lang.InspectorFor("a_test.go"); !ok {
		t.Fatal("Go 应有 Inspector")
	}
	if (golang.Lang{}).Tests("x.go", []byte("package x\nfunc (")) != nil {
		t.Fatal("语法错误时返回 nil")
	}
}
