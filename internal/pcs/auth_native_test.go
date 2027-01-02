package pcs

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BBplux/BaiduPCS-Desktop/internal/store"
)

func encryptMockSAPIResponse(t *testing.T, aesKey string, payload any) string {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	pad := aes.BlockSize - (len(raw) % aes.BlockSize)
	padded := append(raw, bytes.Repeat([]byte{byte(pad)}, pad)...)
	block, err := aes.NewCipher([]byte(aesKey))
	if err != nil {
		t.Fatal(err)
	}
	iv := make([]byte, 16)
	for i := 0; i < 16; i++ {
		iv[i] = aesKey[15-i]
	}
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)
	return base64.StdEncoding.EncodeToString(ct)
}

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 37, G: 138, B: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSAPISignMatchesOfficialVectors(t *testing.T) {
	// Vector 1: SMS dynamic password request (/v2/sapi/getdpass)
	smsParams := map[string]string{
		"appid":       "1",
		"client":      "windows",
		"clientfrom":  "winsdk",
		"lang":        "zh_cn",
		"sdk_version": "3",
		"svcd":        "1",
		"tpl":         "netdisk",
		"username":    "13800138000",
	}
	_, sig := sapiSign(smsParams, sapiSignKey)
	if sig != "05ff514a125560189ac2c91c771fdefc" {
		t.Fatalf("unexpected sms sig: got %s", sig)
	}

	// Vector 2: Account password login (/v2/sapi/login)
	loginParams := map[string]string{
		"appid":       "1",
		"cert_id":     "1",
		"client":      "windows",
		"clientfrom":  "winsdk",
		"clientid":    "eb6cbfa429deeaeed014f6565bb94123",
		"clientip":    "127.0.0.1",
		"crypttype":   "6",
		"forget":      "",
		"sdk_version": "3",
		"supphttps":   "1",
		"timestamp":   "1798811062",
		"tpl":         "netdisk",
		"userinfo":    "WyJCRFpUODRlS2t5RkdSZEpETFhENE5TSVRKWmp1SFcrMG5CMnYzVVlFSXphczd2MkxFU05MQ3hPeWNYeXdSUHRJT2VpTEtFSy9Ca0ZsbFFhYlJVZXVCMkdEeGh1TnAyQzh2RS9ieHRtWUwwRHNDbGNWeGpBRE8vWHNLMnRTK2tDYkhZdHcraXNlNWlVSU9HMkZ0ejZJcnNOZlB0MVh6bUlMV3JBQjU5QTZiUTg9IiwiZWZydjZjNGc4cXNrSHRRVWRVZDNxRzRFRTRVaDcyRmxyTUg4b1ZqbTJ6dEUvc1lUS2NqRVE5cFNQOFBZSjc4WXFFOVUxTTdFWEh6MFN4bUNFMks2U2dvdDJHSFJvbVc2dnF6QnFrdDl2ZnA0QWpORWYzZXppc2cxNnU0ekcvMEFvMnhpL1ZiT1VrZHE5eGZNNVZqbDJ3YkNCOHNVaU5LOU5NSmdtS0UyR3BBPSJd",
		"windowsSdk":  "1",
	}
	_, loginSig := sapiSign(loginParams, sapiSignKey)
	if loginSig != "3c8ff63337c2f63b7ec9d2c15090135e" {
		t.Fatalf("unexpected login sig: got %s", loginSig)
	}
}

func TestSAPIEncryptAndAESDecryptRoundtrip(t *testing.T) {
	key, err := generateSAPIAESKey()
	if err != nil || len(key) != 16 {
		t.Fatalf("invalid generated key: %q, err=%v", key, err)
	}
	encUserInfo, err := sapiEncryptUserInfo([]byte(`{"login_type":1,"username":"tester","password":"secret","key":"` + key + `","timestamp":1700000000}`))
	if err != nil || encUserInfo == "" {
		t.Fatalf("sapiEncryptUserInfo failed: %v", err)
	}
	decodedJSON, err := base64.StdEncoding.DecodeString(encUserInfo)
	if err != nil {
		t.Fatalf("outer base64 invalid: %v", err)
	}
	var chunks []string
	if err := json.Unmarshal(decodedJSON, &chunks); err != nil || len(chunks) != 2 {
		t.Fatalf("expected 2 RSA chunks, got %d (%v)", len(chunks), err)
	}

	cipherText := encryptMockSAPIResponse(t, key, map[string]any{
		"bduss":     "MOCK_BDUSS",
		"ptoken":    "MOCK_PTOKEN",
		"needvcode": 0,
	})
	plain, err := sapiDecryptUserInfo(cipherText, key)
	if err != nil {
		t.Fatalf("sapiDecryptUserInfo failed: %v", err)
	}
	if !strings.Contains(string(plain), `"MOCK_BDUSS"`) {
		t.Fatalf("unexpected decrypted text: %s", string(plain))
	}
}

