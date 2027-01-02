package pcs

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	sapiAppID      = "1"
	sapiTpl        = "netdisk"
	sapiSignKey    = "0c2d71b9d3aee3947c59a7480df05e85"
	sapiCertID     = "1"
	sapiSDKVersion = "3"
	sapiClientVer  = "1.7.3.6"
	sapiKeyChars   = "0123456789abcdefghijklmnopqrstuvwxyz"
	sapiUserAgent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
	savedUsersFile = "login-usernames.json"
)

const sapiPublicKeyPEM = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQC68R1GWkkVvvjBOGKHOoyLxdtE
cxBiVOGG8lvXTckB8jNrg4tihQzql+fJbr/X8V9MqQLwzzOyQViYlW+/GhC6u1jr
P6t3Br0Wy8HyThDnvOAWyPFEawgbIywT20F41Iqayled/DQ/JCDWcNA7+xX56rqE
cQd+6baNAiu9o962PwIDAQAB
-----END PUBLIC KEY-----`

const wapDefaultRSAModulusHex = "B3C61EBBA4659C4CE3639287EE871F1F48F7930EA977991C7AFE3CC442FEA49643212E7D570C853F368065CC57A2014666DA8AE7D493FD47D171C0D894EEE3ED7F99F6798B7FFD7B5873227038AD23E3197631A8CB642213B9F27D4901AB0D92BFA27542AE890855396ED92775255C977F5C302F1E7ED4B1E369C12CB6B1822F"

var (
	sapiPubKeyOnce sync.Once
	sapiPubKey     *rsa.PublicKey
	sapiPubKeyErr  error
)

type nativeAuthSession struct {
	id          string
	kind        string // "password" or "sms"
	createdAt   time.Time
	jar         *cookiejar.Jar
	username    string
	password    string
	countryCode string
	vcodeStr    string
	vcodeSign   string

	// Secondary security verification context (mobile / email code)
	verifyToken string
	verifyAuth  string
	verifyURL   string
	loginProxy  string
	verifyU     string
	phone       string
	email       string
}

type sapiOuterResponse struct {
	CryptType int    `json:"crypttype"`
	Errno     any    `json:"errno"`
	UserInfo  string `json:"userinfo"`
}

type sapiDecryptedUserInfo struct {
	LogID       string         `json:"logid"`
	NeedVcode   int            `json:"needvcode"`
	VcodeStr    string         `json:"vcodestr"`
	VcodeSign   string         `json:"vcodesign"`
	ErrMsg      string         `json:"errMsg"`
	BDUSS       string         `json:"bduss"`
	PToken      string         `json:"ptoken"`
	SToken      string         `json:"stoken"`
	UID         any            `json:"uid"`
	Uname       string         `json:"uname"`
	DisplayName string         `json:"displayname"`
	AuthSID     string         `json:"authsid"`
	AuthToken   string         `json:"authtoken"`
	VerifyURL   string         `json:"verifyUrl"`
	SDK         map[string]any `json:"sdk"`
}

func (u *sapiDecryptedUserInfo) sdkString(key string) string {
	if u == nil || u.SDK == nil || key == "" {
		return ""
	}
	if v, ok := u.SDK[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func (u *sapiDecryptedUserInfo) sdkAction() string {
	return u.sdkString("action")
}

func (u *sapiDecryptedUserInfo) sdkMsg() string {
	return u.sdkString("msg")
}

// sdkTargetURL extracts the dynamic verification URL from sdk[sdk["action"]]
// (with fallbacks to sdk["url"], sdk["content"], and verifyUrl), matching the latest Windows client.
func (u *sapiDecryptedUserInfo) sdkTargetURL() string {
	if u == nil {
		return ""
	}
	if act := u.sdkAction(); act != "" && act != "msg" {
		if target := u.sdkString(act); strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			return target
		}
	}
	for _, k := range []string{"url", "content", "authwidget"} {
		if target := u.sdkString(k); strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			return target
		}
	}
	return strings.TrimSpace(u.VerifyURL)
}

type sapiUserInfoPayload struct {
	LoginType int    `json:"login_type"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Key       string `json:"key"`
	Timestamp int64  `json:"timestamp"`
}

func loadSAPIPublicKey() (*rsa.PublicKey, error) {
	sapiPubKeyOnce.Do(func() {
		block, _ := pem.Decode([]byte(sapiPublicKeyPEM))
		if block == nil {
			sapiPubKeyErr = errors.New("无效的 SAPI 公钥配置")
			return
		}
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			sapiPubKeyErr = err
			return
		}
		rk, ok := pub.(*rsa.PublicKey)
		if !ok {
			sapiPubKeyErr = errors.New("SAPI 公钥类型错误")
			return
		}
		sapiPubKey = rk
	})
	return sapiPubKey, sapiPubKeyErr
}

// sapiEncode follows the exact byte escaping rule of official Windows SAPI SDK:
// [0-9A-Za-z-_.~] remain unescaped, ' ' becomes '+', all other bytes become uppercase %XX.
func sapiEncode(val string) string {
	var b strings.Builder
	b.Grow(len(val))
	for i := 0; i < len(val); i++ {
		ch := val[i]
		switch {
		case (ch >= '0' && ch <= '9') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= 'a' && ch <= 'z') ||
			ch == '-' || ch == '_' || ch == '.' || ch == '~':
			b.WriteByte(ch)
		case ch == ' ':
			b.WriteByte('+')
		default:
			fmt.Fprintf(&b, "%%%02X", ch)
		}
	}
	return b.String()
}

// sapiSign sorts parameters by key ascending, encodes each value via sapiEncode,
// appends "&sign_key=<signKey>", computes lowercase MD5 hex, and returns the full form body.
func sapiSign(params map[string]string, signKey string) (body string, sig string) {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign_key" || k == "sig" || k == "sign" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+sapiEncode(params[k]))
	}
	joined := strings.Join(parts, "&")
	sum := md5.Sum([]byte(joined + "&sign_key=" + signKey))
	sig = hex.EncodeToString(sum[:])
	if joined == "" {
		return "sig=" + sig, sig
	}
	return joined + "&sig=" + sig, sig
}

func sapiSignField(params map[string]string, signKey, sigFieldName string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign_key" || k == sigFieldName {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+sapiEncode(params[k]))
	}
	joined := strings.Join(parts, "&")
	sum := md5.Sum([]byte(joined + "&sign_key=" + signKey))
	return joined + "&" + sigFieldName + "=" + hex.EncodeToString(sum[:])
}

func generateSAPIAESKey() (string, error) {
	out := make([]byte, 16)
	maxIdx := big.NewInt(int64(len(sapiKeyChars)))
	for i := range out {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		out[i] = sapiKeyChars[n.Int64()]
	}
	return string(out), nil
}

func newAuthSessionID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func (c *Client) clientDeviceID() string {
	seed := "BaiduPCS-Desktop-Windows-SAPI"
	if host, err := os.Hostname(); err == nil && host != "" {
		seed += ":" + host
	}
	if c != nil && c.store != nil {
		seed += ":" + c.store.Dir()
	}
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:16])
}

