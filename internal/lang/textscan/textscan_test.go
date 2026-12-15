package textscan

import "testing"

func TestBlockSignature(t *testing.T) {
	sx := Syntax{Line: []string{"//"}, Block: [][2]string{{"/*", "*/"}}, Quotes: []string{`"`, `'`}}

	src := []byte("export interface OrderCreated {\n\tid: string; // 编号\n\tnested: { tag: \"a}b\" };\n}\nexport const next = 1;\n")
	sig, end := BlockSignature(sx.Strip(src), sx.Code(src), 0)
	want := `export interface OrderCreated { id: string; nested: { tag: "a}b" }; }`
	if sig != want || end <= 0 || src[end-1] != '}' {
		t.Fatalf("BlockSignature got=(%q, %d), want=%q", sig, end, want)
	}

	semi := []byte("pub struct Pair(pub String, pub i64);\npub struct Other;\n")
	sig2, _ := BlockSignature(sx.Strip(semi), sx.Code(semi), 0)
	if sig2 != "pub struct Pair(pub String, pub i64)" {
		t.Fatalf("分号结尾类型签名不符：%q", sig2)
	}

	gen := []byte("export interface OrderCreated extends DomainEvent<{ source: string }> {\n\torderId: string;\n}\n")
	sig3, _ := BlockSignature(sx.Strip(gen), sx.Code(gen), 0)
	want3 := "export interface OrderCreated extends DomainEvent<{ source: string }> { orderId: string; }"
	if sig3 != want3 {
		t.Fatalf("泛型内联对象签名不符：got=%q want=%q", sig3, want3)
	}
}
