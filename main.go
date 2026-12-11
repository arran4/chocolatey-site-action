package main

import (
 "encoding/json"
 "encoding/xml"
 "flag"
 "fmt"
 "html/template"
 "io/fs"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
)

type Field struct { Label, Value string }
type Package struct { Name, Version, Description, Homepage, Source, Recipe, Directory, ID, Install, Update, Remove string; Fields []Field }
type Site struct { Title, Repository, Ref, BaseURL, Docs, Clone, Kind string; Packages []Package; Package *Package; Root string }
func safeURL(s string) string { u,e:=url.Parse(s); if e==nil && (u.Scheme=="https" || u.Scheme=="http") && u.Host!="" && u.User==nil { return s }; return "" }
func upstream(s string) string { u,e:=url.Parse(s); if e!=nil || u.Host!="github.com" { return "" }; p:=strings.Split(strings.Trim(u.Path,"/"),"/"); if len(p)>=4 && p[2]=="releases" && p[3]=="download" { return "https://github.com/"+p[0]+"/"+p[1] }; return "" }
func add(p *Package, k,v string) { if v!="" { p.Fields=append(p.Fields,Field{k,v}) } }
func slug(s string) string { return strings.ToLower(regexp.MustCompile("[^A-Za-z0-9._+-]").ReplaceAllString(s,"-")) }
func rel(root,p string) string { r,_:=filepath.Rel(root,p); return filepath.ToSlash(r) }
func link(s Site, p string) string { parts:=strings.Split(p,"/"); for i:=range parts { parts[i]=url.PathEscape(parts[i]) }; return s.Repository+"/blob/"+url.PathEscape(s.Ref)+"/"+strings.Join(parts,"/") }
func readmeTitle(root string) string { b,_:=os.ReadFile(filepath.Join(root,"README.md")); for _,l:=range strings.Split(string(b),"\n") { if strings.HasPrefix(l,"# ") { return strings.TrimSpace(l[2:]) } }; return "" }
func walk(root, name string, fn func(string) error) error { return filepath.WalkDir(root,func(p string,d fs.DirEntry,e error) error { if e!=nil{return e}; if d.IsDir() && (d.Name()==".git" || d.Name()==".github" || d.Name()=="node_modules") { return filepath.SkipDir }; if !d.IsDir() && d.Type().IsRegular() && name==d.Name() { return fn(p) }; return nil }) }
func write(path string, data []byte) error { if e:=os.MkdirAll(filepath.Dir(path),0755); e!=nil{return e}; return os.WriteFile(path,data,0644) }
func generate(root,meta,out,templates string,s Site) error {
 if safeURL(s.Repository)=="" || safeURL(s.BaseURL)=="" || s.Ref=="" {return fmt.Errorf("repository, base-url and ref required")}
 s.Repository=strings.TrimRight(s.Repository,"/"); s.BaseURL=strings.TrimRight(s.BaseURL,"/")+"/"
 if s.Title=="" { s.Title=readmeTitle(root); if s.Title=="" { s.Title=s.Kind+" packages" } }
 s.Docs=link(s,"README.md"); s.Clone=s.Repository+".git"
 pkgs,e:=load(root,meta,s); if e!=nil{return e}; sort.Slice(pkgs,func(i,j int)bool{if pkgs[i].Name==pkgs[j].Name{return pkgs[i].Version<pkgs[j].Version};return pkgs[i].Name<pkgs[j].Name})
 ids:=map[string]bool{}; for i:=range pkgs { p:=&pkgs[i]; p.ID=slug(p.Name)+"--"+slug(p.Version); if p.Name==""||p.Version==""||ids[p.ID] {return fmt.Errorf("missing or duplicate package identity %q",p.ID)}; ids[p.ID]=true; p.Recipe=link(s,p.Recipe); p.Homepage=safeURL(p.Homepage);p.Source=safeURL(p.Source) }
 s.Packages=pkgs; s.Root="./"
 t,e:=template.ParseFiles(filepath.Join(templates,"site.html")); if e!=nil{return e}
 render:=func(path string,v Site)error{ if e:=os.MkdirAll(filepath.Dir(path),0755);e!=nil{return e};f,e:=os.Create(path);if e!=nil{return e}; e=t.Execute(f,v); ce:=f.Close();if e!=nil{return e};return ce }
 if e=render(filepath.Join(out,"index.html"),s);e!=nil{return e}
 for i:=range pkgs { v:=s;v.Package=&pkgs[i];v.Root="../../";if e=render(filepath.Join(out,"packages",pkgs[i].ID,"index.html"),v);e!=nil{return e} }
 b,e:=json.MarshalIndent(pkgs,"","  ");if e!=nil{return e};if e=write(filepath.Join(out,"packages.json"),b);e!=nil{return e}
 type Loc struct { URL string `xml:"loc"` }; type Sitemap struct { XMLName xml.Name `xml:"urlset"`; NS string `xml:"xmlns,attr"`; URLs []Loc `xml:"url"` }
 sm:=Sitemap{NS:"http://www.sitemaps.org/schemas/sitemap/0.9",URLs:[]Loc{{s.BaseURL}}};for _,p:=range pkgs{sm.URLs=append(sm.URLs,Loc{s.BaseURL+"packages/"+url.PathEscape(p.ID)+"/"})};b,e=xml.MarshalIndent(sm,"","  ");if e!=nil{return e};if e=write(filepath.Join(out,"sitemap.xml"),append([]byte(xml.Header),b...));e!=nil{return e}
 return write(filepath.Join(out,".nojekyll"),nil)
}
func main(){root:=flag.String("repo",".","recipe checkout");meta:=flag.String("metadata","","native metadata directory");out:=flag.String("output","public","output directory (use an empty directory)");templates:=flag.String("templates",".","template directory");repo:=flag.String("repository","","repository URL");ref:=flag.String("ref","main","recipe commit or ref");base:=flag.String("base-url","","public site URL");title:=flag.String("title","","site title override");flag.Parse();if e:=generate(*root,*meta,*out,*templates,Site{Title:*title,Repository:*repo,Ref:*ref,BaseURL:*base,Kind:kind});e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