// sapiEncryptUserInfo splits plaintext into 64-byte chunks, encrypts each chunk with
// RSA-1024 PKCS#1 v1.5, Base64-encodes each chunk into a JSON string array, and Base64-encodes the JSON array.
func sapiEncryptUserInfo(plaintext []byte) (string, error) {
	pub, err := loadSAPIPublicKey()
	if err != nil {
		return "", err
	}
	chunks := make([]string, 0, (len(plaintext)+63)/64)
	for i := 0; i < len(plaintext); i += 64 {
		end := i + 64
		if end > len(plaintext) {
			end = len(plaintext)
		}
		ct, err := rsa.EncryptPKCS1v15(rand.Reader, pub, plaintext[i:end])
		if err != nil {
			return "", errors.New("加密登录凭据失败")
		}
		chunks = append(chunks, base64.StdEncoding.EncodeToString(ct))
	}
	arrJSON, err := json.Marshal(chunks)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(arrJSON), nil
}

// sapiDecryptUserInfo Base64-decodes b64Cipher and decrypts it via AES-128-CBC with key=aesKey and iv=reverse(aesKey).
func sapiDecryptUserInfo(b64Cipher, aesKey string) ([]byte, error) {
	if len(aesKey) != 16 {
		return nil, errors.New("无效的会话解密密钥")
	}
	if strings.TrimSpace(b64Cipher) == "" {
		return nil, nil
	}
	ct, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64Cipher))
	if err != nil {
		return nil, errors.New("解析登录响应密文失败")
	}
	if len(ct) == 0 || len(ct)%aes.BlockSize != 0 {
		return nil, errors.New("登录响应密文长度无效")
	}
	block, err := aes.NewCipher([]byte(aesKey))
	if err != nil {
		return nil, err
	}
	iv := make([]byte, 16)
	for i := 0; i < 16; i++ {
		iv[i] = aesKey[15-i]
	}
	pt := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(pt, ct)

	// Remove PKCS#7 or trailing NUL padding.
	pad := int(pt[len(pt)-1])
	if pad >= 1 && pad <= aes.BlockSize && pad <= len(pt) {
		validPKCS7 := true
		for i := len(pt) - pad; i < len(pt); i++ {
			if pt[i] != byte(pad) {
				validPKCS7 = false
				break
			}
		}
		if validPKCS7 {
			return pt[:len(pt)-pad], nil
		}
	}
	return bytes.TrimRight(pt, "\x00"), nil
}

func parseAnyInt(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	default:
		return -1
	}
}

func (c *Client) passportURL(path string) string {
	base := strings.TrimRight(c.passportOrigin, "/")
	if base == "" {
		base = "https://passport.baidu.com"
	}
	return base + path
}

func (c *Client) wappassURL(path string) string {
	base := strings.TrimRight(c.wappassOrigin, "/")
	if base == "" {
		base = "https://wappass.baidu.com"
	}
	return base + path
}

func (c *Client) panURL(path string) string {
	base := strings.TrimRight(c.panOrigin, "/")
	if base == "" {
		base = "https://pan.baidu.com"
	}
	return base + path
}

func (c *Client) newAuthHTTPClient(jar *cookiejar.Jar, timeout time.Duration) *http.Client {
	if jar == nil {
		jar, _ = cookiejar.New(nil)
	}
	return &http.Client{
		Jar:       jar,
		Timeout:   timeout,
		Transport: c.authTransport,
	}
}

func (c *Client) getOrCreateAuthSession(sessionID, kind string) *nativeAuthSession {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	if c.authSessions == nil {
		c.authSessions = make(map[string]*nativeAuthSession)
	}
	for k, s := range c.authSessions {
		if time.Since(s.createdAt) > 15*time.Minute {
			delete(c.authSessions, k)
		}
	}
	if sessionID != "" {
		if sess, ok := c.authSessions[sessionID]; ok {
			return sess
		}
	}
	jar, _ := cookiejar.New(nil)
	sess := &nativeAuthSession{
		id:        newAuthSessionID(),
		kind:      kind,
		createdAt: time.Now(),
		jar:       jar,
	}
	c.authSessions[sess.id] = sess
	return sess
}

func (c *Client) getAuthSession(sessionID string) (*nativeAuthSession, bool) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, false
	}
	c.authMu.Lock()
	defer c.authMu.Unlock()
	sess, ok := c.authSessions[sessionID]
	if !ok || time.Since(sess.createdAt) > 15*time.Minute {
		if ok {
			delete(c.authSessions, sessionID)
		}
		return nil, false
	}
	return sess, true
}

func (c *Client) deleteAuthSession(sessionID string) {
	if sessionID == "" {
		return
	}
	c.authMu.Lock()
	delete(c.authSessions, sessionID)
	c.authMu.Unlock()
}

