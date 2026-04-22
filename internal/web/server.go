package web

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"

	"sshman/internal/config"
	"sshman/internal/tunnel"
)

type Server struct {
	store *config.Store
	mgr   *tunnel.Manager
	port  int
}

func NewServer(store *config.Store, mgr *tunnel.Manager) (*Server, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return &Server{store: store, mgr: mgr, port: port}, nil
}

func (s *Server) Port() int { return s.port }

func (s *Server) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tunnels", s.handleTunnels)
	mux.HandleFunc("/api/stop/", s.handleStop)
	mux.HandleFunc("/", s.handleIndex)
	_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", s.port), mux)
}

type tunnelStatus struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Uptime  string `json:"uptime"`
	ErrMsg  string `json:"err_msg,omitempty"`
	Command string `json:"command"`
	Args    string `json:"args"`
}

func (s *Server) handleTunnels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var statuses []tunnelStatus
	for _, e := range s.store.Tunnels {
		te := tunnel.Entry{Name: e.Name, Command: e.Command, Args: e.Args}
		p := s.mgr.GetOrCreate(te)
		statuses = append(statuses, tunnelStatus{
			Name:    e.Name,
			Status:  p.GetStatus().String(),
			Uptime:  p.Uptime(),
			ErrMsg:  p.ErrMsg(),
			Command: e.Command,
			Args:    strings.Join(e.Args, " "),
		})
	}
	_ = json.NewEncoder(w).Encode(statuses)
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/api/stop/")
	p, ok := s.mgr.Get(name)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	_ = p.Stop()
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"ok":true}`)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlPage)
}

const htmlPage = `<!DOCTYPE html>
<html lang="ko">
<head>
<meta charset="utf-8">
<title>SSH Manager</title>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:monospace;background:#1a1b26;color:#c0caf5;padding:24px}
h1{color:#bb9af7;margin-bottom:4px;font-size:1.4rem}
.sub{color:#565f89;font-size:.8rem;margin-bottom:20px}
.stat{color:#7aa2f7;font-size:.9rem;margin-bottom:16px}
table{width:100%;border-collapse:collapse}
th{text-align:left;color:#7aa2f7;padding:8px 12px;border-bottom:2px solid #3b4261;font-size:.85rem}
td{padding:8px 12px;border-bottom:1px solid #2a2c3e;font-size:.85rem;vertical-align:top}
tr:hover td{background:#1f2335}
.running{color:#9ece6a}
.stopped{color:#565f89}
.error{color:#f7768e}
.args{color:#565f89;max-width:380px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.errmsg{color:#f7768e;font-size:.78rem;margin-top:3px}
.btn{background:transparent;border:1px solid currentColor;padding:2px 10px;cursor:pointer;font-family:monospace;font-size:.8rem;border-radius:3px}
.btn-stop{color:#f7768e}.btn-stop:hover{background:#f7768e22}
a{color:#7aa2f7;text-decoration:none}
</style>
</head>
<body>
<h1>SSH Manager</h1>
<div class="sub">자동 새로고침 5초 &nbsp;|&nbsp; <a href="/">지금 새로고침</a></div>
<div class="stat" id="stat">로딩 중...</div>
<table>
<thead><tr><th>이름</th><th>상태</th><th>업타임</th><th>명령</th><th></th></tr></thead>
<tbody id="tbody"></tbody>
</table>
<script>
async function load(){
  const res=await fetch('/api/tunnels');
  const list=await res.json()||[];
  const running=list.filter(function(t){return t.status==='Running';}).length;
  document.getElementById('stat').textContent=running+'/'+list.length+' 터널 실행 중';
  const rows=list.map(function(t){
    const cls=t.status.toLowerCase();
    const icon=cls==='running'?'●':cls==='error'?'✗':'○';
    const stopBtn=cls==='running'?'<button class="btn btn-stop" onclick="stop(\''+esc(t.name)+'\')">중지</button>':'';
    const err=t.err_msg?'<div class="errmsg">'+esc(t.err_msg)+'</div>':'';
    const cmd=esc(t.command+' '+t.args);
    return '<tr>'
      +'<td>'+esc(t.name)+'</td>'
      +'<td><span class="'+cls+'">'+icon+' '+t.status+'</span>'+err+'</td>'
      +'<td>'+esc(t.uptime)+'</td>'
      +'<td class="args" title="'+cmd+'">'+cmd+'</td>'
      +'<td>'+stopBtn+'</td>'
      +'</tr>';
  }).join('');
  document.getElementById('tbody').innerHTML=rows||'<tr><td colspan="5" style="color:#565f89">터널 없음</td></tr>';
}
async function stop(name){
  await fetch('/api/stop/'+encodeURIComponent(name),{method:'POST'});
  await load();
}
function esc(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');}
load();
setInterval(load,5000);
</script>
</body>
</html>`