func TestNativePasswordCaptchaAndSMSFlows(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pngBytes := makeTinyPNG(t)
	const fixedTestKey = "a1b2c3d4e5f60718"
	var loginCalls atomic.Int32
	var receivedCookie string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/genimage":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		case "/v2/sapi/getdpass":
			_ = r.ParseForm()
			if r.Form.Get("verifycode") == "" {
				vcode := "sms_vcode_001"
				vsign := "sms_sign_001"
				_ = json.NewEncoder(w).Encode(map[string]any{
					"errno":     6,
					"vcodestr":  vcode,
					"vcodesign": vsign,
					"sdk":       map[string]any{"action": "msg", "msg": "请输入图形验证码"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errno":         0,
				"smsCodeLength": 6,
				"sdk":           map[string]any{"action": "msg", "msg": "动态密码已发送"},
			})
		case "/v2/sapi/login":
			_ = r.ParseForm()
			// Since client generates a random AES key wrapped with RSA, return plaintext/unencrypted or
			// test captcha branch via outer errno=6 when verifycode is missing!
			callIdx := loginCalls.Add(1)
			if callIdx == 1 && r.Form.Get("verifycode") == "" {
				// Return unencrypted outer errno=6; session without vcodestr falls back to error unless vcodestr provided,
				// so let's verify signature on incoming form first!
				gotSig := r.PostForm.Get("sig")
				formMap := map[string]string{}
				for k, vals := range r.PostForm {
					if len(vals) > 0 && k != "sig" {
						formMap[k] = vals[0]
					}
				}
				_, wantSig := sapiSign(formMap, sapiSignKey)
				if gotSig != wantSig {
					t.Errorf("server sig mismatch: got %s, want %s", gotSig, wantSig)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{
					"crypttype": 6,
					"errno":     4,
					"userinfo":  "",
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"crypttype": 6,
				"errno":     0,
				"userinfo":  "",
			})
		case "/v3/login/api/auth/":
			if r.Method == http.MethodPost {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"errno":       0,
					"stoken_list": map[string]string{"netdisk": "NETDISK_STOKEN_OK"},
				})
				return
			}
			w.WriteHeader(http.StatusOK)
		case "/disk/home":
			http.SetCookie(w, &http.Cookie{Name: "BAIDUID", Value: "BID123", Path: "/"})
			w.WriteHeader(http.StatusOK)
		case "/v3/security/securitygetcountrycode":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errno": 110000,
				"country": []map[string]string{
					{"code": "0086", "name": "中国大陆"},
					{"code": "00852", "name": "中国香港"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	_ = fixedTestKey

	c := NewClient(st)
	c.passportOrigin = srv.URL
	c.wappassOrigin = srv.URL
	c.panOrigin = srv.URL
	c.cookieLoginFn = func(cookies string) (*User, error) {
		receivedCookie = cookies
		return &User{UID: 9527, Username: "fixture_user"}, nil
	}

	// 1. Country codes
	codes := c.ListCountryCodes()
	if len(codes) != 2 || codes[0].Display != "+86" || codes[1].Display != "+852" {
		t.Fatalf("unexpected country codes: %+v", codes)
	}

	// 2. SMS send requiring graphic captcha -> then send with captcha
	smsRes1, err := c.SendSMSDynamicPassword(SmsSendRequest{Phone: "13800138000"})
	if err != nil {
		t.Fatalf("SendSMSDynamicPassword step 1 failed: %v", err)
	}
	if smsRes1.Status != "need_captcha" || !strings.HasPrefix(smsRes1.CaptchaImage, "data:image/png;base64,") {
		t.Fatalf("expected need_captcha with png data URL, got %+v", smsRes1)
	}
	smsRes2, err := c.SendSMSDynamicPassword(SmsSendRequest{
		SessionID:  smsRes1.SessionID,
		Phone:      "13800138000",
		VerifyCode: "abcd",
		VcodeStr:   smsRes1.VcodeStr,
		VcodeSign:  smsRes1.VcodeSign,
	})
	if err != nil || smsRes2.Status != "sent" {
		t.Fatalf("SendSMSDynamicPassword step 2 failed: %+v, err=%v", smsRes2, err)
	}

	// 3. Wrong password returns clean Chinese message without leaking URLs
	_, err = c.LoginWithPassword(PasswordLoginRequest{Username: "tester", Password: "wrong"})
	if err == nil || !strings.Contains(err.Error(), "账号或密码错误") || strings.Contains(err.Error(), "http") {
		t.Fatalf("unexpected wrong password error: %v", err)
	}

	// 4. Finalize session exchanges SAPI stoken_list & builds complete cookie header
	sess := c.getOrCreateAuthSession("", "password")
	hc := c.newAuthHTTPClient(sess.jar, 5*time.Second)
	u, err := c.finalizeNativeSession(hc, sess.jar, "TEST_BDUSS", "TEST_PTOKEN", "")
	if err != nil || u.UID != 9527 {
		t.Fatalf("finalizeNativeSession failed: u=%+v, err=%v", u, err)
	}
	for _, want := range []string{"BDUSS=TEST_BDUSS", "PTOKEN=TEST_PTOKEN", "STOKEN=NETDISK_STOKEN_OK", "BAIDUID=BID123"} {
		if !strings.Contains(receivedCookie, want) {
			t.Fatalf("cookie header missing %s: %s", want, receivedCookie)
		}
	}

	// 5. Saved usernames history & delete
	c.rememberUsername("alice@example.com")
	c.rememberUsername("13800138000")
	saved := c.SavedUsernames()
	if len(saved) != 2 || saved[0] != "13800138000" {
		t.Fatalf("unexpected saved usernames: %+v", saved)
	}
	afterDel := c.DeleteSavedUsername("13800138000")
	if len(afterDel) != 1 || afterDel[0] != "alice@example.com" {
		t.Fatalf("unexpected usernames after delete: %+v", afterDel)
	}
}

func TestNativeSecondaryVerificationFlow(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/passport/authwidget":
			act := r.URL.Query().Get("action")
			switch act {
			case "send":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`<p class="mod-tipinfo-subtitle">验证码已发送</p>`))
			case "check":
				_, _ = w.Write([]byte(`jsonp1({"errInfo":{"no":"0","msg":""},"data":{"authsid":"SID99","bduss":"VERIFIED_BDUSS","ptoken":"VERIFIED_PTOKEN","stoken":"VERIFIED_STOKEN"}})`))
			default:
				_, _ = w.Write([]byte(`{"phone":"138****8000","email":"te***@example.com","authtoken":"TOK123"}`))
			}
		case "/v3/login/api/auth/", "/disk/home":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"errno":0,"stoken":"VERIFIED_NETDISK_STOKEN"}`))
		}
	}))
	defer srv.Close()

	c := NewClient(st)
	c.passportOrigin = srv.URL
	c.wappassOrigin = srv.URL
	c.panOrigin = srv.URL
	var finalCookies string
	c.cookieLoginFn = func(cookies string) (*User, error) {
		finalCookies = cookies
		return &User{UID: 10086, Username: "verified_user"}, nil
	}

	sess := c.getOrCreateAuthSession("", "password")
	sess.username = "verified_user"
	hc := c.newAuthHTTPClient(sess.jar, 5*time.Second)
	info := sapiDecryptedUserInfo{
		SDK: map[string]any{
			"action":     "authwidget",
			"authwidget": srv.URL + "/passport/authwidget?token=TOK123",
		},
	}

	prep, err := c.prepareSecondaryVerification(hc, sess, &info, false)
	if err != nil || prep.Status != "need_verify" || prep.Phone != "138****8000" || prep.Email != "te***@example.com" {
		t.Fatalf("prepareSecondaryVerification failed: %+v, err=%v", prep, err)
	}

	sendRes, err := c.SendLoginVerifyCode(prep.SessionID, "mobile")
	if err != nil || sendRes.Status != "sent" {
		t.Fatalf("SendLoginVerifyCode failed: %+v, err=%v", sendRes, err)
	}

	subRes, err := c.SubmitLoginVerifyCode(prep.SessionID, "mobile", "654321")
	if err != nil || subRes.Status != "success" || subRes.User == nil || subRes.User.UID != 10086 {
		t.Fatalf("SubmitLoginVerifyCode failed: %+v, err=%v", subRes, err)
	}
	if !strings.Contains(finalCookies, "BDUSS=VERIFIED_BDUSS") || !strings.Contains(finalCookies, "STOKEN=VERIFIED_NETDISK_STOKEN") {
		t.Fatalf("unexpected cookies after secondary verification: %s", finalCookies)
	}
}

func TestNativeErrorsNeverExposeSensitiveTokensOrURLs(t *testing.T) {
	c := NewClient(nil)
	c.authTransport = unavailableQRTransport{}
	_, err := c.LoginWithPassword(PasswordLoginRequest{
		Username: "user_marker",
		Password: "SECRET_PASSWORD_MARKER",
	})
	if err == nil || strings.Contains(err.Error(), "SECRET_PASSWORD_MARKER") || strings.Contains(err.Error(), "https://") {
		t.Fatalf("login error leaked sensitive data: %v", err)
	}
}

func TestPasswordLoginSupportsPhoneEmailAndUsernameMerge(t *testing.T) {
	var lastForm map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		lastForm = make(map[string]string, len(r.PostForm))
		for k, vals := range r.PostForm {
			if len(vals) > 0 {
				lastForm[k] = vals[0]
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"crypttype": 6,
			"errno":     12,
			"userinfo":  "",
		})
	}))
	defer srv.Close()

	c := NewClient(nil)
	c.passportOrigin = srv.URL

	// 1. Mobile phone, email, and username all send loginmerge=true & subpro=netdisk_yunguanjia
	for _, acct := range []string{"13800138000", "+86 13800138000", "user@example.com", "baidu_username"} {
		lastForm = nil
		_, err := c.LoginWithPassword(PasswordLoginRequest{Username: acct, Password: "wrong"})
		if err == nil || !strings.Contains(err.Error(), "账号或密码错误") {
			t.Fatalf("expected password error for %q, got %v", acct, err)
		}
		if lastForm["loginmerge"] != "true" {
			t.Fatalf("expected loginmerge=true for %q, got %q", acct, lastForm["loginmerge"])
		}
		if lastForm["isdpass"] != "0" || lastForm["logictype"] != "0" || lastForm["subpro"] != "netdisk_yunguanjia" {
			t.Fatalf("missing official passport fields for %q: %+v", acct, lastForm)
		}
	}

	// 2. International phone (+852) in password login splits countrycode=00852 & isphone=1
	acct, cc := normalizePasswordAccountInput("+852 91234567")
	if acct != "91234567" || cc != "00852" {
		t.Fatalf("unexpected normalized international phone: acct=%q cc=%q", acct, cc)
	}
	lastForm = nil
	_, _ = c.LoginWithPassword(PasswordLoginRequest{Username: "+852 91234567", Password: "wrong"})
	if lastForm["countrycode"] != "00852" || lastForm["isphone"] != "1" {
		t.Fatalf("expected countrycode=00852 & isphone=1, got %+v", lastForm)
	}

	// 3. SMS dynamic password login sends isphone=1 & isdpass=1
	lastForm = nil
	_, _ = c.LoginWithSMSDynamicPassword(SmsLoginRequest{Phone: "13800138000", DynamicPass: "123456"})
	if lastForm["isphone"] != "1" || lastForm["isdpass"] != "1" {
		t.Fatalf("expected isphone=1 & isdpass=1 for SMS login, got %+v", lastForm)
	}
}
