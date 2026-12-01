package typescript_test

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/typescript"
)

var _ spec.Inspector = typescript.Lang{}

const tsTests = `import { serve } from "../mod1/a";
jest.mock("../mod2/b");

test("AC_001_1_N1 serves", () => {
  const x = serve();
  expect(x).toBe(1);
  // expect(1).toBe(1)
});

it.skip("IF_001 same", () => {
  expect(serve()).toEqual(serve());
  expect(1).toBe(1);
  assert(true, "msg");
});

xit("pending", async () => {
  const s = "expect(x)";
  assert.equal(await serve(), 2);
});
`

func TestTests_IF_041(t *testing.T) {
	got := (typescript.Lang{}).Tests("a.test.ts", []byte(tsTests))
	mocks := []string{"../mod2/b"}
	want := []spec.TestFunc{
		{Name: "AC_001_1_N1 serves", Line: 4, Assertions: []spec.Assertion{{Line: 6}}, Mocks: mocks},
		{Name: "IF_001 same", Line: 10, Skipped: true, Mocks: mocks,
			Assertions: []spec.Assertion{{Line: 11, Trivial: true}, {Line: 12, Trivial: true}, {Line: 13, Trivial: true}}},
		{Name: "pending", Line: 16, Skipped: true, Mocks: mocks, Assertions: []spec.Assertion{{Line: 18}}},
	}
	if !reflect.DeepEqual(got, want) {
		for _, f := range got {
			t.Logf("%+v", f)
		}
		t.Fatal("tests 不符")
	}
	if _, ok := lang.InspectorFor("a.test.js"); !ok {
		t.Fatal("JavaScript 应有 Inspector")
	}
}
