package csharp

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Inspector = Lang{}

func TestInspector_FrameworksAndBodies_IF_041(t *testing.T) {
	var l Lang
	if l.Tests("MainWindow.xaml", []byte("<Window />")) != nil {
		t.Fatal(".xaml should return nil")
	}
	if l.Tests("App.csproj", []byte("<Project />")) != nil {
		t.Fatal(".csproj should return nil")
	}
	if l.Tests("Other.cs", []byte("<?xml version=\"1.0\"?><Project />")) != nil {
		t.Fatal("XML content should return nil")
	}

	src := []byte(`using Xunit;
using NUnit.Framework;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using FluentAssertions;
using Shouldly;

public interface IContract {
    [Fact]
    void MustImplement();
}

public abstract class BaseTests {
    [Test]
    public abstract void AbstractCase();
}

public class MultiFrameworkTests {
    [Fact]
    public void XunitValid_IF_001() {
        var got = Run();
        Assert.Equal(1, got);
        Assert.Equal($"val={got}", expected);
        Assert.Throws<InvalidOperationException>(() => Bad());
        Assert.True(items.OfType<int>().Any());
        Assert.Equal(new Dictionary<string, int>(), got);
    }

    [Theory]
    [InlineData(1)]
    public void XunitExpr_IF_002(int x) => Assert.Throws<ArgumentException>(() => { throw new ArgumentException(); });

    [TestMethod]
    [ExpectedException(typeof(InvalidOperationException))]
    public void MsExpected_AC_086_1_N1() {
        Trigger();
    }

    [DataTestMethod]
    [DataRow(1)]
    public void MsFluent_AC_086_1_N1(int x) {
        var got = Compute(x);
        got.Should().Be(1);
        got.ShouldBe(1);
        $"val={got}".Should().Be("val=1");
        got.Should().BeTrue();
        Action act = () => Bad();
        act.Should().Throw<Exception>();
        act.ShouldThrow<Exception>();
    }

    [NUnit.Framework.Test]
    public void NUnitValid_AC_086_1_N1() {
        var got = Compute(1);
        Assert.That(got, Is.EqualTo(1));
        Assert.That(got, Is.Not.Null);
        Assert.That(() => Bad(), Throws.Exception);
        StringAssert.Contains("ok", got);
        CollectionAssert.Contains(list, got);
    }

    [TestCase(1)]
    [TestCaseSource(nameof(Cases))]
    public void EmptyBody_AC_086_1_E1(int x) {}
}
`)
	got := l.Tests("tests/Core.Tests/MultiTests.cs", src)
	if len(got) != 6 {
		t.Fatalf("got %d tests, want 6 (interface/abstract skipped, multi-attrs merged): %+v", len(got), got)
	}
	wantNames := []string{"XunitValid_IF_001", "XunitExpr_IF_002", "MsExpected_AC_086_1_N1", "MsFluent_AC_086_1_N1", "NUnitValid_AC_086_1_N1", "EmptyBody_AC_086_1_E1"}
	wantCounts := []int{5, 1, 1, 6, 5, 0}
	for i, tf := range got {
		if tf.Name != wantNames[i] || len(tf.Assertions) != wantCounts[i] || tf.Skipped {
			t.Fatalf("test[%d] = %+v, want name=%s asserts=%d skipped=false", i, tf, wantNames[i], wantCounts[i])
		}
		for _, a := range tf.Assertions {
			if a.Trivial {
				t.Errorf("test %s had unexpected trivial assertion %+v", tf.Name, a)
			}
		}
	}
	if got[0].Line != 18 || got[2].Assertions[0].Line != 33 {
		t.Errorf("lines: test[0]=%d expectedEx=%d", got[0].Line, got[2].Assertions[0].Line)
	}
}

