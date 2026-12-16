package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed index.html index_en.html
var assets embed.FS

const maxUpload int64 = 20 * 1024 * 1024 * 1024
const cookieName = "ifb_session"

type app struct {
	searchMu          sync.Mutex
	searchCache       *searchSnapshot
	mu                sync.RWMutex
	fsMu              sync.Mutex
	chunkRequests     atomic.Int32
	root, code, cfg   string
	protectedTLSPaths []string
	failures          map[string]attempt
	lanFailures       attempt
	securityEvents    []securityEvent
	sessions          map[string]time.Time
	sessionDetails    map[string]sessionDetail
	requireApproval   bool
	adminCode         string
	codeExpires       time.Time
	port              string
	hostsMu           sync.RWMutex
	hosts             map[string]bool
	active            int
	clipboard         string
	clipboardAt       time.Time
	shares            map[string]share
	history           []transferRecord
	historyError      string
	scheme            string
	recipe            recipeConfig
}
type attempt struct {
	n     int
	until time.Time
}
type entry struct {
	Name     string    `json:"name"`
	Dir      bool      `json:"dir"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func ipOf(r *http.Request) net.IP { h, _, _ := net.SplitHostPort(r.RemoteAddr); return net.ParseIP(h) }
func (a *app) auth(r *http.Request) bool {
	c, e := r.Cookie(cookieName)
	if e != nil {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	expiry, ok := a.sessions[c.Value]
	return ok && time.Now().Before(expiry)
}
func (a *app) guard(w http.ResponseWriter, r *http.Request) bool {
	ip := ipOf(r)
	if ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
		fail(w, 403, "ローカルネットワークのみ利用できます")
		return false
	}
	if !a.hostSnapshot()[strings.ToLower(r.Host)] {
		fail(w, 403, "許可されていないホストです")
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	if strings.HasPrefix(r.URL.Path, "/api/") && (r.Header.Get("Sec-Fetch-Site") == "cross-site" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != requestScheme(r)+"://"+r.Host)) {
		fail(w, 403, "Cross-origin API request denied")
		return false
	}
	if r.Method == http.MethodPost {
		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(2 * time.Hour))
		if r.Header.Get("X-IFB-Request") != "1" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != requestScheme(r)+"://"+r.Host) {
			fail(w, 403, "不正なリクエストです")
			return false
		}
	}
	return true
}
func (a *app) serve(w http.ResponseWriter, r *http.Request) {
	if !a.guard(w, r) {
		return
	}
	if r.URL.Path == "/" && r.Method == "GET" {
		name := "index.html"
		if r.URL.Query().Get("lang") == "en" {
			name = "index_en.html"
		}
		b, _ := assets.ReadFile(name)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
		return
	}
	if r.URL.Path == "/api/login" && r.Method == "POST" {
		a.login(w, r)
		return
	}
	if !a.auth(r) {
		fail(w, 401, "接続コードを入力してください")
		return
	}
	if !a.deviceAllowed(w, r) {
		return
	}
	switch r.URL.Path {
	case "/api/security-audit":
		a.securityAudit(w, r)
		return
	case "/api/localsend-gui":
		a.lsGUI(w, r)
		return
	case "/api/pairing":
		a.pairingAPI(w, r)
		return
	case "/api/sessions":
		a.sessionsAPI(w, r)
		return
	case "/api/logout":
		a.logout(w, r)
		return
	case "/api/diagnostics":
		a.diagnostics(w, r)
		return
	case "/api/commerce":
		a.commerceAPI(w, r)
		return
	case "/api/privacy":
		a.privacyAPI(w, r)
		return
	case "/api/recipe":
		a.recipeAPI(w, r)
		return
	case "/api/erase":
		a.eraseAPI(w, r)
		return
	case "/api/trash":
		a.trashAPI(w, r)
		return
	case "/api/cleanup":
		a.cleanupAPI(w, r)
		return
	case "/api/history":
		a.historyAPI(w, r)
		return
	case "/api/usage":
		a.usageAPI(w, r)
		return
	case "/api/search":
		a.searchAPI(w, r)
		return
	case "/api/local-files":
		a.localFilesAPI(w, r)
		return
	case "/api/storage":
		a.storageAPI(w, r)
		return
	case "/api/shares":
		a.sharesAPI(w, r)
		return
	case "/api/process-info":
		if r.Method == "GET" {
			a.processingInfo(w, r)
			return
		}
	case "/api/process":
		if r.Method == "POST" {
			a.processFiles(w, r)
			return
		}
	case "/api/extract":
		if r.Method == "POST" {
			a.extract(w, r)
			return
		}
	case "/api/convert":
		if r.Method == "POST" {
			a.convertImage(w, r)
			return
		}
	case "/api/clipboard":
		a.clip(w, r)
		return
	case "/api/batch":
		if r.Method == "POST" {
			a.batch(w, r)
			return
		}
	case "/api/zip":
		if r.Method == "POST" {
			a.zipFiles(w, r)
			return
		}
	case "/api/qr":
		if r.Method == "GET" {
			a.pairingQR(w, r)
			return
		}
	case "/api/info":
		if r.Method == "GET" {
			a.info(w, r)
			return
		}
	case "/api/list":
		if r.Method == "GET" {
			a.list(w, r)
			return
		}
	case "/api/archive":
		a.archiveAPI(w, r)
		return
	case "/api/viewer":
		a.viewerAPI(w, r)
		return
	case "/api/thumbnail", "/api/preview":
		if r.Method == "GET" || r.Method == "HEAD" {
			a.media(w, r, r.URL.Path == "/api/thumbnail")
			return
		}
	case "/api/download":
		if r.Method == "GET" || r.Method == "HEAD" {
			a.download(w, r)
			return
		}
	case "/api/resume":
		if r.Method == "POST" {
			a.resumable(w, r)
			return
		}
	case "/api/upload":
		if r.Method == "POST" {
			a.upload(w, r)
			return
		}
	case "/api/mkdir", "/api/rename", "/api/delete":
		if r.Method == "POST" {
			a.mutate(w, r)
			return
		}
	case "/api/root":
		if r.Method == "POST" {
			a.setRoot(w, r)
			return
		}
	}
	fail(w, 404, "操作が見つかりません")
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var x any
	if d.Decode(&x) != io.EOF {
		return errors.New("invalid JSON")
	}
	return nil
}
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "入力が不正です")
		return
	}
	ip := ipOf(r).String()
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for k, v := range a.failures {
		if now.After(v.until) {
			delete(a.failures, k)
		}
	}
	if a.failures == nil {
		a.failures = map[string]attempt{}
	}
	local := ipOf(r).IsLoopback()
	if !now.Before(a.lanFailures.until) {
		a.lanFailures = attempt{}
	}
	f := a.failures[ip]
	if f.n >= 8 || (!local && a.lanFailures.n >= 64) {
		a.auditLocked("login_throttled", ip, "")
		fail(w, 429, "試行回数が多すぎます。5分後に再試行してください")
		return
	}
	pairOK := a.code != "" && subtle.ConstantTimeCompare([]byte(in.Code), []byte(a.code)) == 1 && (a.codeExpires.IsZero() || now.Before(a.codeExpires))
	adminOK := ipOf(r).IsLoopback() && a.adminCode != "" && subtle.ConstantTimeCompare([]byte(in.Code), []byte(a.adminCode)) == 1
	if a.requireApproval && local {
		pairOK = false
	}
	if !pairOK && !adminOK {
		a.auditLocked("login_failed", ip, "")
		if !local {
			if a.lanFailures.n == 0 {
				a.lanFailures.until = now.Add(5 * time.Minute)
			}
			a.lanFailures.n++
		}
		if f.n == 0 {
			f.until = now.Add(5 * time.Minute)
		}
		f.n++
		if _, exists := a.failures[ip]; !exists && len(a.failures) >= 4096 {
			fail(w, 429, "認証試行の上限です")
			return
		}
		a.failures[ip] = f
		fail(w, 401, "接続コードが違うか期限切れです。Windowsで新しいQRを表示してください")
		return
	}
	delete(a.failures, ip)
	if a.sessions == nil {
		a.sessions = make(map[string]time.Time)
	}
	a.pruneSessions(now)
	if a.sessionDetails == nil {
		a.sessionDetails = map[string]sessionDetail{}
	}
	if len(a.sessions) >= 256 {
		if !adminOK {
			fail(w, 429, "セッション上限です。Windowsで不要な接続を解除してください")
			return
		}
		var oldest string
		for k := range a.sessions {
			if oldest == "" || a.sessions[k].Before(a.sessions[oldest]) {
				oldest = k
			}
		}
		delete(a.sessions, oldest)
		delete(a.sessionDetails, oldest)
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		fail(w, 500, "認証失敗")
		return
	}
	session := hex.EncodeToString(secret[:])
	a.sessions[session] = now.Add(8 * time.Hour)
	agent := []rune(r.UserAgent())
	if len(agent) > 200 {
		agent = agent[:200]
	}
	role := ""
	if a.requireApproval {
		role = "local"
		if !ipOf(r).IsLoopback() {
			role = "pending"
		}
	}
	a.auditLocked("login_success", ip, role)
	a.sessionDetails[session] = sessionDetail{IP: ip, Agent: string(agent), Created: now, Role: role}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil, MaxAge: 8 * 60 * 60})
	reply(w, 200, map[string]bool{"ok": true})
}
func validName(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	if strings.EqualFold(s, trashDir) || s == "" || s == "." || s == ".." || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") || strings.HasPrefix(strings.ToLower(s), ".ifb-upload-") || len(s) > 240 {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) || strings.ContainsRune(`<>:"/\|?*`, c) {
			return false
		}
	}
	base := strings.ToUpper(strings.TrimSpace(strings.SplitN(s, ".", 2)[0]))
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || base == "CONIN$" || base == "CONOUT$" {
		return false
	}
	for _, p := range []string{"COM", "LPT"} {
		if strings.HasPrefix(base, p) && strings.Contains("123456789¹²³", strings.TrimPrefix(base, p)) && len([]rune(strings.TrimPrefix(base, p))) == 1 {
			return false
		}
	}
	return true
}
func configOverlap(cfg, root string) bool {
	if cfg == "" {
		return false
	}
	dir := filepath.Dir(cfg)
	if real, e := filepath.EvalSymlinks(dir); e == nil {
		dir = real
	}
	return within(root, dir) || within(dir, root)
}
func (a *app) rootPath() string { a.mu.RLock(); defer a.mu.RUnlock(); return a.root }
func within(root, p string) bool {
	rel, e := filepath.Rel(root, p)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && !filepath.IsAbs(rel)
}
func resolve(root, rel string) (string, error) {
	if insideTransferState(root) {
		return "", errors.New("protected internal storage")
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil || filepath.Clean(real) != filepath.Clean(root) {
		return "", errors.New("保存先が変更されました")
	}
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() {
		return "", errors.New("保存先がありません")
	}
	if rel == "" {
		return root, nil
	}
	parts := strings.Split(rel, "/")
	cur := root
	for _, p := range parts {
		if !validName(p) {
			return "", errors.New("無効なパスです")
		}
		cur = filepath.Join(cur, p)
		st, e := os.Lstat(cur)
		if e != nil {
			return "", e
		}
		if st.Mode()&os.ModeSymlink != 0 || (!st.IsDir() && !st.Mode().IsRegular()) {
			return "", errors.New("リンク・特殊ファイルは利用できません")
		}
		real, e := filepath.EvalSymlinks(cur)
		if e != nil || !within(root, real) || filepath.Clean(real) != filepath.Clean(cur) {
			return "", errors.New("保存先の外にはアクセスできません")
		}
	}
	return cur, nil
}
func (a *app) info(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	local := ipOf(r).IsLoopback()
	root := ""
	if local {
		root = a.root
	}
	urls := a.connectionURLs()
	reply(w, 200, map[string]any{"root": root, "local": local, "urls": urls, "maxUpload": maxUpload})
}
func (a *app) list(w http.ResponseWriter, r *http.Request) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	p, e := resolve(a.rootPath(), r.URL.Query().Get("path"))
	if e != nil {
		fail(w, 404, "フォルダーを開けません")
		return
	}
	ds, e := os.ReadDir(p)
	if e != nil {
		fail(w, 400, "フォルダーを読み込めません")
		return
	}
	items := []entry{}
	for _, d := range ds {
		if !validName(d.Name()) || d.Type()&os.ModeSymlink != 0 {
			continue
		}
		st, e := d.Info()
		if e != nil || (!st.IsDir() && !st.Mode().IsRegular()) {
			continue
		}
		items = append(items, entry{d.Name(), st.IsDir(), st.Size(), st.ModTime()})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Dir != items[j].Dir {
			return items[i].Dir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	reply(w, 200, items)
}
func (a *app) download(w http.ResponseWriter, r *http.Request) {
	a.fsMu.Lock()
	p, e := resolve(a.rootPath(), r.URL.Query().Get("path"))
	if e != nil {
		a.fsMu.Unlock()
		fail(w, 404, "ファイルがありません")
		return
	}
	f, e := openRegularDownload(p)
	a.fsMu.Unlock()
	if e != nil {
		fail(w, 404, "ファイルを開けません")
		return
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		fail(w, 400, "ファイルのみダウンロードできます")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+percent(st.Name()))
	serveVerifiedDownload(w, r, f, st)
}
func percent(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || strings.ContainsRune("-._~", rune(c)) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
func availableName(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 0; i < 10000; i++ {
		n := name
		if i > 0 {
			n = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		if !validName(n) {
			return "", errors.New("ファイル名が長すぎます")
		}
		_, e := os.Lstat(filepath.Join(dir, n))
		if os.IsNotExist(e) {
			return n, nil
		}
		if e != nil {
			return "", e
		}
	}
	return "", errors.New("同名ファイルが多すぎます")
}
func (a *app) upload(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if !validName(name) {
		fail(w, 400, "使用できないファイル名です")
		return
	}
	if r.ContentLength > maxUpload {
		fail(w, 413, "上限は20 GiBです")
		return
	}
	a.fsMu.Lock()
	root := a.rootPath()
	dir, e := resolve(root, r.URL.Query().Get("path"))
	if e != nil {
		a.fsMu.Unlock()
		fail(w, 400, "保存フォルダーがありません")
		return
	}
	f, e := os.CreateTemp(dir, ".ifb-upload-*")
	if e != nil {
		a.fsMu.Unlock()
		fail(w, 500, "保存先に書き込めません")
		return
	}
	a.active++
	a.fsMu.Unlock()
	defer func() { a.fsMu.Lock(); a.active--; a.fsMu.Unlock() }()
	tmp := f.Name()
	defer os.Remove(tmp)
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	n, e := io.Copy(f, r.Body)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		var mx *http.MaxBytesError
		if errors.As(e, &mx) {
			fail(w, 413, "上限は20 GiBです")
		} else {
			fail(w, 500, "転送が中断されたか保存容量が不足しています")
		}
		return
	}
	if r.ContentLength >= 0 && n != r.ContentLength {
		fail(w, 400, "転送が不完全です")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	newName, e := availableName(dir, name)
	if e == nil {
		e = publishFile(tmp, filepath.Join(dir, newName))
	}
	if e != nil {
		fail(w, 500, "ファイルを確定できません")
		return
	}
	reply(w, 200, map[string]any{"name": newName, "size": n, "check": checkFile(filepath.Join(dir, newName), newName)})
}
func (a *app) mutate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "入力が不正です")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中はファイル変更できません")
		return
	}
	root := a.rootPath()
	p, e := resolve(root, in.Path)
	if e != nil {
		fail(w, 404, "対象がありません")
		return
	}
	if r.URL.Path != "/api/delete" && !validName(in.Name) {
		fail(w, 400, "使用できない名前です")
		return
	}
	switch r.URL.Path {
	case "/api/mkdir":
		e = os.Mkdir(filepath.Join(p, in.Name), 0755)
	case "/api/rename":
		if in.Path == "" {
			fail(w, 400, "保存先は変更できません")
			return
		}
		dst := filepath.Join(filepath.Dir(p), in.Name)
		if _, x := os.Lstat(dst); !os.IsNotExist(x) {
			fail(w, 409, "同名のファイルがあります")
			return
		}
		e = journalRename(root, "rename-or-move", p, dst, renameNoReplace, nil)
	case "/api/delete":
		if in.Path == "" {
			fail(w, 400, "保存先は削除できません")
			return
		}
		if st, err := os.Lstat(p); err == nil && st.IsDir() {
			ds, err := os.ReadDir(p)
			if err != nil || len(ds) > 0 {
				fail(w, 409, "空でないフォルダーはデュアルペインから操作してください")
				return
			}
		}
		e = trashPut(root, p)
	}
	if e != nil {
		fail(w, 409, "操作できません。フォルダーが空でない、またはファイルが使用中の可能性があります")
		return
	}
	reply(w, 200, map[string]bool{"ok": true})
}
func prepareRoot(p string) (string, error) {
	if !filepath.IsAbs(p) {
		return "", errors.New("absolute path required")
	}
	if e := os.MkdirAll(p, 0755); e != nil {
		return "", e
	}
	p, e := filepath.EvalSymlinks(p)
	if e != nil {
		return "", e
	}
	p, e = filepath.Abs(p)
	if e != nil {
		return "", e
	}
	if filepath.Dir(p) == p {
		return "", errors.New("drive root not allowed")
	}
	return p, nil
}
func (a *app) setRoot(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "Windows本体からのみ変更できます")
		return
	}
	var in struct {
		Root string `json:"root"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "入力が不正です")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中は保存先を変更できません")
		return
	}
	p, e := prepareRoot(strings.TrimSpace(in.Root))
	if e != nil {
		fail(w, 400, "保存先を作成できません。絶対パスを指定してください")
		return
	}
	if e = a.validateSharedRoot(p); e != nil {
		fail(w, 400, "設定・証明書・内部管理フォルダーは共有できません")
		return
	}
	for _, s := range a.shares {
		if within(s.Root, p) || within(p, s.Root) {
			fail(w, 400, "共有先と重複します")
			return
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cfg != "" {
		if e = os.WriteFile(a.cfg, []byte(p), 0600); e != nil {
			fail(w, 500, "設定を保存できません")
			return
		}
	}
	a.root = p
	reply(w, 200, map[string]string{"root": p})
}
func openBrowser(url string) {
	if runtime.GOOS == "windows" {
		exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
	} else if runtime.GOOS == "darwin" {
		exec.Command("open", url).Start()
	} else {
		exec.Command("xdg-open", url).Start()
	}
}
func main() {
	setupTLS := flag.Bool("setup-https", false, "generate local TLS certificates in configuration directory and exit")
	useTLS := flag.Bool("https", false, "use generated local TLS certificates")
	cert := flag.String("tls-cert", "", "PEM TLS certificate")
	keyFile := flag.String("tls-key", "", "PEM TLS private key")
	port := flag.String("port", "8765", "HTTP port")
	dir := flag.String("dir", "", "transfer directory")
	trayChild := flag.Bool("tray-child", false, "stop gracefully when launcher closes stdin")
	noBrowser := flag.Bool("no-browser", false, "do not open browser")
	recoveryScan := flag.Bool("recovery-scan", false, "read-only report of interrupted copies and operation intents; stop other instances first")
	lsInbox := flag.String("localsend-inbox", "", "opt-in isolated LocalSend receive mode (HTTPS default); absolute inbox path")
	lsPort := flag.Int("localsend-port", 53317, "LocalSend receive TCP port")
	lsTarget := flag.String("localsend-send", "", "explicit LocalSend destination IP:port; positional arguments are files")
	lsSendPIN := flag.String("localsend-pin", "", "optional receiver PIN")
	lsPlain := flag.Bool("localsend-http", false, "explicit insecure HTTP compatibility mode")
	lsFingerprint := flag.String("localsend-fingerprint", "", "trusted peer SHA-256 certificate fingerprint")
	lsScanSeconds := flag.Int("localsend-scan", 0, "discover LocalSend candidates for 1–30 seconds; no automatic trust")
	flag.Parse()
	if *lsScanSeconds != 0 {
		if *lsTarget != "" || *lsInbox != "" || len(flag.Args()) != 0 {
			log.Fatal("scan is a separate mode")
		}
		if *lsScanSeconds < 1 || *lsScanSeconds > 30 {
			log.Fatal("scan duration must be 1–30 seconds")
		}
		peers, err := lsScan(time.Duration(*lsScanSeconds) * time.Second)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("UNVERIFIED candidates; confirm certificate fingerprint independently before sending.")
		for _, p := range peers {
			fmt.Printf("%q %s %s fingerprint=%q\n", p.Info.Alias, p.Address, p.Info.Protocol, p.Info.Fingerprint)
		}
		fmt.Printf("Found %d candidate(s)\n", len(peers))
		return
	}
	if *lsTarget != "" {
		if *lsInbox != "" {
			log.Fatal("select send or receive")
		}
		if err := lsSendMode(*lsTarget, *lsSendPIN, flag.Args(), *lsPlain, *lsFingerprint); err != nil {
			log.Fatal(err)
		}
		return
	}
	if (*cert == "") != (*keyFile == "") {
		log.Fatal("Specify both TLS certificate and key")
	}
	home, e := os.UserHomeDir()
	if e != nil {
		log.Fatal(e)
	}
	cfgDir, e := os.UserConfigDir()
	cfg := ""
	if e == nil {
		cfgDir = filepath.Join(cfgDir, "iPhoneFileBridge")
		if os.MkdirAll(cfgDir, 0700) == nil {
			cfg = filepath.Join(cfgDir, "folder.txt")
		}
	}
	if *lsInbox != "" {
		inbox, err := prepareRoot(*lsInbox)
		if err != nil || configOverlap(cfg, inbox) || insideTransferState(inbox) {
			log.Fatal("Invalid LocalSend inbox")
		}
		if _, err = startLS(inbox, *lsPort, *lsPlain); err != nil {
			log.Fatal(err)
		}
		select {} // separate explicit receive-only mode; stop with Ctrl+C
	}
	if *setupTLS || *useTLS {
		if cfg == "" {
			log.Fatal("Cannot open config directory")
		}
		if *cert != "" || *keyFile != "" {
			log.Fatal("Do not combine generated and custom TLS flags")
		}
		tlsDir := filepath.Join(cfgDir, "tls")
		if *setupTLS {
			if *useTLS {
				log.Fatal("Run -setup-https separately")
			}
			if e := generateTLS(tlsDir, tlsIPs()); e != nil {
				log.Fatal(e)
			}
			fmt.Printf("TLS files: %s\nTrust only root.cer on your own Windows/iPhone; never share server-key.pem. Start with -https.\n", tlsDir)
			return
		}
		*cert = filepath.Join(tlsDir, "server.pem")
		*keyFile = filepath.Join(tlsDir, "server-key.pem")
	}
	root := filepath.Join(home, "Downloads", "iPhoneTransfer")
	if cfg != "" {
		if b, e := os.ReadFile(cfg); e == nil && len(b) > 0 {
			root = string(b)
		}
	}
	if *dir != "" {
		root = *dir
	}
	root, e = prepareRoot(root)
	if e != nil {
		log.Fatal("Cannot open transfer folder: ", e)
	}
	protectedTLSPaths, e := canonicalTLSPaths(*cert, *keyFile)
	if e != nil {
		log.Fatal("Cannot resolve TLS files: ", e)
	}
	if len(protectedTLSPaths) == 2 {
		*cert, *keyFile = protectedTLSPaths[0], protectedTLSPaths[1]
	}
	rootPolicy := &app{cfg: cfg, protectedTLSPaths: protectedTLSPaths}
	if e = rootPolicy.validateSharedRoot(root); e != nil {
		log.Fatal("Unsafe transfer folder: ", e)
	}
	if *recoveryScan {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if e := json.NewEncoder(os.Stdout).Encode(inspectRecovery(ctx, root)); e != nil {
			log.Fatal(e)
		}
		return
	}
	code, e := newPairCode()
	if e != nil {
		log.Fatal(e)
	}
	admin, e := newPairCode()
	if e != nil {
		log.Fatal(e)
	}
	for admin == code {
		admin, e = newPairCode()
		if e != nil {
			log.Fatal(e)
		}
	}
	ln, e := net.Listen("tcp4", ":"+*port)
	if e != nil {
		log.Fatal("Cannot start server (port may be in use): ", e)
	}
	actual := fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)
	hosts, e := discoverHosts(actual)
	if e != nil {
		hosts = lanHosts(actual, nil)
	}
	a := &app{requireApproval: true, root: root, code: code, adminCode: admin, codeExpires: time.Now().Add(pairingLifetime), cfg: cfg, failures: map[string]attempt{}, port: actual, hosts: hosts}
	a.protectedTLSPaths = protectedTLSPaths
	if e = a.loadValidatedShares(); e != nil {
		log.Fatal("Unsafe saved share configuration (server not started): ", e)
	}
	a.loadHistory()
	a.loadRecipe()
	if *cert != "" {
		a.scheme = "https"
	}
	local := a.baseScheme() + "://127.0.0.1:" + actual
	fmt.Printf("iPhone File Bridge\nWindows: %s\nPairing code: %s\nFolder: %s\niPhone URLs (same Wi-Fi):\n", local, a.code, root)
	stopDiscovery := make(chan struct{})
	defer close(stopDiscovery)
	go a.watchHosts(stopDiscovery)
	urls := a.connectionURLs()
	for _, u := range urls {
		fmt.Println("  " + u)
	}
	fmt.Println("Windows-only recovery code (localhost): " + a.adminCode)
	fmt.Println("Pairing code valid for 10 minutes; renew from Windows browser.")
	fmt.Println("Keep this window open. Ctrl+C to stop.")
	if !*noBrowser {
		openBrowser(local + "#" + a.adminCode)
	}
	s := &http.Server{Handler: http.HandlerFunc(a.serve), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	done := make(chan error, 1)
	go func() {
		if *cert != "" {
			s.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
			done <- s.ServeTLS(ln, *cert, *keyFile)
		} else {
			done <- s.Serve(ln)
		}
	}()
	if *trayChild {
		stop := make(chan struct{})
		go func() {
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				if scanner.Text() == "stop" {
					break
				}
			}
			close(stop)
		}()
		select {
		case <-stop:
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if e := s.Shutdown(ctx); e != nil {
				log.Print("Graceful shutdown timed out: ", e)
				s.Close()
			}
			<-done
			return
		case e := <-done:
			if !errors.Is(e, http.ErrServerClosed) {
				log.Fatal(e)
			}
			return
		}
	}
	if e := <-done; !errors.Is(e, http.ErrServerClosed) {
		log.Fatal(e)
	}
}

func requestScheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	return "http"
}
func (a *app) baseScheme() string {
	if a.scheme == "https" {
		return "https"
	}
	return "http"
}
