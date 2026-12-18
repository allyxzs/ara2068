package main
import ("bytes";"encoding/json";"net/http";"net/http/httptest";"strings";"testing")
func TestHealth(t *testing.T){rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil))
 if !strings.Contains(rec.Body.String(),`{"ok":true,"agente":"ara2068","porta":20680}`){t.Fatal(rec.Body.String())}}
func TestDemoAPI(t *testing.T){rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/demo",nil)); var r Result; json.Unmarshal(rec.Body.Bytes(),&r); if r.Score!=40.0{t.Fatal(r)}}
func TestAssessAPI(t *testing.T){body,_:=json.Marshal(map[string]any{"values":Demo().Values}); rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("POST","/api/assess",bytes.NewReader(body))); var r Result; json.Unmarshal(rec.Body.Bytes(),&r); if r.Score!=Demo().Score{t.Fatal(r)}}
func TestHome(t *testing.T){rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/",nil)); if rec.Code!=200||!strings.Contains(rec.Body.String(),"Consciousness and Machines Explainer"){t.Fatal(rec.Code)}}
