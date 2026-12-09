package design

import (
	"fmt"
	"testing"
)

func TestScan_IF_055(t *testing.T) {
	cases := []struct {
		ext, src string
		want     []string // 行:类型:字面量[:技术债]
	}{
		{".css", ".a { color: var(--color-primary); padding: var(--spacing-2, 4px); }", nil},
		{".css", ".a {\n  color: #ff0000;\n}", []string{"2:color:#ff0000"}},
		{".css", ".a { background: rgba(0, 0, 0, .5); border: 1px solid red; }", []string{"1:color:rgba(0, 0, 0, .5)", "1:color:red"}},
		{".scss", "$x: #FFF;\n.a { font-size: 14px; margin: 0 -8px; width: 100px; }", []string{"1:color:#FFF", "2:length:14px", "2:length:-8px"}},
		{".css", ".a { margin: 0; color: transparent; fill: currentColor; border-color: inherit; padding: 0px; }", nil},
		{".tsx", `<div className="bg-[#123456] hover:p-[13px] bg-primary p-4" />`, []string{"1:arbitrary:bg-[#123456]", "1:arbitrary:hover:p-[13px]"}},
		{".tsx", `<div style={{ padding: '13px', backgroundColor: 'white' }} />`, []string{"1:length:13px", "1:color:white"}},
		{".jsx", `const s = { padding: 13, margin: 0, borderRadius: 4 };`, []string{"1:length:13", "1:length:4"}},
		{".vue", "<p style=\"color: #abc\"></p> <!-- harness:ignore-ui DEBT-7 -->", []string{"1:color:#abc:DEBT-7"}},
		{".css", ".a { color: #abc; } /* harness:ignore-ui */", []string{"1:color:#abc"}},
		{".html", "<!-- see #123 -->\n<a href=\"#top\">&#123;</a>", nil},
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			var got []string
			for _, f := range Scan(c.ext, []byte(c.src)) {
				s := fmt.Sprintf("%d:%s:%s", f.Line, f.Kind, f.Text)
				if f.Debt != "" {
					s += ":" + f.Debt
				}
				got = append(got, s)
			}
			if fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("Scan(%s, %q)\n got %v\nwant %v", c.ext, c.src, got, c.want)
			}
		})
	}
}

func TestRatio_IF_054(t *testing.T) {
	for _, c := range []struct {
		fg, bg string
		want   float64
	}{{"#000000", "#ffffff", 21}, {"#ffffff", "#ffffff", 1}, {"#777777", "#ffffff", 4.478}} {
		r, err := Ratio(c.fg, c.bg)
		if err != nil || r < c.want-0.001 || r > c.want+0.001 {
			t.Errorf("Ratio(%s, %s) = %v, %v; want %v", c.fg, c.bg, r, err, c.want)
		}
	}
	if _, err := Ratio("#00000080", "#ffffff"); err == nil {
		t.Error("带透明度的颜色应返回错误")
	}
}

func TestCheckContrast_IF_054(t *testing.T) {
	src := `{"c": {"$type": "color", "black": {"$value": "#000"}, "gray": {"$value": "#777777"}, "white": {"$value": "#fff"}},
	"$extensions": {"harness": {"contrast": [
		{"foreground": "{c.black}", "background": "{c.white}"},
		{"foreground": "{c.gray}", "background": "{c.white}"},
		{"foreground": "{c.gray}", "background": "{c.white}", "large": true}]}}}`
	tk, errs := Parse([]byte(src))
	if errs != nil {
		t.Fatal(errs)
	}
	got := CheckContrast(tk)
	if len(got) != 1 || got[0].Pair.Foreground != "c.gray" || got[0].Pair.Large || got[0].Need != 4.5 || got[0].Ratio > 4.48 {
		t.Errorf("CheckContrast = %+v", got)
	}
	_, errs = Parse([]byte(`{"c": {"$type": "color", "a": {"$value": "#00000080"}, "w": {"$value": "#fff"}},
	"$extensions": {"harness": {"contrast": [{"foreground": "{c.a}", "background": "{c.w}"}]}}}`))
	if len(errs) != 1 || errs[0].Path != "$extensions.harness.contrast[0]" {
		t.Errorf("对比度组合中带透明度的颜色应报错：%v", errs)
	}
}

