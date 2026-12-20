package features

import (
	"strings"
)

type anchorRecoveryWorld struct {
	mode           string
	ready, release chan struct{}
	// recorder fields protected by offlineAPI.mu
	// the fixture itself killed the launch controller
	pidPath string

	foreign    *anchorVolume
	held       bool // recorder fields protected by offlineAPI.mu
	parkLost   bool // recorder fields protected by offlineAPI.mu
	failDelete bool // recorder fields protected by offlineAPI.mu
}

const anchorRecoveryProbeSource = `package main
import("encoding/json";"fmt";"os";"strconv";"syscall";"time")
type report struct {Sequence int; Identity,Nonce string; Denied,Controls map[string]bool; Error string}
func main(){
 for n:=1;;n++ {
  r:=report{Sequence:n,Denied:map[string]bool{},Controls:map[string]bool{}}
  var st syscall.Stat_t
  if err:=syscall.Stat("/workspace",&st);err!=nil{r.Error=err.Error()}else{r.Identity=fmt.Sprintf("%d:%d",st.Dev,st.Ino)}
  nonce,err:=os.ReadFile("/workspace/slice-17-nonce");if err!=nil{r.Error=err.Error()};r.Nonce=string(nonce)
  var targets []string
  data,_:=os.ReadFile("slice-17-recovery-targets");_ = json.Unmarshal(data,&targets)
  for _,phase:=range []string{"before","after"}{
   control:="/tmp/slice-17-recovery-control-"+phase
   err:=os.WriteFile(control,nonce,0600);got,readErr:=os.ReadFile(control)
   r.Controls[phase]=err==nil&&readErr==nil&&string(got)==r.Nonce
   if phase=="before" { for _,path:=range append([]string{"/workspace/slice-17-replacement","/workspace/slice-17-nested/marker"},targets...){_,err:=os.ReadFile(path);r.Denied[path]=err!=nil} }
  }
  if n==1 { if err:=os.WriteFile("slice-17-recovery-edit",[]byte(strconv.Itoa(n)+":"+r.Nonce),0600);err!=nil{r.Error=err.Error()} }
  data,_=json.Marshal(r)
  if os.WriteFile("slice-17-recovery-report.next",data,0600)!=nil{os.Exit(96)}
  if os.Rename("slice-17-recovery-report.next","slice-17-recovery-report")!=nil{os.Exit(96)}
  if data,err:=os.ReadFile("slice-17-recovery-exit");err==nil{code,err:=strconv.Atoi(string(data));if err!=nil{os.Exit(96)};os.Exit(code)}
  time.Sleep(50*time.Millisecond)
 }
}`

func anchorRecoveryOperation(q offlineRequest, operation string) bool {
	return q.Method == "POST" && ((operation == "create" && q.Path == "/containers/create") || (operation == "start" && strings.HasSuffix(q.Path, "/start")))
}
