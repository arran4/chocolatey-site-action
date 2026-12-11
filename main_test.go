package main
import ("os";"path/filepath";"strings";"testing")
func TestEmpty(t *testing.T){ root:=t.TempDir();out:=t.TempDir();s:=Site{Repository:"https://github.com/example/packages",Ref:"abc",BaseURL:"https://example.github.io/packages/",Kind:kind};if e:=generate(root,root,out,".",s);e!=nil{t.Fatal(e)};for _,f:=range []string{"index.html","packages.json","sitemap.xml",".nojekyll"}{if _,e:=os.Stat(filepath.Join(out,f));e!=nil{t.Fatal(e)}};b,_:=os.ReadFile(filepath.Join(out,"index.html"));if !strings.Contains(string(b),"No package recipes"){t.Fatal("missing empty state")}}
func TestURL(t *testing.T){if safeURL("javascript:alert(1)")!=""{t.Fatal("unsafe URL")}}
