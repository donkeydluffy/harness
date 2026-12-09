package csharp

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestManifest_IF_046(t *testing.T) {
	l := Lang{}
	if !reflect.DeepEqual(l.Manifests(), []string{"*.csproj", "Directory.Packages.props"}) || !reflect.DeepEqual(l.Ecosystems(), []string{"nuget"}) {
		t.Fatalf("manifests/ecosystems: %v %v", l.Manifests(), l.Ecosystems())
	}
	csproj := `<Project Sdk="Microsoft.NET.Sdk">
  <ItemGroup>
    <!-- <PackageReference Include="Commented.Pkg" Version="1.0.0" /> -->
    <PackageReference Include="Newtonsoft.Json" Version="13.0.3" />
    <PackageReference Include="Serilog">
      <Version>3.1.1</Version>
    </PackageReference>
  </ItemGroup>
</Project>
`
	got := l.Dependencies("src/App/App.csproj", []byte(csproj))
	want := []spec.Dependency{
		{Ecosystem: "nuget", Name: "Newtonsoft.Json", Version: "13.0.3", Line: 4},
		{Ecosystem: "nuget", Name: "Serilog", Version: "3.1.1", Line: 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("csproj Dependencies = %+v, want %+v", got, want)
	}

	props := `<Project>
  <ItemGroup>
    <PackageVersion Include="xunit" Version="2.9.0" />
  </ItemGroup>
</Project>
`
	pgot := l.Dependencies("Directory.Packages.props", []byte(props))
	if len(pgot) != 1 || pgot[0].Name != "xunit" || pgot[0].Version != "2.9.0" || pgot[0].Line != 3 {
		t.Fatalf("props Dependencies = %+v", pgot)
	}
	if got := l.Dependencies("src/A.cs", []byte(csproj)); len(got) != 0 {
		t.Fatalf("non-manifest: %+v", got)
	}
}

func TestLookup_IF_046(t *testing.T) {
	l := Lang{}
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		switch u {
		case NuGetURL + "/newtonsoft.json/index.json":
			return []byte(`{"items":[{"items":[
				{"catalogEntry":{"published":"2020-05-01T00:00:00Z"}},
				{"catalogEntry":{"published":"2011-01-10T12:00:00Z"}}
			]}]}`), true, nil
		case NuGetURL + "/paged.pkg/index.json":
			return []byte(`{"items":[{"@id":"https://api.nuget.org/page/0.json"}]}`), true, nil
		case "https://api.nuget.org/page/0.json":
			return []byte(`{"items":[{"catalogEntry":{"published":"2018-03-04T05:06:07Z"}}]}`), true, nil
		case NuGetURL + "/neterr/index.json":
			return nil, false, errors.New("timeout")
		default:
			return nil, false, nil
		}
	}

	info, err := l.Lookup(context.Background(), fetch, "nuget", "Newtonsoft.Json")
	if err != nil || !info.Exists || !info.FirstPublished.Equal(time.Date(2011, 1, 10, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("inline lookup: %+v %v", info, err)
	}
	info, err = l.Lookup(context.Background(), fetch, "nuget", "Paged.Pkg")
	if err != nil || !info.Exists || !info.FirstPublished.Equal(time.Date(2018, 3, 4, 5, 6, 7, 0, time.UTC)) {
		t.Fatalf("paged lookup: %+v %v", info, err)
	}
	info, err = l.Lookup(context.Background(), fetch, "nuget", "Ghost.Pkg")
	if err != nil || info.Exists {
		t.Fatalf("404 lookup: %+v %v", info, err)
	}
	if _, err := l.Lookup(context.Background(), fetch, "nuget", "neterr"); err == nil {
		t.Fatal("network error should fail")
	}
	if _, err := l.Lookup(context.Background(), fetch, "npm", "x"); err == nil {
		t.Fatal("unsupported ecosystem should fail")
	}
}
