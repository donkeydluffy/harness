package java_test

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/java"
	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Inspector = java.Lang{}

const javaTests = `package com.acme.api;

import com.acme.store.Store;
import com.acme.cache.Cache;
import org.junit.jupiter.api.Test;

class ServeTest {
    @Mock private Store store;

    @Test
    void serve_IF_001() {
        assertEquals(2, api.serve(store));
        assertThat(api.x()).isEqualTo(api.x());
        verify(store).save();
    }

    @Disabled("later")
    @Test
    public void skipped() {
        assertTrue(true);
        Cache c = mock(Cache.class);
    }
}
`

func TestTests_IF_041(t *testing.T) {
	got := (java.Lang{}).Tests("src/test/java/ServeTest.java", []byte(javaTests))
	mocks := []string{"com.acme.store.Store", "com.acme.cache.Cache"}
	want := []spec.TestFunc{
		{Name: "serve_IF_001", Line: 10, Mocks: mocks, Assertions: []spec.Assertion{{Line: 12}, {Line: 13, Trivial: true}, {Line: 14}}},
		{Name: "skipped", Line: 18, Skipped: true, Mocks: mocks, Assertions: []spec.Assertion{{Line: 20, Trivial: true}}},
	}
	if !reflect.DeepEqual(got, want) {
		for _, f := range got {
			t.Logf("%+v", f)
		}
		t.Fatal("tests 不符")
	}
}
