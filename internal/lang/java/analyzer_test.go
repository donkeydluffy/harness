package java

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = Lang{}

func TestImports_IF_035(t *testing.T) {
	src := []byte(`package com.acme.mod2;

import java.util.List;
import com.acme.mod1.A;
import com.acme.mod3.*;
import static com.acme.mod1.A.helper;
// import com.acme.commented.X;
/* import com.acme.blocked.Y; */
String s = "import com.acme.fake.Z;";
import com.acme.kt.Fn as F
`)
	var got []string
	var lines []int
	for _, im := range (Lang{}).Imports(src) {
		got = append(got, im.Path)
		lines = append(lines, im.Line)
	}
	want := []string{"java.util.List", "com.acme.mod1.A", "com.acme.mod3.*", "com.acme.mod1.A.helper", "com.acme.kt.Fn"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("imports %v, want %v", got, want)
	}
	if !reflect.DeepEqual(lines, []int{3, 4, 5, 6, 10}) {
		t.Fatalf("lines %v", lines)
	}
}

func TestResolve_IF_035(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"src/main/java/com/acme/mod1/A.java", "src/main/java/com/acme/mod3/C.java", "src/main/kotlin/com/acme/kt/util.kt", "lib/x/B.java"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(dir, f), []byte("\n"), 0o644)
	}
	from := "src/main/java/com/acme/mod2/B.java"
	for in, want := range map[string]string{
		"com.acme.mod1.A":        "src/main/java/com/acme/mod1",
		"com.acme.mod1.A.Inner":  "src/main/java/com/acme/mod1",
		"com.acme.mod1.A.helper": "src/main/java/com/acme/mod1",
		"com.acme.mod3.*":        "src/main/java/com/acme/mod3",
		"com.acme.kt.fn":         "src/main/kotlin/com/acme/kt",
		"lib.x.B":                "lib/x",
	} {
		if got, ok := (Lang{}).Resolve(dir, from, in); !ok || got != want {
			t.Errorf("Resolve(%q) = %q %v，want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"java.util.List", "com.google.Foo", "com.acme.missing.*", "com.Foo"} {
		if got, ok := (Lang{}).Resolve(dir, from, in); ok {
			t.Errorf("%s 不应解析为仓库内路径：%q", in, got)
		}
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := []byte(`package com.acme;

public class Api {
    // harness:IF-001
    @Override
    public List<String> find(String id,
                             Map<String, Integer> opts)
            throws IOException {
        return List.of();
    }

    // harness:IF-002
    // 说明
    public interface Store extends Base<String> {
        void save(byte[] b);
    }

    // harness:IF-003
    abstract int size();

    // harness:IF-004

    int x = 1;

    // harness:IF-005
    return compute(1);
}
`)
	got := (Lang{}).Anchors("src/main/java/com/acme/Api.java", src)
	f := "src/main/java/com/acme/Api.java"
	want := []spec.Decl{
		{ID: "IF-001", File: f, Line: 4, EntryLine: 9, Signature: "@Override public List<String> find(String id, Map<String, Integer> opts) throws IOException"},
		{ID: "IF-002", File: f, Line: 12, Signature: "public interface Store extends Base<String>"},
		{ID: "IF-003", File: f, Line: 18, Signature: "abstract int size()"},
		{ID: "IF-004", File: f, Line: 21},
		{ID: "IF-005", File: f, Line: 25},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
	kt := []byte(`// harness:IF-006
data class Point(val x: Int, val y: Int)

// harness:IF-007
suspend fun load(id: String): Point =
    Point(1, 2)

// harness:IF-008
fun <T> keep(v: T): T {
    return v
}
`)
	got = (Lang{}).Anchors("a.kt", kt)
	want = []spec.Decl{
		{ID: "IF-006", File: "a.kt", Line: 1, Signature: "data class Point(val x: Int, val y: Int)"},
		{ID: "IF-007", File: "a.kt", Line: 4, Signature: "suspend fun load(id: String): Point"},
		{ID: "IF-008", File: "a.kt", Line: 8, EntryLine: 10, Signature: "fun <T> keep(v: T): T"},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("kotlin anchors 不符")
	}
}

func TestAnchors_DomainEvents_IF_035(t *testing.T) {
	javaSrc := []byte(`package com.acme;

// harness:EVT-01
@JsonIgnoreProperties(ignoreUnknown = true)
public class OrderCreated {
    public String orderId; // 订单号
    public long amount;
}

// harness:EVT-02
public record PaymentSettled(String paymentId, long amount) {
    public PaymentSettled {
        if (amount < 0) { throw new IllegalArgumentException("}"); }
    }
}
`)
	got := (Lang{}).Anchors("src/main/java/com/acme/Events.java", javaSrc)
	want := []spec.Decl{
		{ID: "EVT-01", File: "src/main/java/com/acme/Events.java", Line: 3, Signature: "@JsonIgnoreProperties(ignoreUnknown = true) public class OrderCreated { public String orderId; public long amount; }"},
		{ID: "EVT-02", File: "src/main/java/com/acme/Events.java", Line: 10, Signature: `public record PaymentSettled(String paymentId, long amount) { public PaymentSettled { if (amount < 0) { throw new IllegalArgumentException("}"); } } }`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Java EVT 锚点不符：\n got %+v\nwant %+v", got, want)
	}
	// 仅改注释、空白与头体间注释行，签名保持一致。
	same := (Lang{}).Anchors("Events.java", []byte("// harness:EVT-01\n@JsonIgnoreProperties(ignoreUnknown = true)\npublic class OrderCreated\n// 头与体之间的注释\n{\n  public String orderId; public long amount;\n}\n"))
	if same[0].Signature != want[0].Signature {
		t.Fatalf("仅改注释与空白签名不应变化：\n got %q\nwant %q", same[0].Signature, want[0].Signature)
	}
	diff := (Lang{}).Anchors("Events.java", []byte("// harness:EVT-01\n@JsonIgnoreProperties(ignoreUnknown = true)\npublic class OrderCreated {\n    public String orderId;\n    public BigDecimal amount;\n}\n"))
	if diff[0].Signature == want[0].Signature {
		t.Fatalf("Java 字段类型变更后签名必须变化：%q", diff[0].Signature)
	}

	ktSrc := []byte(`// harness:EVT-03
data class OrderCancelled(
    val orderId: String,
    val reason: String
)

// harness:EVT-04
data class OrderShipped(val orderId: String) {
    val carrier: String = "SF"
}
`)
	ktGot := (Lang{}).Anchors("Events.kt", ktSrc)
	ktWant := []spec.Decl{
		{ID: "EVT-03", File: "Events.kt", Line: 1, Signature: "data class OrderCancelled( val orderId: String, val reason: String )"},
		{ID: "EVT-04", File: "Events.kt", Line: 7, Signature: `data class OrderShipped(val orderId: String) { val carrier: String = "SF" }`},
	}
	if !reflect.DeepEqual(ktGot, ktWant) {
		t.Fatalf("Kotlin EVT 锚点不符：\n got %+v\nwant %+v", ktGot, ktWant)
	}
	sealed := (Lang{}).Anchors("Events.java", []byte("// harness:EVT-05\npublic sealed interface DomainEvent\n    permits OrderCreated {\n    String id();\n}\n"))
	if len(sealed) != 1 || sealed[0].Signature != "public sealed interface DomainEvent permits OrderCreated { String id(); }" {
		t.Fatalf("Java sealed permits 跨行签名不符：%+v", sealed)
	}
}