func TestScan_Native_IF_055(t *testing.T) {
	cases := []struct {
		ext, src string
		want     []string
	}{
		// Swift
		{".swift", `Text("hi").foregroundColor(Color(red: 1, green: 0, blue: 0)).padding(12)`, []string{"1:color:Color(red: 1, green: 0, blue: 0)", "1:length:12"}},
		{".swift", `let c = UIColor(red: 1, green: 0, blue: 0, alpha: 1); let d = Color.red`, []string{"1:color:UIColor(red: 1, green: 0, blue: 0, alpha: 1)", "1:color:Color.red"}},
		{".swift", `Text("hi").foregroundColor(Color("ColorPrimary")).padding(DesignTokens.spacingMd).padding(0)`, nil},
		{".swift", `let c = Color(red: 1, green: 0, blue: 0) // harness:ignore-ui DEBT-12`, []string{"1:color:Color(red: 1, green: 0, blue: 0):DEBT-12"}},
		// XAML
		{".xaml", `<Border Background="#FF0000" Foreground="Red" Margin="12" Padding="8,4" />`, []string{"1:color:#FF0000", "1:color:Red", "1:length:12", "1:length:8,4"}},
		{".xaml", `<Border Background="{ThemeResource AccentBrush}" Foreground="{StaticResource TextBrush}" Margin="0" Padding="0,0" BorderBrush="Transparent" />`, nil},
		// C#
		{".cs", `b.Margin = new Thickness(12); b.Color = Color.FromArgb(255, 255, 0, 0); var x = Colors.Red; b.FontSize = 14;`, []string{"1:length:new Thickness(12)", "1:color:Color.FromArgb(255, 255, 0, 0)", "1:color:Colors.Red", "1:length:14"}},
		{".cs", `b.Margin = new Thickness(0); b.Color = Colors.Transparent; b.FontSize = 0;`, nil},
		// Kotlin / Compose
		{".kt", `Box(Modifier.background(Color(0xFF123456)).padding(12.dp)) { Text(fontSize = 14.sp, color = Color.Red) }`, []string{"1:color:Color(0xFF123456)", "1:length:12.dp", "1:length:14.sp", "1:color:Color.Red"}},
		{".kt", `Box(Modifier.background(DesignTokens.LightColors.colorPrimary).padding(DesignTokens.Dimensions.spacingMd).padding(0.dp)) { Text(color = Color.Transparent) }`, nil},
		// 未知扩展名与注释
		{".unknown", `color: #ff0000`, nil},
		{".swift", "// Color(red: 1, green: 0, blue: 0)\n", nil},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%s_%d", c.ext, i), func(t *testing.T) {
			var got []string
			for _, f := range Scan(c.ext, []byte(c.src)) {
				s := fmt.Sprintf("%d:%s:%s", f.Line, f.Kind, f.Text)
				if f.Debt != "" {
					s += ":" + f.Debt
				}
				got = append(got, s)
			}
			if fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("Scan(%s, %q)\n got %v\nwant %v", c.ext, c.src, got, c.want)
			}
		})
	}
	// 确认 StyleExts 包含全部原生扩展名，且重复登记会 panic。
	has := map[string]bool{}
	for _, e := range StyleExts {
		has[e] = true
	}
	for _, want := range []string{".css", ".tsx", ".swift", ".xaml", ".cs", ".kt"} {
		if !has[want] {
			t.Errorf("StyleExts 缺少 %s：%v", want, StyleExts)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("重复登记扩展名应 panic")
		}
	}()
	RegisterScanner(swiftScanner{})
}
