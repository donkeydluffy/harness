package python_test

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/python"
	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Inspector = python.Lang{}

const pyTests = `import pytest
from unittest import mock


def test_ac_022_1_e2():
    assert True


@mock.patch("pkg.store.save")
def test_save_IF_001(m):
    got = serve()
    assert got == 1, "msg"
    assert got == got
    with pytest.raises(ValueError):
        serve(-1)


class TestServe(unittest.TestCase):
    @unittest.skip("later")
    def test_skip(self):
        self.assertEqual(1, 1)
        # assert False
        self.assertEqual(serve(), 2)
        with mock.patch.object(pkg.cache, "get"):
            pass
`

func TestTests_IF_041(t *testing.T) {
	got := (python.Lang{}).Tests("tests/test_a.py", []byte(pyTests))
	want := []spec.TestFunc{
		{Name: "test_ac_022_1_e2", Line: 5, Assertions: []spec.Assertion{{Line: 6, Trivial: true}}},
		{Name: "test_save_IF_001", Line: 10, Mocks: []string{"pkg.store"},
			Assertions: []spec.Assertion{{Line: 12}, {Line: 13, Trivial: true}, {Line: 14}}},
		{Name: "test_skip", Line: 20, Skipped: true, Mocks: []string{"pkg.cache"},
			Assertions: []spec.Assertion{{Line: 21, Trivial: true}, {Line: 23}}},
	}
	if !reflect.DeepEqual(got, want) {
		for _, f := range got {
			t.Logf("%+v", f)
		}
		t.Fatal("tests 不符")
	}
}
