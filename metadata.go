package main
import ("encoding/xml";"fmt";"io/fs";"os";"path/filepath";"regexp";"strings")
const kind="Chocolatey"
type dep struct { ID string `xml:"id,attr"`; Version string `xml:"version,attr"` }
type nuspec struct {
 Metadata struct {
 ID string `xml:"id"`
 Version string `xml:"version"`
 Title string `xml:"title"`
 Authors string `xml:"authors"`
 Description string `xml:"description"`
 Summary string `xml:"summary"`
 ProjectURL string `xml:"projectUrl"`
 PackageSourceURL string `xml:"packageSourceUrl"`
 ProjectSourceURL string `xml:"projectSourceUrl"`
 LicenseURL string `xml:"licenseUrl"`
 License struct { Type string `xml:"type,attr"`; Text string `xml:",chardata"` } `xml:"license"`
 Tags string `xml:"tags"`
 ReleaseNotes string `xml:"releaseNotes"`
 Dependencies []dep `xml:"dependencies>dependency"`
 Groups []struct { Target string `xml:"targetFramework,attr"`; Dependencies []dep `xml:"dependency"` } `xml:"dependencies>group"`
 } `xml:"metadata"`
 Files []struct { Src string `xml:"src,attr"`; Target string `xml:"target,attr"` } `xml:"files>file"`
}
var literals=regexp.MustCompile(`(?im)^\s*\$(url(?:64|32|arm64)?|checksum(?:64|32|arm64)?|checksumtype(?:64|32|arm64)?)\s*=\s*['"]([^'"\r\n]+)['"]`)
func load(root,meta string,s Site)([]Package,error){
 var out []Package
 err:=filepath.WalkDir(root,func(path string,d fs.DirEntry,e error)error{
  if e!=nil{return e};if d.IsDir()&&(d.Name()==".git"||d.Name()==".github"||d.Name()=="node_modules"){return filepath.SkipDir};if d.IsDir()||!d.Type().IsRegular()||!strings.EqualFold(filepath.Ext(path),".nuspec"){return nil}
  b,e:=os.ReadFile(path);if e!=nil{return e};var n nuspec;if e=xml.Unmarshal(b,&n);e!=nil{return fmt.Errorf("%s: %w",path,e)};m:=n.Metadata;dir:=rel(root,filepath.Dir(path))
  p:=Package{Name:m.ID,Version:m.Version,Description:m.Description,Homepage:m.ProjectURL,Source:m.ProjectSourceURL,Recipe:rel(root,path),Directory:dir}
  if p.Description==""{p.Description=m.Summary}
  p.Install="git clone "+s.Clone+"\ncd "+filepath.Base(s.Repository)+"/"+dir+"\n# Review the nuspec and tools scripts in elevated PowerShell.\nchoco pack "+filepath.Base(path)+"\nchoco install "+p.Name+" --source . --yes"
  p.Update="git pull --ff-only\nchoco pack "+filepath.Base(path)+"\nchoco upgrade "+p.Name+" --source . --yes";p.Remove="choco uninstall "+p.Name
  for _,f:=range []Field{{"Title",m.Title},{"Authors",m.Authors},{"License",m.License.Text},{"License URL",m.LicenseURL},{"Package source URL",m.PackageSourceURL},{"Tags",m.Tags},{"Release notes",m.ReleaseNotes}}{add(&p,f.Label,f.Value)}
  for _,d:=range m.Dependencies{add(&p,"Dependency",strings.TrimSpace(d.ID+" "+d.Version))};for _,g:=range m.Groups{for _,d:=range g.Dependencies{add(&p,"Dependency ("+g.Target+")",strings.TrimSpace(d.ID+" "+d.Version))}}
  for _,f:=range n.Files{add(&p,"Declared package files",f.Src+" → "+f.Target)}
  script:=filepath.Join(filepath.Dir(path),"tools","chocolateyInstall.ps1");if b,e:=os.ReadFile(script);e==nil {for _,m:=range literals.FindAllStringSubmatch(string(b),-1){if strings.Contains(m[2],"$"){continue};add(&p,"Script literal $"+m[1],m[2]);if p.Source==""&&strings.HasPrefix(strings.ToLower(m[1]),"url"){p.Source=upstream(m[2])}}}else if !os.IsNotExist(e){return e}
  out=append(out,p);return nil
 });return out,err
}
