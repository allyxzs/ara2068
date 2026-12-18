package main
import ("fmt";"math";"sort";"strings")
const Agent="ara2068"; const Port=20680; const Name="Consciousness and Machines Explainer"
const Note="No test here detects consciousness. Philosophy and neuroscience disagree on criteria; treat every claim, including this score, with caution."
var Bands=[]string{"Mimicry explains it so far","Interesting, far from settled","Strong evidence profile"}
type Dim struct{Key,Label string; Weight int; Risk bool; Demo int}
var Dims=[]Dim{{"behavior","Flexible behaviour",2,false,4},
{"self_report","Coherent self-report",2,false,3},
{"architecture","Brain-like architecture",3,false,2},
{"learning","Open-ended learning",2,false,3},
{"embodiment","Embodiment and senses",2,false,1},
{"mimicry_risk","Mimicry risk",3,true,5}}
type Result struct{Agent string `json:"agent"`; Values map[string]float64 `json:"values"`; Score float64 `json:"score"`; Band string `json:"band"`; BandLabel string `json:"bandLabel"`; Drivers []string `json:"drivers"`; Recommendations []string `json:"recommendations"`; Note string `json:"note"`}
func Assess(values map[string]float64) Result{
 vals:=map[string]float64{}; num,den:=0.0,0.0
 for _,d:=range Dims{v,ok:=values[d.Key]; if !ok{v=float64(d.Demo)}; v=math.Max(0,math.Min(5,v)); vals[d.Key]=v; eff:=v; if d.Risk{eff=5-v}; num+=float64(d.Weight)*eff; den+=float64(d.Weight)}
 score:=math.Round(1000*num/(5*den))/10; band,bi:="high",2; if score<40{band,bi="low",0}else if score<70{band,bi="mid",1}
 eff:=func(d Dim)float64{if d.Risk{return 5-vals[d.Key]}; return vals[d.Key]}
 byDriver:=append([]Dim{},Dims...); sort.SliceStable(byDriver,func(i,j int)bool{return float64(byDriver[i].Weight)*eff(byDriver[i])>float64(byDriver[j].Weight)*eff(byDriver[j])})
 byWeak:=append([]Dim{},Dims...); sort.SliceStable(byWeak,func(i,j int)bool{return eff(byWeak[i])<eff(byWeak[j])})
 drivers:=[]string{byDriver[0].Key,byDriver[1].Key,byDriver[2].Key}; recs:=[]string{byWeak[0].Key,byWeak[1].Key,byWeak[2].Key}
 return Result{Agent,vals,score,band,Bands[bi],drivers,recs,Note}}
func Demo() Result{v:=map[string]float64{}; for _,d:=range Dims{v[d.Key]=float64(d.Demo)}; return Assess(v)}
func DemoText() string{r:=Demo(); var b strings.Builder; fmt.Fprintf(&b,"%s %s — demo (fictional, 2026-12-18)\n",Agent,Name)
 for _,d:=range Dims{risk:=""; if d.Risk{risk=" (risk)"}; fmt.Fprintf(&b,"- %s: %d/5%s\n",d.Label,d.Demo,risk)}
 fmt.Fprintf(&b,"Index: %.1f/100 — %s\nNext actions:\n",r.Score,r.BandLabel)
 for _,k:=range r.Recommendations{for _,d:=range Dims{if d.Key==k{if d.Risk{fmt.Fprintf(&b,"- Reduce %s with explicit safeguards and review.\n",strings.ToLower(d.Label))}else{fmt.Fprintf(&b,"- Strengthen %s before relying on this scenario.\n",strings.ToLower(d.Label))}}}}
 fmt.Fprintf(&b,"Note: %s",Note); return b.String()}
