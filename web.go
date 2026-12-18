package main
import ("encoding/json";"fmt";"net/http")
func handler() http.Handler{mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/"{http.NotFound(w,r);return}; w.Header().Set("Content-Type","text/html; charset=utf-8"); fmt.Fprint(w,Page)})
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json"); fmt.Fprintf(w,`{"ok":true,"agente":"%s","porta":%d}`,Agent,Port)})
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(Demo())})
 mux.HandleFunc("/api/assess",func(w http.ResponseWriter,r *http.Request){if r.Method!="POST"{http.Error(w,"method",405);return}
  var body struct{Values map[string]float64 `json:"values"`}; var flat map[string]float64
  data:=make([]byte,0); buf:=make([]byte,4096); for{n,err:=r.Body.Read(buf); data=append(data,buf[:n]...); if err!=nil{break}}
  if json.Unmarshal(data,&body)==nil&&body.Values!=nil{flat=body.Values}else if json.Unmarshal(data,&flat)!=nil{w.WriteHeader(400); fmt.Fprint(w,`{"error":"invalid json"}`); return}
  w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(Assess(flat))})
 return mux}
func Serve() error{fmt.Printf("%s http://127.0.0.1:%d\n",Agent,Port); return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d",Port),handler())}
