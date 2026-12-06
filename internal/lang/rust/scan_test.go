package rust

import (
	"reflect"
	"strings"
	"testing"
)

func TestComments_IF_003(t *testing.T) {
	src := "//! crate doc\n" +
		"/// doc TODO\n" +
		"fn f<'a>(x: &'a str) -> char { 'x' } // TODO a\n" +
		"/* outer /* inner */ still */ let s = \"// no\";\n" +
		"let r = r#\"/* no \" yes\"#; // after raw\n" +
		"let b = br\"//\"; let c = b'\\''; let q = '\"'; // q\n" +
		"let u = '中'; 'outer: loop {} // label\n" +
		"let m = \"multi\n// still string\"; // end\n"
	type c struct {
		Text string
		Line int
	}
	var got []c
	for _, x := range (Lang{}).Comments([]byte(src)) {
		got = append(got, c{x.Text, x.Line})
	}
	want := []c{
		{"//! crate doc", 1},
		{"/// doc TODO", 2},
		{"// TODO a", 3},
		{"/* outer /* inner */ still */", 4},
		{"// after raw", 5},
		{"// q", 6},
		{"// label", 7},
		{"// end", 9},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Comments:\n got  %v\n want %v", got, want)
	}
}

func TestComments_IF_003_Unclosed(t *testing.T) {
	for _, src := range []string{"/* open /* nested */", "r#\"open", "\"open\\", "'", "x'"} {
		_ = Lang{}.Comments([]byte(src)) // 不越界、不死循环
	}
	if cs := (Lang{}).Comments([]byte("/* a /* b */")); len(cs) != 1 || cs[0].Text != "/* a /* b */" {
		t.Errorf("未闭合的嵌套块注释应延续到文件末尾：%v", cs)
	}
}

func TestCode_IF_003(t *testing.T) {
	src := "let s = \"#[test]\"; // #[test]\nfn a() {}\n"
	got := code([]byte(src))
	if len(got) != len(src) || got != "let s = "+strings.Repeat(" ", 9)+"; "+strings.Repeat(" ", 10)+"\nfn a() {}\n" {
		t.Errorf("code = %q", got)
	}
}
