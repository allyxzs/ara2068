package main
import ("os";"strings";"testing")
func TestPort(t *testing.T){if Port!=20680{t.Fatal(Port)}}
func TestDemoScore(t *testing.T){if Demo().Score!=40.0{t.Fatal(Demo().Score)}}
func TestDemoBand(t *testing.T){if Demo().Band!="mid"{t.Fatal(Demo().Band)}}
func TestClamp(t *testing.T){v:=map[string]float64{}; for _,d:=range Dims{v[d.Key]=99}; if Assess(v).Score>100{t.Fatal("clamp")}}
func TestRiskInversion(t *testing.T){v:=map[string]float64{}; for _,d:=range Dims{v[d.Key]=5}; hi:=Assess(v).Score; for _,d:=range Dims{if d.Risk{v[d.Key]=0}}; if Assess(v).Score<=hi{t.Fatal("risk")}}
func TestDriversRecs(t *testing.T){r:=Demo(); if len(r.Drivers)!=3||len(r.Recommendations)!=3{t.Fatal(r)}}
func TestDemoText(t *testing.T){if !strings.Contains(DemoText(),"fictional"){t.Fatal("demo")}}
func TestGrafico(t *testing.T){if Grafico()!=Grafico()||!strings.Contains(Grafico(),"#e879f9"){t.Fatal("grafico")}}
func TestI18nKeys(t *testing.T){for _,k:=range []string{"subtitle","slogan","inputs","demo","assess","result","score","drivers","actions","note","footer","ready","error","risk","title","dim_behavior","rec_behavior","dim_self_report","rec_self_report","dim_architecture","rec_architecture","dim_learning","rec_learning","dim_embodiment","rec_embodiment","dim_mimicry_risk","rec_mimicry_risk","rec_maintain","band_low","band_mid","band_high"}{if strings.Count(Page,"\""+k+"\":")!=3{t.Fatal(k)}}}
func TestSelectorStorage(t *testing.T){for _,s:=range []string{`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,"localStorage",`||"en"`}{if !strings.Contains(Page,s){t.Fatal(s)}}}
func TestReadmes(t *testing.T){for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,err:=os.ReadFile(f); if err!=nil||!strings.Contains(string(b),"README.pt-BR.md")||!strings.Contains(string(b),"README.es.md"){t.Fatal(f)}}}
