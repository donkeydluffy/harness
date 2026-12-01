package cpp_test

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/cpp"
	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Inspector = cpp.Lang{}

const cppTests = `#include "store/user_store.h"
#include "api/serve.h"
#include <gtest/gtest.h>

class MockUserStore : public store::UserStore {
 public:
  MOCK_METHOD(int, Get, (int id), (override));
};

TEST(Serve, Get_IF_001) {
  MockUserStore s;
  EXPECT_EQ(Serve(s), 2);
  ASSERT_TRUE(true);
  EXPECT_EQ(Serve(s), Serve(s));
}

TEST(Serve, DISABLED_Later) {
  EXPECT_EQ(1, 1);
}

TEST_F(Fixture, Skipped) {
  GTEST_SKIP() << "later";
}
`

func TestTests_IF_041(t *testing.T) {
	got := (cpp.Lang{}).Tests("tests/serve_test.cc", []byte(cppTests))
	mocks := []string{"store/user_store.h"}
	want := []spec.TestFunc{
		{Name: "Get_IF_001", Line: 10, Mocks: mocks, Assertions: []spec.Assertion{{Line: 12}, {Line: 13, Trivial: true}, {Line: 14, Trivial: true}}},
		{Name: "DISABLED_Later", Line: 17, Skipped: true, Mocks: mocks, Assertions: []spec.Assertion{{Line: 18, Trivial: true}}},
		{Name: "Skipped", Line: 21, Skipped: true, Mocks: mocks},
	}
	if !reflect.DeepEqual(got, want) {
		for _, f := range got {
			t.Logf("%+v", f)
		}
		t.Fatal("tests 不符")
	}
}
