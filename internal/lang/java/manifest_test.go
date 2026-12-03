package java

import (
	"context"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func dep(name, ver string, line int) spec.Dependency {
	return spec.Dependency{Ecosystem: "maven", Name: name, Version: ver, Line: line}
}

func TestDependencies_IF_046(t *testing.T) {
	pom := `<project>
  <parent><groupId>org.springframework.boot</groupId><artifactId>parent</artifactId></parent>
  <dependencies>
    <dependency>
      <groupId>com.google.guava</groupId>
      <artifactId>guava</artifactId>
      <version>33.0.0-jre</version>
    </dependency>
    <dependency><groupId>junit</groupId><artifactId>junit</artifactId></dependency>
  </dependencies>
</project>
`
	if got := (Lang{}).Dependencies("pom.xml", []byte(pom)); !reflect.DeepEqual(got, []spec.Dependency{dep("com.google.guava:guava", "33.0.0-jre", 6), dep("junit:junit", "", 9)}) {
		t.Fatalf("pom.xml：%+v", got)
	}
	gradle := "plugins { id 'java' }\ndependencies {\n    implementation 'org.slf4j:slf4j-api:2.0.9'\n" +
		"    testImplementation(\"org.junit.jupiter:junit-jupiter:5.10.0\")\n    implementation(platform(\"x:bom:1\"))\n    api(\"a:b\")\n}\n"
	want := []spec.Dependency{dep("org.slf4j:slf4j-api", "2.0.9", 3), dep("org.junit.jupiter:junit-jupiter", "5.10.0", 4), dep("a:b", "", 6)}
	if got := (Lang{}).Dependencies("build.gradle.kts", []byte(gradle)); !reflect.DeepEqual(got, want) {
		t.Fatalf("gradle：%+v", got)
	}
}

func TestLookup_IF_046(t *testing.T) {
	var asked string
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		asked = u
		q, _ := url.Parse(u)
		switch {
		case strings.Contains(q.Query().Get("q"), `a:"guava"`):
			return []byte(`{"response":{"numFound":2,"docs":[{"v":"2.0","timestamp":1700000000000},{"v":"1.0","timestamp":1262304000000}]}}`), true, nil
		case strings.Contains(q.Query().Get("q"), `a:"garbled"`):
			return []byte("<html>"), true, nil
		}
		return []byte(`{"response":{"numFound":0,"docs":[]}}`), true, nil
	}
	ctx := context.Background()
	info, err := Lang{}.Lookup(ctx, fetch, "maven", "com.google.guava:guava")
	if err != nil || !info.Exists || info.FirstPublished.Year() != 2010 {
		t.Fatalf("取最早的时间戳：%+v %v", info, err)
	}
	if !strings.HasPrefix(asked, MavenSearchURL+"?") || !strings.Contains(asked, "core=gav") {
		t.Fatalf("查询地址：%s", asked)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "maven", "x:missing"); err != nil || info.Exists {
		t.Fatalf("没有版本的包：%+v %v", info, err)
	}
	for _, n := range []string{"x:garbled", "noartifact"} {
		if _, err := (Lang{}).Lookup(ctx, fetch, "maven", n); err == nil {
			t.Fatalf("%s 应返回错误", n)
		}
	}
}
