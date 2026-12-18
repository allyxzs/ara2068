package main
import ("encoding/json";"fmt";"os")
func main(){args:=[]string{}; skip:=false
 for _,x:=range os.Args[1:]{if skip{skip=false;continue}; if x=="--lang"{skip=true;continue}; args=append(args,x)}
 cmd:="demo"; if len(args)>0{cmd=args[0]}
 switch cmd{
 case "--version","version": fmt.Println(Agent+" 1.0.0")
 case "demo": fmt.Println(DemoText())
 case "grafico": if len(args)>1{os.WriteFile(args[1],[]byte(Grafico()),0644)}else{fmt.Print(Grafico())}
 case "serve": if err:=Serve();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 case "assess": data,err:=os.ReadFile(args[1]); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  var body struct{Values map[string]float64 `json:"values"`}; vals:=map[string]float64{}
  if json.Unmarshal(data,&body)==nil&&body.Values!=nil{vals=body.Values}else{json.Unmarshal(data,&vals)}
  out,_:=json.MarshalIndent(Assess(vals),"","  "); fmt.Println(string(out))
 default: fmt.Fprintln(os.Stderr,"Usage: demo | assess <file.json> | grafico [path] | serve | --version"); os.Exit(2)}}