func (c *Client) fetchCaptchaDataURL(hc *http.Client, vcodeStr string) (string, error) {
	if strings.TrimSpace(vcodeStr) == "" {
		return "", errors.New("缺少验证码标识")
	}
	req, err := http.NewRequest(http.MethodGet, c.passportURL("/cgi-bin/genimage?"+url.QueryEscape(vcodeStr)), nil)
	if err != nil {
		return "", errors.New("构造验证码请求失败")
	}
	req.Header.Set("User-Agent", sapiUserAgent)
	req.Header.Set("Referer", "https://passport.baidu.com/")
	resp, err := hc.Do(req)
	if err != nil {
		return "", errors.New("获取图形验证码失败，请检查网络连接")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("图形验证码服务暂不可用，请重试")
	}
	imgBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil || len(imgBytes) == 0 {
		return "", errors.New("读取图形验证码失败，请重试")
	}
	mime := http.DetectContentType(imgBytes)
	if !strings.HasPrefix(mime, "image/") {
		return "", errors.New("图形验证码格式无效，请刷新重试")
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(imgBytes), nil
}

func normalizeCountryCode(raw string) string {
	code := strings.TrimSpace(raw)
	code = strings.TrimPrefix(code, "+")
	if code == "" || code == "86" || code == "0086" {
		return "0086"
	}
	if !strings.HasPrefix(code, "00") {
		code = "00" + code
	}
	return code
}

func formatCountryDisplay(code string) string {
	trimmed := strings.TrimLeft(strings.TrimSpace(code), "0")
	if trimmed == "" {
		return "+86"
	}
	return "+" + trimmed
}

func defaultCountryCodes() []CountryCodeOption {
	return []CountryCodeOption{
		{Code: "0086", Display: "+86", Name: "中国大陆"},
		{Code: "00852", Display: "+852", Name: "中国香港"},
		{Code: "00853", Display: "+853", Name: "中国澳门"},
		{Code: "00886", Display: "+886", Name: "中国台湾"},
		{Code: "001", Display: "+1", Name: "美国/加拿大"},
		{Code: "0044", Display: "+44", Name: "英国"},
		{Code: "0081", Display: "+81", Name: "日本"},
		{Code: "0082", Display: "+82", Name: "韩国"},
		{Code: "0065", Display: "+65", Name: "新加坡"},
		{Code: "0060", Display: "+60", Name: "马来西亚"},
		{Code: "0061", Display: "+61", Name: "澳大利亚"},
		{Code: "0049", Display: "+49", Name: "德国"},
		{Code: "0033", Display: "+33", Name: "法国"},
	}
}

func (c *Client) ListCountryCodes() []CountryCodeOption {
	c.authMu.Lock()
	if len(c.countryCodes) > 0 {
		copied := append([]CountryCodeOption(nil), c.countryCodes...)
		c.authMu.Unlock()
		return copied
	}
	c.authMu.Unlock()

	hc := c.newAuthHTTPClient(nil, 6*time.Second)
	req, err := http.NewRequest(http.MethodGet, c.passportURL("/v3/security/securitygetcountrycode?needcn=1&clientfrom=winsdk&client=windows"), nil)
	if err != nil {
		return defaultCountryCodes()
	}
	req.Header.Set("User-Agent", sapiUserAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return defaultCountryCodes()
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return defaultCountryCodes()
	}
	var parsed struct {
		Errno   int `json:"errno"`
		Country []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"country"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Country) == 0 {
		return defaultCountryCodes()
	}
	list := make([]CountryCodeOption, 0, len(parsed.Country))
	for _, item := range parsed.Country {
		if item.Code == "" || item.Name == "" {
			continue
		}
		list = append(list, CountryCodeOption{
			Code:    item.Code,
			Display: formatCountryDisplay(item.Code),
			Name:    item.Name,
		})
	}
	if len(list) == 0 {
		return defaultCountryCodes()
	}
	c.authMu.Lock()
	c.countryCodes = list
	c.authMu.Unlock()
	return append([]CountryCodeOption(nil), list...)
}

func (c *Client) SavedUsernames() []string {
	if c.store == nil {
		return []string{}
	}
	var list []string
	_ = c.store.ReadJSON(savedUsersFile, &list)
	if list == nil {
		return []string{}
	}
	return list
}

func (c *Client) rememberUsername(username string) {
	username = strings.TrimSpace(username)
	if username == "" || c.store == nil {
		return
	}
	cur := c.SavedUsernames()
	next := make([]string, 0, len(cur)+1)
	next = append(next, username)
	for _, item := range cur {
		if item != "" && !strings.EqualFold(item, username) && len(next) < 8 {
			next = append(next, item)
		}
	}
	_ = c.store.WriteJSON(savedUsersFile, next)
}

func (c *Client) DeleteSavedUsername(username string) []string {
	username = strings.TrimSpace(username)
	if c.store == nil {
		return []string{}
	}
	cur := c.SavedUsernames()
	next := make([]string, 0, len(cur))
	for _, item := range cur {
		if item != "" && item != username {
			next = append(next, item)
		}
	}
	_ = c.store.WriteJSON(savedUsersFile, next)
	return next
}

func sapiErrorMessage(errno int, sdkMsg string, isSMS bool) string {
	msg := strings.TrimSpace(sdkMsg)
	if msg != "" && !isASCIIInternalMsg(msg) {
		return msg
	}
	if isSMS {
		switch errno {
		case 1, 3:
			return "请输入正确的手机号"
		case 4, 130002, 130005, 130025:
			return "短信验证码错误或已过期，请重新获取"
		case 5, 6, 257:
			return "请输入正确的图形验证码"
		case 120016, 120019, 120021, 130003, 500010:
			return "获取验证码过于频繁，请稍后再试"
		}
	}
	switch errno {
	case 1:
		return "账号格式不正确，请检查输入的手机号、邮箱或用户名"
	case 2:
		return "账号不存在，请核对后重试"
	case 3:
		return "手机号格式不正确"
	case 4, 12:
		return "账号或密码错误，请重新输入"
	case 5, 6, 257:
		return "请输入正确的图形验证码"
	case 7:
		return "登录请求校验未通过，请重试"
	case 16, 19:
		return "当前账号存在安全限制，请稍后再试或使用扫码登录"
	case 17, 18, 160103, 160104, 160105, 160110, 160111, 400023, 400101:
		return "当前登录需要安全验证"
	case 110024:
		return "该百度账号尚未激活"
	case 160100:
		return "该手机号关联了多个账号，请使用对应的用户名、邮箱或短信验证码登录"
	case 120016, 120019, 120021, 500010:
		return "登录尝试过于频繁，请稍后再试"
	default:
		if msg != "" {
			return msg
		}
		return fmt.Sprintf("登录未成功（错误码 %d），请重试", errno)
	}
}

func isASCIIInternalMsg(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func isSecondaryVerifyErrno(errno int, info *sapiDecryptedUserInfo) bool {
	switch errno {
	case 17, 18, 160103, 160104, 160105, 160110, 160111, 400023, 400101:
		return true
	}
	if info != nil {
		targetURL := info.sdkTargetURL()
		if strings.Contains(targetURL, "authwidget") {
			return true
		}
		act := strings.ToLower(info.sdkAction())
		if act != "" && act != "msg" && (targetURL != "" || info.AuthToken != "") {
			return true
		}
	}
	return false
}

// normalizePasswordAccountInput normalizes phone numbers prefixed with +86 or an explicit international
// dialing prefix while preserving emails and arbitrary Baidu usernames untouched.
func normalizePasswordAccountInput(raw string) (account string, countryCode string) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.Contains(s, "@") {
		return s, "0086"
	}
	compact := strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "-", "")
	if strings.HasPrefix(compact, "+86") && len(compact) == 14 && isAllDigits(compact[3:]) {
		return compact[3:], "0086"
	}
	if strings.HasPrefix(compact, "0086") && len(compact) == 15 && isAllDigits(compact[4:]) {
		return compact[4:], "0086"
	}
	if strings.HasPrefix(compact, "+") && len(compact) > 4 && isAllDigits(compact[1:]) {
		for _, opt := range defaultCountryCodes() {
			prefix := "+" + strings.TrimLeft(opt.Code, "0")
			if prefix != "+86" && strings.HasPrefix(compact, prefix) && len(compact) > len(prefix)+4 {
				return compact[len(prefix):], opt.Code
			}
		}
	}
	return s, "0086"
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// LoginWithPassword executes the native Windows client SAPI account/password login flow,
// supporting mobile phone, email, and Baidu username via loginmerge=true & login_type=3.
func (c *Client) LoginWithPassword(req PasswordLoginRequest) (*NativeLoginResult, error) {
	rawInput := strings.TrimSpace(req.Username)
	password := req.Password
	if rawInput == "" {
		return nil, errors.New("请输入手机号、邮箱或用户名")
	}
	if password == "" {
		return nil, errors.New("请输入登录密码")
	}
	account, countryCode := normalizePasswordAccountInput(rawInput)
	sess := c.getOrCreateAuthSession(req.SessionID, "password")
	sess.username = account
	sess.password = password
	sess.countryCode = countryCode

	vcodeStr := strings.TrimSpace(req.VcodeStr)
	if vcodeStr == "" {
		vcodeStr = sess.vcodeStr
	}
	verifyCode := strings.TrimSpace(req.VerifyCode)
	return c.executeSAPILogin(sess, false, countryCode, vcodeStr, verifyCode)
}

// SendSMSDynamicPassword requests an SMS dynamic login code via /v2/sapi/getdpass.
func (c *Client) SendSMSDynamicPassword(req SmsSendRequest) (*SmsSendResult, error) {
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("请输入手机号")
	}
	country := normalizeCountryCode(req.CountryCode)
	sess := c.getOrCreateAuthSession(req.SessionID, "sms")
	sess.username = phone
	sess.countryCode = country

	hc := c.newAuthHTTPClient(sess.jar, 15*time.Second)
	params := map[string]string{
		"appid":       sapiAppID,
		"client":      "windows",
		"clientfrom":  "winsdk",
		"lang":        "zh_cn",
		"sdk_version": sapiSDKVersion,
		"svcd":        "1",
		"tpl":         sapiTpl,
		"username":    phone,
	}
	if country != "0086" {
		params["countrycode"] = country
	}
	vcodeStr := strings.TrimSpace(req.VcodeStr)
	if vcodeStr == "" {
		vcodeStr = sess.vcodeStr
	}
	vcodeSign := strings.TrimSpace(req.VcodeSign)
	if vcodeSign == "" {
		vcodeSign = sess.vcodeSign
	}
	verifyCode := strings.TrimSpace(req.VerifyCode)
	if verifyCode != "" && vcodeStr != "" {
		params["vcodestr"] = vcodeStr
		params["verifycode"] = verifyCode
		if vcodeSign != "" {
			params["vcodesign"] = vcodeSign
		}
	}

	formBody, _ := sapiSign(params, sapiSignKey)
	httpReq, err := http.NewRequest(http.MethodPost, c.passportURL("/v2/sapi/getdpass"), strings.NewReader(formBody))
	if err != nil {
		return nil, errors.New("构造短信验证码请求失败")
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("User-Agent", sapiUserAgent)

	resp, err := hc.Do(httpReq)
	if err != nil {
		return nil, errors.New("连接百度认证服务失败，请检查网络")
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, errors.New("读取短信发送结果失败")
	}

	var parsed struct {
		Errno         any     `json:"errno"`
		VcodeStr      *string `json:"vcodestr"`
		VcodeSign     *string `json:"vcodesign"`
		SmsCodeLength int     `json:"smsCodeLength"`
		SDK           struct {
			Action    string  `json:"action"`
			Msg       string  `json:"msg"`
			VcodeStr  *string `json:"vcodestr"`
			VcodeSign *string `json:"vcodesign"`
		} `json:"sdk"`
	}
	if err := json.Unmarshal(rawBody, &parsed); err != nil {
		return nil, errors.New("解析短信验证码服务响应失败")
	}
	errno := parseAnyInt(parsed.Errno)
	nextVcode := ""
	if parsed.VcodeStr != nil && *parsed.VcodeStr != "" {
		nextVcode = *parsed.VcodeStr
	} else if parsed.SDK.VcodeStr != nil && *parsed.SDK.VcodeStr != "" {
		nextVcode = *parsed.SDK.VcodeStr
	}
	nextSign := ""
	if parsed.VcodeSign != nil && *parsed.VcodeSign != "" {
		nextSign = *parsed.VcodeSign
	} else if parsed.SDK.VcodeSign != nil && *parsed.SDK.VcodeSign != "" {
		nextSign = *parsed.SDK.VcodeSign
	}

	if errno == 0 || errno == 110000 {
		sess.vcodeStr = ""
		sess.vcodeSign = ""
		msg := strings.TrimSpace(parsed.SDK.Msg)
		if msg == "" || isASCIIInternalMsg(msg) {
			msg = "验证码已发送，请注意查收短信"
		}
		codeLen := parsed.SmsCodeLength
		if codeLen <= 0 {
			codeLen = 6
		}
		return &SmsSendResult{
			Status:        "sent",
			SessionID:     sess.id,
			Message:       msg,
			SmsCodeLength: codeLen,
		}, nil
	}

	if nextVcode != "" || errno == 6 || errno == 257 || errno == 500001 || errno == 500002 {
		if nextVcode == "" {
			return nil, errors.New("短信服务要求图形验证码，但未返回验证码标识")
		}
		sess.vcodeStr = nextVcode
		sess.vcodeSign = nextSign
		img, imgErr := c.fetchCaptchaDataURL(hc, nextVcode)
		if imgErr != nil {
			return nil, imgErr
		}
		msg := strings.TrimSpace(parsed.SDK.Msg)
		if msg == "" || isASCIIInternalMsg(msg) {
			msg = "请输入图形验证码后继续获取短信"
		}
		return &SmsSendResult{
			Status:       "need_captcha",
			SessionID:    sess.id,
			Message:      msg,
			Errno:        errno,
			CaptchaImage: img,
			VcodeStr:     nextVcode,
			VcodeSign:    nextSign,
		}, nil
	}

	return nil, errors.New(sapiErrorMessage(errno, parsed.SDK.Msg, true))
}

// LoginWithSMSDynamicPassword logs into Baidu Netdisk using phone + SMS dynamic code via /v2/sapi/login (isdpass=1).
func (c *Client) LoginWithSMSDynamicPassword(req SmsLoginRequest) (*NativeLoginResult, error) {
	phone := strings.TrimSpace(req.Phone)
	code := strings.TrimSpace(req.DynamicPass)
	if phone == "" {
		return nil, errors.New("请输入手机号")
	}
	if code == "" {
		return nil, errors.New("请输入短信验证码")
	}
	country := normalizeCountryCode(req.CountryCode)
	sess := c.getOrCreateAuthSession(req.SessionID, "sms")
	sess.username = phone
	sess.password = code
	sess.countryCode = country

	vcodeStr := strings.TrimSpace(req.VcodeStr)
	if vcodeStr == "" {
		vcodeStr = sess.vcodeStr
	}
	return c.executeSAPILogin(sess, true, country, vcodeStr, strings.TrimSpace(req.VerifyCode))
}

func (c *Client) executeSAPILogin(sess *nativeAuthSession, isDynamicPass bool, countryCode, vcodeStr, verifyCode string) (*NativeLoginResult, error) {
	hc := c.newAuthHTTPClient(sess.jar, 18*time.Second)
	aesKey, err := generateSAPIAESKey()
	if err != nil {
		return nil, errors.New("生成安全会话密钥失败")
	}
	// Match the latest Windows client login parameters:
	// - Account/password (mobile / email / username merged login): login_type = 3 with loginmerge=true
	// - SMS dynamic password login: login_type = 6 with isphone=1 & isdpass=1
	loginType := 3
	if isDynamicPass {
		loginType = 6
	}
	ts := time.Now().Unix()
	innerBytes, err := json.Marshal(sapiUserInfoPayload{
		LoginType: loginType,
		Username:  sess.username,
		Password:  sess.password,
		Key:       aesKey,
		Timestamp: ts,
	})
	if err != nil {
		return nil, errors.New("序列化登录请求失败")
	}
	encUserInfo, err := sapiEncryptUserInfo(innerBytes)
	if err != nil {
		return nil, err
	}

	params := map[string]string{
		"appid":       sapiAppID,
		"cert_id":     sapiCertID,
		"client":      "windows",
		"clientfrom":  "winsdk",
		"clientid":    c.clientDeviceID(),
		"clientip":    "127.0.0.1",
		"crypttype":   "6",
		"forget":      "",
		"sdk_version": sapiSDKVersion,
		"subpro":      "netdisk_yunguanjia",
		"supphttps":   "1",
		"timestamp":   strconv.FormatInt(ts, 10),
		"tpl":         sapiTpl,
		"userinfo":    encUserInfo,
		"windowsSdk":  "1",
	}
	if isDynamicPass {
		params["isdpass"] = "1"
		params["isphone"] = "1"
		if countryCode != "" && countryCode != "0086" {
			params["countrycode"] = countryCode
		}
	} else {
		params["isdpass"] = "0"
		params["logictype"] = "0"
		params["relogin"] = "0"
		params["remember"] = "1"
		if countryCode != "" && countryCode != "0086" {
			params["countrycode"] = countryCode
			params["isphone"] = "1"
		} else {
			params["loginmerge"] = "true"
		}
	}
	if verifyCode != "" && vcodeStr != "" {
		params["vcodestr"] = vcodeStr
		params["verifycode"] = verifyCode
		if sess.vcodeSign != "" {
			params["vcodesign"] = sess.vcodeSign
		}
	}

	formBody, _ := sapiSign(params, sapiSignKey)
	loginURL := fmt.Sprintf("%s?tpl=%s&ver=%s", c.passportURL("/v2/sapi/login"), sapiTpl, sapiClientVer)
	httpReq, err := http.NewRequest(http.MethodPost, loginURL, strings.NewReader(formBody))
	if err != nil {
		return nil, errors.New("构造登录请求失败")
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("User-Agent", sapiUserAgent)

	resp, err := hc.Do(httpReq)
	if err != nil {
		return nil, errors.New("连接百度登录服务失败，请检查网络连接")
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, errors.New("读取登录服务响应失败")
	}

	var outer sapiOuterResponse
	if err := json.Unmarshal(respBytes, &outer); err != nil {
		return nil, errors.New("登录服务返回了无法解析的响应")
	}
	errno := parseAnyInt(outer.Errno)

	var info sapiDecryptedUserInfo
	if outer.UserInfo != "" {
		plain, decErr := sapiDecryptUserInfo(outer.UserInfo, aesKey)
		if decErr != nil {
			return nil, decErr
		}
		if len(plain) > 0 {
			_ = json.Unmarshal(plain, &info)
		}
	}

	// 1. Login succeeded directly!
	if errno == 0 && info.BDUSS != "" {
		user, err := c.finalizeNativeSession(hc, sess.jar, info.BDUSS, info.PToken, info.SToken)
		if err != nil {
			return nil, err
		}
		if !isDynamicPass {
			c.rememberUsername(sess.username)
		}
		c.deleteAuthSession(sess.id)
		return &NativeLoginResult{
			Status: "success",
			User:   user,
		}, nil
	}

	// 2. Graphic captcha required or wrong graphic captcha.
	nextVcode := strings.TrimSpace(info.VcodeStr)
	if nextVcode == "" {
		nextVcode = info.sdkString("vcodestr")
	}
	if errno == 6 || errno == 257 || errno == 5 || info.NeedVcode == 1 || nextVcode != "" {
		if nextVcode == "" {
			nextVcode = sess.vcodeStr
		}
		if nextVcode != "" {
			sess.vcodeStr = nextVcode
			sess.vcodeSign = strings.TrimSpace(info.VcodeSign)
			if sess.vcodeSign == "" {
				sess.vcodeSign = info.sdkString("vcodesign")
			}
			img, imgErr := c.fetchCaptchaDataURL(hc, nextVcode)
			if imgErr != nil {
				return nil, imgErr
			}
			msg := sapiErrorMessage(errno, info.sdkMsg(), isDynamicPass)
			return &NativeLoginResult{
				Status:       "need_captcha",
				SessionID:    sess.id,
				Message:      msg,
				Errno:        errno,
				CaptchaImage: img,
				VcodeStr:     nextVcode,
				VcodeSign:    sess.vcodeSign,
			}, nil
		}
	}

	// 3. Secondary security verification (bound phone SMS / email code), completely native without WebView!
	if isSecondaryVerifyErrno(errno, &info) {
		res, verr := c.prepareSecondaryVerification(hc, sess, &info, isDynamicPass)
		if verr == nil && res != nil {
			return res, nil
		}
	}

	return nil, errors.New(sapiErrorMessage(errno, info.sdkMsg(), isDynamicPass))
}

// RefreshLoginCaptcha requests a fresh captcha image for an active login/SMS session.
func (c *Client) RefreshLoginCaptcha(sessionID string) (*CaptchaRefreshResult, error) {
	sess, ok := c.getAuthSession(sessionID)
	if !ok {
		return nil, errors.New("登录会话已过期，请重新提交")
	}
	hc := c.newAuthHTTPClient(sess.jar, 15*time.Second)

	// Re-trigger the corresponding challenge without verifycode so Baidu issues a brand-new vcodestr.
	if sess.kind == "sms" && sess.username != "" {
		res, err := c.SendSMSDynamicPassword(SmsSendRequest{
			SessionID:   sess.id,
			Phone:       sess.username,
			CountryCode: sess.countryCode,
		})
		if err == nil && res.CaptchaImage != "" {
			return &CaptchaRefreshResult{
				SessionID:    sess.id,
				CaptchaImage: res.CaptchaImage,
				VcodeStr:     res.VcodeStr,
				VcodeSign:    res.VcodeSign,
			}, nil
		}
	} else if sess.kind == "password" && sess.username != "" && sess.password != "" {
		cc := sess.countryCode
		if cc == "" {
			cc = "0086"
		}
		res, err := c.executeSAPILogin(sess, false, cc, "", "")
		if err == nil && res.CaptchaImage != "" {
			return &CaptchaRefreshResult{
				SessionID:    sess.id,
				CaptchaImage: res.CaptchaImage,
				VcodeStr:     res.VcodeStr,
				VcodeSign:    res.VcodeSign,
			}, nil
		}
	}

	if sess.vcodeStr == "" {
		return nil, errors.New("当前没有可刷新的验证码，请重新点击登录")
	}
	img, err := c.fetchCaptchaDataURL(hc, sess.vcodeStr)
	if err != nil {
		return nil, err
	}
	return &CaptchaRefreshResult{
		SessionID:    sess.id,
		CaptchaImage: img,
		VcodeStr:     sess.vcodeStr,
		VcodeSign:    sess.vcodeSign,
	}, nil
}

// finalizeNativeSession exchanges SAPI BDUSS + PTOKEN for a valid Netdisk STOKEN and logs in the PCS client.
func (c *Client) finalizeNativeSession(hc *http.Client, jar *cookiejar.Jar, bduss, ptoken, initialStoken string) (*User, error) {
	if strings.TrimSpace(bduss) == "" {
		return nil, errors.New("登录响应缺少有效凭据")
	}
	netdiskStoken := strings.TrimSpace(initialStoken)

	// Step 1: Official SAPI batch stoken exchange (/v3/login/api/auth/ with tpl_list=["netdisk"]).
	if ptoken != "" {
		st, err := c.exchangeSAPIStoken(hc, bduss, ptoken)
		if err == nil && st != "" {
			netdiskStoken = st
		}
	}

	// Seed BDUSS & PTOKEN into the cookie jar across baidu.com & passport.baidu.com.
	seedCookies := []*http.Cookie{
		{Name: "BDUSS", Value: bduss, Domain: ".baidu.com", Path: "/"},
		{Name: "BDUSS_BFESS", Value: bduss, Domain: ".baidu.com", Path: "/"},
	}
	if ptoken != "" {
		seedCookies = append(seedCookies,
			&http.Cookie{Name: "PTOKEN", Value: ptoken, Domain: ".passport.baidu.com", Path: "/"},
			&http.Cookie{Name: "STOKEN", Value: ptoken, Domain: ".passport.baidu.com", Path: "/"},
		)
	}
	for _, rawOrigin := range []string{"https://baidu.com", c.passportURL("/"), c.panURL("/")} {
		if u, err := url.Parse(rawOrigin); err == nil {
			jar.SetCookies(u, seedCookies)
		}
	}

	// Step 2: Follow passport SSO redirect to pan.baidu.com if STOKEN is still empty or to warm pan cookies (BAIDUID/STOKEN).
	ssoURL := fmt.Sprintf("%s?return_type=3&tpl=netdisk&u=%s",
		c.passportURL("/v3/login/api/auth/"),
		url.QueryEscape(c.panURL("/disk/home")))
	if ssoReq, err := http.NewRequest(http.MethodGet, ssoURL, nil); err == nil {
		ssoReq.Header.Set("User-Agent", sapiUserAgent)
		ssoReq.Header.Set("Referer", "https://pan.baidu.com/")
		if ssoResp, err := hc.Do(ssoReq); err == nil {
			_, _ = io.ReadAll(io.LimitReader(ssoResp.Body, 256<<10))
			ssoResp.Body.Close()
		}
	}
	if panReq, err := http.NewRequest(http.MethodGet, c.panURL("/disk/home"), nil); err == nil {
		panReq.Header.Set("User-Agent", sapiUserAgent)
		if panResp, err := hc.Do(panReq); err == nil {
			_, _ = io.ReadAll(io.LimitReader(panResp.Body, 256<<10))
			panResp.Body.Close()
		}
	}

	cookieMap := map[string]string{
		"BDUSS": bduss,
	}
	if ptoken != "" {
		cookieMap["PTOKEN"] = ptoken
	}
	for _, rawOrigin := range []string{"https://baidu.com", c.panURL("/")} {
		if parsed, err := url.Parse(rawOrigin); err == nil {
			for _, ck := range jar.Cookies(parsed) {
				if ck.Name != "" && ck.Value != "" {
					cookieMap[ck.Name] = ck.Value
				}
			}
		}
	}
	if cookieMap["STOKEN"] == "" && netdiskStoken != "" {
		cookieMap["STOKEN"] = netdiskStoken
	}

	keys := make([]string, 0, len(cookieMap))
	for k := range cookieMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+cookieMap[k])
	}
	cookieHeader := strings.Join(pairs, "; ")

	if c.cookieLoginFn != nil {
		return c.cookieLoginFn(cookieHeader)
	}
	return c.LoginWithCookie(cookieHeader)
}