func TestInspector_TrivialSkipsAndLiterals_IF_041(t *testing.T) {
	var l Lang
	src := []byte(`using Xunit;
using NUnit.Framework;
using FluentAssertions;
using Shouldly;

public class EdgeTests {
    [Fact]
    public void AllTrivial_AC_086_1_E1() {
        Assert.True(true);
        Assert.True(!false);
        Assert.True(1 == 1 && 2 == 2);
        Assert.True(got == got);
        Assert.Equal(1, 1);
        Assert.Equal((got), got);
        Assert.Equal($"plain", "plain");
        Assert.Equal($"{{escaped}}", "x");
        Assert.That(1, Is.EqualTo(1));
        Assert.That(got, Is.EqualTo(got));
        Assert.That(null, Is.Null);
        1.Should().Be(1);
        got.Should().Be(got);
        got.ShouldBe(got);
        true.Should().BeTrue();
        "a".ShouldBe("a");
    }

    [Fact]
    public void NonTrivialCond_AC_086_1_N1() {
        Assert.True(flag && ok == flag);
        Assert.That($"val={got}", Is.EqualTo("val=1"));
        Assert.That(got > 0, "must be positive");
        Assert.Fail("explicit failure");
    }

    [Fact(Skip = "wip")]
    public void SkipFact() { Assert.True(true); }

    [Theory(Skip = "wip")]
    public void SkipTheory(int x) {}

    [Ignore("reason")]
    [TestMethod]
    public void SkipBeforeAttr() {}

    [Test]
    [Explicit("manual")]
    public void SkipExplicit() {}

    [TestCase(1, Ignore = "wip")]
    public void SkipCase1(int x) {}

    [TestCase(1, IgnoreReason = "wip")]
    public void SkipCase2(int x) {}

    [Test]
    public void SkipBodyAndFakeStrings() {
        Assert.Skip("dynamic");
        Assert.Ignore("ignored");
        Assert.Inconclusive("inconclusive");
        // [Fact] public void FakeComment() { Assert.Equal(1, 2); }
        /* [Test] public void FakeBlock() { Assert.Skip("x"); } */
        var s1 = "[Fact] public void FakeNormal() {} Assert.Equal(1, got); Assert.Skip();";
        var s2 = @"Assert.Equal(1, got) ""quoted"" Assert.Ignore()";
        var s3 = $"Assert.Equal(1, got) {s1}";
        var s4 = """
        [Test]
        public void FakeRaw() { Assert.Equal(1, got); }
        """;
    }
}
`)
	got := l.Tests("tests/EdgeTests.cs", src)
	if len(got) != 9 {
		t.Fatalf("got %d tests, want 9: %+v", len(got), got)
	}
	if len(got[0].Assertions) != 16 {
		t.Fatalf("trivial test got %d assertions, want 16: %+v", len(got[0].Assertions), got[0].Assertions)
	}
	for _, a := range got[0].Assertions {
		if !a.Trivial {
			t.Errorf("expected trivial assertion in AllTrivial: %+v", a)
		}
	}
	if len(got[1].Assertions) != 4 {
		t.Fatalf("non-trivial cond test got %d assertions, want 4: %+v", len(got[1].Assertions), got[1].Assertions)
	}
	for _, a := range got[1].Assertions {
		if a.Trivial {
			t.Errorf("expected non-trivial assertion in NonTrivialCond: %+v", a)
		}
	}
	for i := 2; i < 8; i++ {
		if !got[i].Skipped {
			t.Errorf("test[%d] (%s) expected Skipped=true", i, got[i].Name)
		}
	}
	// Body skips (Assert.Skip/Ignore/Inconclusive) are NOT assertions, and fake strings/comments are ignored.
	if !got[8].Skipped || len(got[8].Assertions) != 0 {
		t.Fatalf("SkipBodyAndFakeStrings: skipped=%v assertions=%+v", got[8].Skipped, got[8].Assertions)
	}
}

