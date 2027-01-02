package pcs

type User struct {
	UID        uint64 `json:"uid"`
	Username   string `json:"username"`
	Nickname   string `json:"nickname,omitempty"`
	TotalSpace int64  `json:"total_space,omitempty"`
	UsedSpace  int64  `json:"used_space,omitempty"`
}

type FileEntry struct {
	FsID           int64  `json:"fs_id"`
	Path           string `json:"path"`
	ServerFilename string `json:"server_filename"`
	Size           int64  `json:"size"`
	Isdir          int    `json:"isdir"`
	ServerMtime    int64  `json:"server_mtime"`
}

type QrGenerateResult struct {
	Sign        string `json:"sign"`
	ImageBase64 string `json:"image_base64"`
}

type QrStatusResult struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	User    *User  `json:"user,omitempty"`
}

type CountryCodeOption struct {
	Code    string `json:"code"`
	Display string `json:"display"`
	Name    string `json:"name"`
}

type PasswordLoginRequest struct {
	SessionID  string `json:"session_id,omitempty"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	VerifyCode string `json:"verify_code,omitempty"`
	VcodeStr   string `json:"vcode_str,omitempty"`
}

type SmsSendRequest struct {
	SessionID   string `json:"session_id,omitempty"`
	Phone       string `json:"phone"`
	CountryCode string `json:"country_code,omitempty"`
	VerifyCode  string `json:"verify_code,omitempty"`
	VcodeStr    string `json:"vcode_str,omitempty"`
	VcodeSign   string `json:"vcode_sign,omitempty"`
}

type SmsLoginRequest struct {
	SessionID   string `json:"session_id,omitempty"`
	Phone       string `json:"phone"`
	CountryCode string `json:"country_code,omitempty"`
	DynamicPass string `json:"dynamic_pass"`
	VerifyCode  string `json:"verify_code,omitempty"`
	VcodeStr    string `json:"vcode_str,omitempty"`
}

type NativeLoginResult struct {
	Status       string `json:"status"`
	SessionID    string `json:"session_id,omitempty"`
	Message      string `json:"message,omitempty"`
	Errno        int    `json:"errno,omitempty"`
	CaptchaImage string `json:"captcha_image,omitempty"`
	VcodeStr     string `json:"vcode_str,omitempty"`
	VcodeSign    string `json:"vcode_sign,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Email        string `json:"email,omitempty"`
	User         *User  `json:"user,omitempty"`
}

type SmsSendResult struct {
	Status        string `json:"status"`
	SessionID     string `json:"session_id,omitempty"`
	Message       string `json:"message,omitempty"`
	Errno         int    `json:"errno,omitempty"`
	SmsCodeLength int    `json:"sms_code_length,omitempty"`
	CaptchaImage  string `json:"captcha_image,omitempty"`
	VcodeStr      string `json:"vcode_str,omitempty"`
	VcodeSign     string `json:"vcode_sign,omitempty"`
}

type CaptchaRefreshResult struct {
	SessionID    string `json:"session_id"`
	CaptchaImage string `json:"captcha_image"`
	VcodeStr     string `json:"vcode_str"`
	VcodeSign    string `json:"vcode_sign,omitempty"`
}

type VerifySendResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type ShareRecord struct {
	ShareID         int64   `json:"share_id"`
	FsIDs           []int64 `json:"fs_ids"`
	Shortlink       string  `json:"shortlink"`
	Status          int     `json:"status"`
	Public          int     `json:"public"`
	TypicalCategory int     `json:"typical_category"`
	TypicalPath     string  `json:"typical_path"`
	ShareTime       int64   `json:"share_time"`
	ValidDays       *int    `json:"valid_days"`
	ExpiredType     int     `json:"expired_type"`
	ExpiredTime     int64   `json:"expired_time"`
	LastExpireTime  int64   `json:"last_expire_time"`
	ViewCount       int     `json:"view_count"`
	DownloadCount   *int64  `json:"download_count"`
	TransferCount   *int64  `json:"transfer_count"`
}

type ShareListResult struct {
	List    []ShareRecord `json:"list"`
	Total   int           `json:"total"`
	Count   int           `json:"count"`
	HasMore bool          `json:"has_more"`
	Page    int           `json:"page"`
}

type CreateShareResult struct {
	Link    string `json:"link"`
	Pwd     string `json:"pwd"`
	ShareID int64  `json:"shareid"`
}

type ShareDetailResult struct {
	Pwd      string `json:"pwd"`
	ShortURL string `json:"shorturl"`
}

type ShareExpireItemResult struct {
	ShareID     int64  `json:"shareId"`
	Success     bool   `json:"success"`
	ExpiredType *int   `json:"expiredType,omitempty"`
	ExpiredTime *int64 `json:"expiredTime,omitempty"`
	ExpireDate  string `json:"expireDate,omitempty"`
	Error       string `json:"error,omitempty"`
}

type ModifyShareExpireResult struct {
	Results      []ShareExpireItemResult `json:"results"`
	SuccessCount int                     `json:"successCount"`
	FailedCount  int                     `json:"failedCount"`
}

type SharedFileItem struct {
	FsID  int64  `json:"fs_id"`
	Path  string `json:"path"`
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	IsDir bool   `json:"is_dir"`
}

type PreviewShareResult struct {
	Files []SharedFileItem `json:"files"`
}

type RecycleItem struct {
	FsID           int64  `json:"fs_id"`
	Path           string `json:"path"`
	ServerFilename string `json:"server_filename"`
	Size           int64  `json:"size"`
	Isdir          int    `json:"isdir"`
	LeftTime       int    `json:"left_time"`
	ServerCtime    int64  `json:"server_ctime"`
	ServerMtime    int64  `json:"server_mtime"`
}

type RecycleListResult struct {
	List    []RecycleItem `json:"list"`
	HasMore bool          `json:"has_more"`
	Page    int           `json:"page"`
}