func (c *Client) exchangeSAPIStoken(hc *http.Client, bduss, ptoken string) (string, error) {
	params := map[string]string{
		"appid":       sapiAppID,
		"bduss":       bduss,
		"ptoken":      ptoken,
		"return_type": "1",
		"tpl":         sapiTpl,
		"tpl_list":    `["netdisk"]`,
		"windowsSdk":  "1",
	}
	formBody := sapiSignField(params, sapiSignKey, "sign")
	req, err := http.NewRequest(http.MethodPost, c.passportURL("/v3/login/api/auth/"), strings.NewReader(formBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", sapiUserAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return "", err
	}

	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", err
	}
	if st, ok := raw["stoken"].(string); ok && st != "" {
		return st, nil
	}
	if listMap, ok := raw["stoken_list"].(map[string]any); ok {
		if st, ok := listMap["netdisk"].(string); ok && st != "" {
			return st, nil
		}
	}
	if listArr, ok := raw["stoken_list"].([]any); ok {
		for _, item := range listArr {
			if s, ok := item.(string); ok {
				if after, found := strings.CutPrefix(s, "netdisk#"); found && after != "" {
					return after, nil
				}
			}
		}
	}
	return "", nil
}

// ============================================================================
// Pure-HTTP Secondary Security Verification (Phone SMS / Email Code)
// ============================================================================

