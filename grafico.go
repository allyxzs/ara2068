package main
import ("fmt";"strings")
func Grafico() string{r:=Demo(); var b strings.Builder
 fmt.Fprintf(&b,"<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 860 360\" font-family=\"system-ui,sans-serif\"><rect width=\"860\" height=\"360\" rx=\"24\" fill=\"#070b14\"/><text x=\"30\" y=\"42\" fill=\"#e879f9\" font-size=\"24\" font-weight=\"bold\">%s — demo index %.1f</text>\n",Name,r.Score)
 y:=70; for _,d:=range Dims{eff:=d.Demo; if d.Risk{eff=5-d.Demo}
  fmt.Fprintf(&b,"<text x=\"30\" y=\"%d\" fill=\"#eef2ff\" font-size=\"15\">%s</text><rect x=\"330\" y=\"%d\" width=\"450\" height=\"22\" rx=\"11\" fill=\"#1e293b\"/><rect x=\"330\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"#e879f9\"/><text x=\"795\" y=\"%d\" fill=\"#eef2ff\" font-size=\"15\">%d/5</text>\n",y+16,d.Label,y,y,eff*90,y+16,d.Demo); y+=42}
 b.WriteString("</svg>\n"); return b.String()}