func TestInspector_MocksAndResolve_IF_041(t *testing.T) {
	var l Lang
	// 1. Precision test: using App.Core; using App.Logger; + new Mock<ILogger>() -> only App.Logger!
	precisionSrc := []byte(`using App.Core;
using App.Logger;
using Moq;
using Xunit;

public class PrecisionTests {
    [Fact]
    public void Log_IF_001() {
        var m = new Mock<ILogger>();
        Assert.NotNull(m.Object);
    }
}
`)
	pg := l.Tests("tests/PrecisionTests.cs", precisionSrc)
	if len(pg) != 1 || !reflect.DeepEqual(pg[0].Mocks, []string{"App.Logger"}) {
		t.Fatalf("precision mocks = %+v, want [App.Logger]", pg)
	}

	// 2. Multi-framework mocks (Moq, NSubstitute, FakeItEasy, alias, qualified, using Mocks) + fallback + Resolve
	root := t.TempDir()
	for rel, xml := range map[string]string{
		"src/App.Store/App.Store.csproj":     `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App.Store</RootNamespace></PropertyGroup></Project>`,
		"src/App.Core/App.Core.csproj":       `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App.Core</RootNamespace></PropertyGroup></Project>`,
		"src/App.Billing/App.Billing.csproj": `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App.Billing</RootNamespace></PropertyGroup></Project>`,
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(xml), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mockSrc := []byte(`using App.Store;
using App.Store.Mocks;
using BillAlias = App.Billing;
using Moq;
using NSubstitute;
using FakeItEasy;
using Xunit;

public class MockTests {
    private readonly Mock<StoreService> _field = new Mock<StoreService>();

    [Fact]
    public void MoqAndQualified_IF_002() {
        var s = new Mock<IStore>();
        var q = new Mock<App.Core.IClock>();
        var a = new Mock<BillAlias.IBiller>();
        Assert.NotNull(s);
    }

    [Fact]
    public void NSubAndFakeItEasy_IF_002() {
        var sub = Substitute.For<IStore, StoreRepository>();
        var fake = A.Fake<App.Billing.InvoiceGateway>();
        Assert.NotNull(sub);
    }
}
`)
	mg := l.Tests("tests/MockTests.cs", mockSrc)
	if len(mg) != 2 {
		t.Fatalf("got %d tests, want 2", len(mg))
	}
	want0 := []string{"App.Billing.IBiller", "App.Core.IClock", "App.Store", "App.Store.Mocks"}
	if !reflect.DeepEqual(mg[0].Mocks, want0) {
		t.Errorf("mg[0].Mocks = %v, want %v", mg[0].Mocks, want0)
	}
	want1 := []string{"App.Billing.InvoiceGateway", "App.Store", "App.Store.Mocks"}
	if !reflect.DeepEqual(mg[1].Mocks, want1) {
		t.Errorf("mg[1].Mocks = %v, want %v", mg[1].Mocks, want1)
	}
	for _, imp := range mg[0].Mocks {
		if _, ok := l.Resolve(root, "tests/MockTests.cs", imp); !ok {
			t.Errorf("Resolve(%q) = false, want true", imp)
		}
	}

	// 3. Fallback: unmatched type with non-framework using -> all non-fw usings; no non-fw using -> stripped namespace
	fb1 := l.Tests("tests/Fb1.cs", []byte("using App.Core;\nusing Moq;\nusing Xunit;\npublic class F { [Fact] public void T() { _ = new Mock<IUnknown>(); } }\n"))
	if len(fb1) != 1 || !reflect.DeepEqual(fb1[0].Mocks, []string{"App.Core"}) {
		t.Fatalf("fb1 mocks = %+v, want [App.Core]", fb1)
	}
	fb2 := l.Tests("tests/Fb2.cs", []byte("using Moq;\nusing Xunit;\nnamespace App.Store.Tests;\npublic class F { [Fact] public void T() { _ = new Mock<IStore>(); } }\n"))
	if len(fb2) != 1 || !reflect.DeepEqual(fb2[0].Mocks, []string{"App.Store"}) {
		t.Fatalf("fb2 mocks = %+v, want [App.Store]", fb2)
	}
	// 4. Regression: parent namespace matches stem even when unrelated using is present, and alias mock namespace is included
	fb3 := l.Tests("tests/Fb3.cs", []byte("using App.Billing;\nusing StoreMocks = App.Store.Mocks;\nusing Moq;\nusing Xunit;\nnamespace App.Store.Tests;\npublic class F { [Fact] public void T() { _ = new Mock<IStore>(); } }\n"))
	if len(fb3) != 1 || !reflect.DeepEqual(fb3[0].Mocks, []string{"App.Store", "App.Store.Mocks"}) {
		t.Fatalf("fb3 mocks = %+v, want [App.Store App.Store.Mocks]", fb3)
	}
	// 5. Regression: global:: attributes, ternary args, NUnit Is.True cond triviality, generic object initializer
	reg := l.Tests("tests/RegTests.cs", []byte(`public class RegTests {
    [global::Xunit.Fact]
    public void GlobalAttr() {
        Assert.Equal(new Dictionary<string, int> { ["a"] = 1 }, new Dictionary<string, int> { ["a"] = 1 });
    }
    [TestCase(true ? 1 : 2)]
    [ExpectedException(typeof(global::System.InvalidOperationException))]
    public void TernaryAndGlobalExc(int n) {
        Assert.That(n == n, Is.True);
    }
}
`))
	if len(reg) != 2 || len(reg[0].Assertions) != 1 || !reg[0].Assertions[0].Trivial ||
		len(reg[1].Assertions) != 2 || reg[1].Assertions[0].Trivial || !reg[1].Assertions[1].Trivial {
		t.Fatalf("reg = %+v", reg)
	}
}