var (
	reAuthPhone      = regexp.MustCompile(`(?s)"phone"\s*:\s*"([^"]+)"|<p[^>]*class="[^"]*verify-method-mobile[^"]*"[^>]*>([^<]+)</p>|(\d{3}\*{4}\d{4})`)
	reAuthEmail      = regexp.MustCompile(`(?s)"email"\s*:\s*"([^"]+)"|([a-zA-Z0-9._%+-]{1,4}\*+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,})`)
	reAuthID         = regexp.MustCompile(`"authid"\s*:\s*"([^"]+)"|[?&]authid=([^&"'\s]+)`)
	reAuthToken      = regexp.MustCompile(`"authtoken"\s*:\s*"([^"]+)"|[?&]token=([^&"'\s]+)`)
	reAuthLoginProxy = regexp.MustCompile(`"loginProxy"\s*:\s*"([^"]+)"`)
	reWapTime        = regexp.MustCompile(`"time"\s*:\s*"([^"]+)"`)
	reWapRSA         = regexp.MustCompile(`,rsa:"([0-9A-Fa-f]+)",error:`)
)

func firstNonEmptySubmatch(re *regexp.Regexp, data []byte) string {
	m := re.FindSubmatch(data)
	for i := 1; i < len(m); i++ {
		if len(m[i]) > 0 {
			return strings.TrimSpace(string(m[i]))
		}
	}
	return ""
}

func (c *Client) prepareSecondaryVerification(hc *http.Client, sess *nativeAuthSession, info *sapiDecryptedUserInfo, isDynamicPass bool) (*NativeLoginResult, error) {
	verifyURL := info.sdkTargetURL()
	if verifyURL != "" {
		if err := c.inspectAuthWidget(hc, sess, verifyURL); err == nil && (sess.verifyAuth != "" || sess.verifyToken != "") {
			return &NativeLoginResult{
				Status:    "need_verify",
				SessionID: sess.id,
				Message:   "为保障账号安全，请选择手机或邮箱完成验证",
				Phone:     sess.phone,
				Email:     sess.email,
			}, nil
		}
	}
	if !isDynamicPass && sess.username != "" && sess.password != "" {
		if err := c.handshakeWapVerification(hc, sess); err == nil && (sess.verifyAuth != "" || sess.verifyToken != "") {
			return &NativeLoginResult{
				Status:    "need_verify",
				SessionID: sess.id,
				Message:   "为保障账号安全，请选择手机或邮箱完成验证",
				Phone:     sess.phone,
				Email:     sess.email,
			}, nil
		}
	}
	return nil, errors.New("无法初始化安全验证上下文")
}

func (c *Client) inspectAuthWidget(hc *http.Client, sess *nativeAuthSession, widgetURL string) error {
	req, err := http.NewRequest(http.MethodGet, widgetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", sapiUserAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return err
	}
	sess.verifyURL = widgetURL
	if parsed, err := url.Parse(widgetURL); err == nil {
		q := parsed.Query()
		if v := q.Get("authid"); v != "" {
			sess.verifyAuth = v
		}
		if v := q.Get("token"); v != "" {
			sess.verifyToken = v
		}
		if v := q.Get("authtoken"); v != "" && sess.verifyToken == "" {
			sess.verifyToken = v
		}
		if v := q.Get("u"); v != "" {
			sess.verifyU = v
		}
	}
	if sess.verifyAuth == "" {
		sess.verifyAuth = firstNonEmptySubmatch(reAuthID, body)
	}
	if sess.verifyToken == "" {
		sess.verifyToken = firstNonEmptySubmatch(reAuthToken, body)
	}
	if lp := firstNonEmptySubmatch(reAuthLoginProxy, body); lp != "" {
		sess.loginProxy = strings.ReplaceAll(lp, `\/`, `/`)
	}
	sess.phone = firstNonEmptySubmatch(reAuthPhone, body)
	sess.email = firstNonEmptySubmatch(reAuthEmail, body)
	return nil
}

func encryptWapPassword(modulusHex string, plain []byte) (string, error) {
	n := new(big.Int)
	if _, ok := n.SetString(strings.TrimSpace(modulusHex), 16); !ok {
		return "", errors.New("无效的认证公钥模数")
	}
	pub := &rsa.PublicKey{N: n, E: 65537}
	ct, err := rsa.EncryptPKCS1v15(rand.Reader, pub, plain)
	if err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(ct)), nil
}

func (c *Client) handshakeWapVerification(hc *http.Client, sess *nativeAuthSession) error {
	serverTime := "e362bacbae"
	if r, err := hc.Get(c.wappassURL("/wp/api/security/antireplaytoken")); err == nil {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		r.Body.Close()
		if t := firstNonEmptySubmatch(reWapTime, b); t != "" {
			serverTime = t
		}
	}
	modulus := wapDefaultRSAModulusHex
	if r, err := hc.Get(c.wappassURL("/static/touch/js/login_d9bffc9.js")); err == nil {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 512<<10))
		r.Body.Close()
		if m := firstNonEmptySubmatch(reWapRSA, b); m != "" {
			modulus = m
		}
	}
	encPass, err := encryptWapPassword(modulus, []byte(sess.password+serverTime))
	if err != nil {
		return err
	}
	tsStr := strconv.FormatInt(time.Now().Unix(), 10) + "773_357"
	form := url.Values{
		"username":     {sess.username},
		"password":     {encPass},
		"verifycode":   {""},
		"vcodestr":     {""},
		"isphone":      {"0"},
		"loginmerge":   {"1"},
		"action":       {"login"},
		"uid":          {tsStr},
		"skin":         {"default_v2"},
		"connect":      {"0"},
		"servertime":   {serverTime},
		"logLoginType": {"wap_loginTouch"},
	}
	req, err := http.NewRequest(http.MethodPost, c.wappassURL("/wp/api/login"), strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", c.wappassURL("/"))
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("User-Agent", sapiUserAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return err
	}
	var parsed struct {
		ErrInfo struct {
			No string `json:"no"`
		} `json:"errInfo"`
		Data struct {
			GotoURL string `json:"gotoUrl"`
			Token   string `json:"token"`
			U       string `json:"u"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return err
	}
	if parsed.ErrInfo.No != "400023" && parsed.ErrInfo.No != "400101" {
		return errors.New("未触发验证码验证通道")
	}
	sess.verifyToken = parsed.Data.Token
	sess.verifyU = parsed.Data.U
	if parsed.Data.GotoURL != "" {
		_ = c.inspectAuthWidget(hc, sess, parsed.Data.GotoURL)
	}
	return nil
}

// SendLoginVerifyCode sends a 6-digit security verification code to the user's bound mobile or email.
func (c *Client) SendLoginVerifyCode(sessionID, verifyType string) (*VerifySendResult, error) {
	sess, ok := c.getAuthSession(sessionID)
	if !ok {
		return nil, errors.New("安全验证会话已过期，请重新登录")
	}
	vt := strings.ToLower(strings.TrimSpace(verifyType))
	if vt != "mobile" && vt != "email" {
		return nil, errors.New("请选择手机或邮箱验证方式")
	}
	hc := c.newAuthHTTPClient(sess.jar, 15*time.Second)

	if sess.verifyAuth != "" {
		reqBody := map[string]any{
			"tpl":        "wi",
			"client":     "",
			"clientfrom": "",
			"authid":     sess.verifyAuth,
			"authField":  vt,
			"authType":   "check",
			"action":     "send",
			"authParams": map[string]string{
				"banktype": "",
				"type":     "vcode",
				"secret":   "",
			},
		}
		rawJSON, _ := json.Marshal(reqBody)
		req, err := http.NewRequest(http.MethodPost, c.wappassURL("/v3/api/auth/widget"), bytes.NewReader(rawJSON))
		if err != nil {
			return nil, errors.New("构造安全验证码请求失败")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", sapiUserAgent)
		if sess.verifyURL != "" {
			req.Header.Set("Referer", sess.verifyURL)
		}
		resp, err := hc.Do(req)
		if err != nil {
			return nil, errors.New("发送安全验证码失败，请检查网络")
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		var res struct {
			Send   string `json:"send"`
			Status string `json:"status"`
			Msg    string `json:"msg"`
		}
		_ = json.Unmarshal(body, &res)
		if res.Send == "fail" || strings.Contains(string(body), `"errno":-`) {
			if res.Msg != "" {
				return nil, errors.New(res.Msg)
			}
			return nil, errors.New("发送安全验证码失败，请稍后重试")
		}
		return &VerifySendResult{Status: "sent", Message: "安全验证码已发送，请注意查收"}, nil
	}

	if sess.verifyToken == "" {
		return nil, errors.New("缺少安全验证令牌，请重新登录")
	}
	sendURL := fmt.Sprintf("%s?action=send&tpl=netdisk&type=%s&token=%s&adapter=2",
		c.wappassURL("/passport/authwidget"), url.QueryEscape(vt), url.QueryEscape(sess.verifyToken))
	req, err := http.NewRequest(http.MethodGet, sendURL, nil)
	if err != nil {
		return nil, errors.New("构造安全验证码请求失败")
	}
	req.Header.Set("User-Agent", sapiUserAgent)
	req.Header.Set("Referer", c.wappassURL("/"))
	resp, err := hc.Do(req)
	if err != nil {
		return nil, errors.New("发送安全验证码失败，请检查网络")
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("安全验证码服务暂不可用，请稍后重试")
	}
	return &VerifySendResult{Status: "sent", Message: "安全验证码已发送，请注意查收"}, nil
}

// SubmitLoginVerifyCode verifies the mobile/email security code and completes Netdisk login.
func (c *Client) SubmitLoginVerifyCode(sessionID, verifyType, code string) (*NativeLoginResult, error) {
	sess, ok := c.getAuthSession(sessionID)
	if !ok {
		return nil, errors.New("安全验证会话已过期，请重新登录")
	}
	vt := strings.ToLower(strings.TrimSpace(verifyType))
	if vt != "mobile" && vt != "email" {
		return nil, errors.New("请选择手机或邮箱验证方式")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, errors.New("请输入收到的验证码")
	}
	hc := c.newAuthHTTPClient(sess.jar, 18*time.Second)

	if sess.verifyAuth != "" {
		reqBody := map[string]any{
			"tpl":        "wi",
			"client":     "",
			"clientfrom": "",
			"authid":     sess.verifyAuth,
			"authField":  vt,
			"authType":   "check",
			"action":     "check",
			"authParams": map[string]string{
				"banktype": "",
				"type":     "vcode",
				"vcode":    code,
				"secret":   "",
			},
		}
		rawJSON, _ := json.Marshal(reqBody)
		req, err := http.NewRequest(http.MethodPost, c.wappassURL("/v3/api/auth/widget"), bytes.NewReader(rawJSON))
		if err != nil {
			return nil, errors.New("构造安全验证提交请求失败")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", sapiUserAgent)
		if sess.verifyURL != "" {
			req.Header.Set("Referer", sess.verifyURL)
		}
		resp, err := hc.Do(req)
		if err != nil {
			return nil, errors.New("提交安全验证码失败，请检查网络")
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		resp.Body.Close()

		var checkRes struct {
			Check   string `json:"check"`
			Status  string `json:"status"`
			AuthSID string `json:"authsid"`
			Msg     string `json:"msg"`
		}
		_ = json.Unmarshal(body, &checkRes)
		if checkRes.Check != "success" && checkRes.Status != "authed" {
			if checkRes.Msg != "" {
				return nil, errors.New(checkRes.Msg)
			}
			return nil, errors.New("安全验证码错误或已失效，请重新输入")
		}
		if sess.loginProxy != "" {
			proxyURL := sess.loginProxy
			if checkRes.AuthSID != "" && !strings.Contains(proxyURL, "authsid=") {
				sep := "&"
				if !strings.Contains(proxyURL, "?") {
					sep = "?"
				}
				proxyURL += sep + "authsid=" + url.QueryEscape(checkRes.AuthSID) + "&fromtype=" + url.QueryEscape(vt)
			}
			if preq, err := http.NewRequest(http.MethodGet, proxyURL, nil); err == nil {
				preq.Header.Set("User-Agent", sapiUserAgent)
				if presp, err := hc.Do(preq); err == nil {
					_, _ = io.ReadAll(io.LimitReader(presp.Body, 256<<10))
					presp.Body.Close()
				}
			}
		}
	} else if sess.verifyToken != "" {
		checkURL := fmt.Sprintf("%s?v=%d&vcode=%s&token=%s&u=%s&action=check&type=%s&tpl=netdisk&adapter=2&callback=jsonp1",
			c.wappassURL("/passport/authwidget"),
			time.Now().UnixMilli(),
			url.QueryEscape(code),
			url.QueryEscape(sess.verifyToken),
			url.QueryEscape(sess.verifyU),
			url.QueryEscape(vt),
		)
		req, err := http.NewRequest(http.MethodGet, checkURL, nil)
		if err != nil {
			return nil, errors.New("构造安全验证提交请求失败")
		}
		req.Header.Set("User-Agent", sapiUserAgent)
		req.Header.Set("Referer", c.wappassURL("/"))
		resp, err := hc.Do(req)
		if err != nil {
			return nil, errors.New("提交安全验证码失败，请检查网络")
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		resp.Body.Close()

		trimmed := bytes.TrimSpace(body)
		trimmed = bytes.TrimPrefix(trimmed, []byte("jsonp1("))
		trimmed = bytes.TrimSuffix(trimmed, []byte(")"))
		var checkJSON struct {
			ErrInfo struct {
				No  string `json:"no"`
				Msg string `json:"msg"`
			} `json:"errInfo"`
			Data struct {
				AuthSID string `json:"authsid"`
				BDUSS   string `json:"bduss"`
				PToken  string `json:"ptoken"`
				SToken  string `json:"stoken"`
			} `json:"data"`
		}
		if err := json.Unmarshal(trimmed, &checkJSON); err != nil {
			return nil, errors.New("解析安全验证响应失败")
		}
		if checkJSON.ErrInfo.No != "0" && checkJSON.ErrInfo.No != "110000" {
			if checkJSON.ErrInfo.Msg != "" {
				return nil, errors.New(checkJSON.ErrInfo.Msg)
			}
			return nil, errors.New("安全验证码错误或已过期")
		}
		if sess.verifyU != "" && checkJSON.Data.AuthSID != "" {
			uFinal := sess.verifyU
			sep := "&"
			if !strings.Contains(uFinal, "?") {
				sep = "?"
			}
			uFinal += sep + "authsid=" + url.QueryEscape(checkJSON.Data.AuthSID) + "&fromtype=" + url.QueryEscape(vt)
			if ureq, err := http.NewRequest(http.MethodGet, uFinal, nil); err == nil {
				ureq.Header.Set("User-Agent", sapiUserAgent)
				if uresp, err := hc.Do(ureq); err == nil {
					_, _ = io.ReadAll(io.LimitReader(uresp.Body, 256<<10))
					uresp.Body.Close()
				}
			}
		}
		if checkJSON.Data.BDUSS != "" {
			user, err := c.finalizeNativeSession(hc, sess.jar, checkJSON.Data.BDUSS, checkJSON.Data.PToken, checkJSON.Data.SToken)
			if err != nil {
				return nil, err
			}
			c.rememberUsername(sess.username)
			c.deleteAuthSession(sess.id)
			return &NativeLoginResult{Status: "success", User: user}, nil
		}
	} else {
		return nil, errors.New("缺少安全验证上下文，请重新登录")
	}

	// Extract BDUSS / PTOKEN issued into jar after verification, or retry SAPI login within the trusted session.
	bduss, ptoken := extractJarBDUSSAndPToken(sess.jar, c.passportURL("/"), c.wappassURL("/"))
	if bduss != "" {
		user, err := c.finalizeNativeSession(hc, sess.jar, bduss, ptoken, "")
		if err != nil {
			return nil, err
		}
		c.rememberUsername(sess.username)
		c.deleteAuthSession(sess.id)
		return &NativeLoginResult{Status: "success", User: user}, nil
	}
	if sess.username != "" && sess.password != "" {
		return c.executeSAPILogin(sess, sess.kind == "sms", sess.countryCode, "", "")
	}
	return nil, errors.New("安全验证已完成，但未获取到登录凭据，请重新点击登录")
}

func extractJarBDUSSAndPToken(jar *cookiejar.Jar, origins ...string) (bduss, ptoken string) {
	if jar == nil {
		return "", ""
	}
	all := append([]string{"https://baidu.com"}, origins...)
	for _, rawOrigin := range all {
		u, err := url.Parse(rawOrigin)
		if err != nil {
			continue
		}
		for _, ck := range jar.Cookies(u) {
			switch strings.ToUpper(ck.Name) {
			case "BDUSS":
				if bduss == "" {
					bduss = ck.Value
				}
			case "PTOKEN":
				if ptoken == "" {
					ptoken = ck.Value
				}
			}
		}
	}
	return bduss, ptoken
}
