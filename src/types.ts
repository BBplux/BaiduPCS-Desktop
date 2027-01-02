export type TaskKind = "download" | "upload";
export type TaskAction = "pause" | "resume" | "delete";
export type DownloadConflictStrategy = "auto_rename" | "skip" | "overwrite";
export type UploadConflictStrategy =
  "auto_rename" | "smart_dedup" | "overwrite";
export type TaskStatus =
  | "pending"
  | "queued"
  | "downloading"
  | "uploading"
  | "paused"
  | "completed"
  | "rapid_upload_success"
  | "skipped"
  | "cancelled"
  | "failed"
  | (string & {});

export interface User {
  uid: number;
  username: string;
  nickname?: string;
  total_space?: number;
  used_space?: number;
}

export interface FileEntry {
  fs_id: number;
  path: string;
  server_filename: string;
  size: number;
  isdir: number;
  server_mtime: number;
}

export interface Task {
  group?: { id: string; remote_path: string; local_path: string };
  completed_at?: number | null;
  folder?: boolean;
  id: string;
  kind: TaskKind;
  remote_path: string;
  local_path: string;
  total_size: number;
  downloaded_size?: number;
  uploaded_size?: number;
  speed: number;
  status: TaskStatus;
  error?: string;
  failure_reason?: string;
}

export interface Settings {
  downloadDir: string;
  closeToTray: boolean;
  floatEnabled: boolean;
  startAtLogin: boolean;
  autoResume: boolean;
  confirmExit: boolean;
  downloadConflict: DownloadConflictStrategy;
  uploadConflict: UploadConflictStrategy;
}

export interface BackendStatus {
  connection?: string;
  state: string;
  error: string;
}

export interface QrGenerateResult {
  sign: string;
  image_base64: string;
}

export interface QrStatusResult {
  status: string;
  message?: string;
  user?: User;
}

export interface CountryCodeOption {
  code: string;
  display: string;
  name: string;
}

export interface PasswordLoginRequest {
  session_id?: string;
  username: string;
  password: string;
  verify_code?: string;
  vcode_str?: string;
}

export interface SmsSendRequest {
  session_id?: string;
  phone: string;
  country_code?: string;
  verify_code?: string;
  vcode_str?: string;
  vcode_sign?: string;
}

export interface SmsLoginRequest {
  session_id?: string;
  phone: string;
  country_code?: string;
  dynamic_pass: string;
  verify_code?: string;
  vcode_str?: string;
}

export interface NativeLoginResult {
  status: "success" | "need_captcha" | "need_verify" | (string & {});
  session_id?: string;
  message?: string;
  errno?: number;
  captcha_image?: string;
  vcode_str?: string;
  vcode_sign?: string;
  phone?: string;
  email?: string;
  user?: User;
}

export interface SmsSendResult {
  status: "sent" | "need_captcha" | (string & {});
  session_id?: string;
  message?: string;
  errno?: number;
  sms_code_length?: number;
  captcha_image?: string;
  vcode_str?: string;
  vcode_sign?: string;
}

export interface CaptchaRefreshResult {
  session_id: string;
  captcha_image: string;
  vcode_str: string;
  vcode_sign?: string;
}

export interface VerifySendResult {
  status: string;
  message: string;
}

export interface BatchResult {
  succeeded: number;
  failed: number;
}

export interface DownloadItemPayload {
  fs_id: number;
  path: string;
  name: string;
  size?: number;
  is_dir: boolean;
}

export interface FileOperationResult {
  kind?: string;
  message?: string;
  failed?: unknown[];
  failed_paths?: string[];
  [key: string]: unknown;
}

export interface ShareRecord {
  share_id: number;
  fs_ids: number[];
  shortlink: string;
  status: number;
  public: number;
  typical_category: number;
  typical_path: string;
  share_time: number;
  valid_days?: number | null;
  expired_type: number;
  expired_time: number;
  last_expire_time?: number;
  view_count: number;
  download_count?: number | null;
  transfer_count?: number | null;
}

export interface ShareListResult {
  list: ShareRecord[];
  total: number;
  count: number;
  has_more: boolean;
  page: number;
}

export interface CreateShareResult {
  link: string;
  pwd: string;
  shareid: number;
}

export interface ShareDetailResult {
  pwd: string;
  shorturl: string;
}

export interface SharedFileItem {
  fs_id: number;
  path: string;
  name: string;
  size: number;
  is_dir: boolean;
}

export interface ShareTransferTask {
  id: string;
  share_url: string;
  save_path: string;
  status: string;
  error?: string | null;
  transferred_count: number;
  total_count: number;
  created_at: number;
  updated_at: number;
  file_name?: string | null;
}

export interface ShareTransferListResult {
  tasks: ShareTransferTask[];
  total: number;
}

export interface PreviewShareResult {
  files: SharedFileItem[];
}

export interface ShareSubscriptionItem {
  id: string;
  name: string;
  share_url: string;
  password?: string | null;
  targets: Array<{
    kind: string;
    remote_path?: string;
    local_path?: string;
  }>;
  enabled: boolean;
  link_invalid: boolean;
  link_invalid_reason?: string | null;
  poll_config?: {
    enabled: boolean;
    mode: string;
    interval_secs: number;
  };
  created_at: string;
  updated_at: string;
}

export interface RecycleItem {
  fs_id: number;
  path: string;
  server_filename: string;
  size: number;
  isdir: number;
  left_time: number;
  server_ctime: number;
  server_mtime: number;
}

export interface RecycleListResult {
  list: RecycleItem[];
  has_more: boolean;
  page: number;
}

export interface IpcContract {
  status: { payload?: undefined; result: BackendStatus };
  "backend:restart": { payload?: undefined; result: BackendStatus };
  "settings:get": { payload?: undefined; result: Settings };
  "settings:save": { payload: Partial<Settings>; result: Settings };
  "settings:open": { payload?: { section?: string }; result: void };
  "settings:close": { payload?: undefined; result: void };
  "window:minimize": { payload?: undefined; result: void };
  "window:maximize": { payload?: undefined; result: void };
  "window:close": { payload?: undefined; result: void };
  "window:show": { payload?: { route?: string }; result: void };
  "tray:state": {
    payload?: undefined;
    result: {
      name: string;
      quota: string;
      loggedIn: boolean;
      floating: boolean;
      enabled: IpcContract["float:state"]["result"];
    };
  };
  "tray:action": {
    payload:
      | IpcContract["float:action"]["payload"]
      | "login"
      | "website"
      | "feedback"
      | "recycle"
      | "show";
    result: void;
  };
  "float:menu": { payload: { x: number; y: number }; result: void };
  "float:state": {
    payload?: undefined;
    result: { resume?: boolean; pause?: boolean };
  };
  "float:action": {
    payload:
      | "main"
      | "upload"
      | "resume"
      | "pause"
      | "hide"
      | "settings"
      | "quit"
      | "dismiss";
    result: void;
  };
  "app:quit": { payload?: undefined; result: void };
  "auth:password": { payload: PasswordLoginRequest; result: NativeLoginResult };
  "auth:sms-send": { payload: SmsSendRequest; result: SmsSendResult };
  "auth:sms-login": { payload: SmsLoginRequest; result: NativeLoginResult };
  "auth:captcha-refresh": {
    payload: { session_id: string };
    result: CaptchaRefreshResult;
  };
  "auth:verify-send": {
    payload: { session_id: string; verify_type: "mobile" | "email" };
    result: VerifySendResult;
  };
  "auth:verify-submit": {
    payload: {
      session_id: string;
      verify_type: "mobile" | "email";
      code: string;
    };
    result: NativeLoginResult;
  };
  "auth:country-codes": { payload?: undefined; result: CountryCodeOption[] };
  "auth:usernames": { payload?: undefined; result: string[] };
  "auth:username-delete": { payload: { username: string }; result: string[] };
  "auth:cookie": { payload: { cookies: string }; result: User };
  "auth:avatar": { payload?: undefined; result: string };
  "auth:user": { payload?: undefined; result: User };
  "auth:qr": { payload?: undefined; result: QrGenerateResult };
  "auth:qr-status": { payload: { sign: string }; result: QrStatusResult };
  "auth:logout": { payload?: undefined; result: void };
  "files:list": {
    payload: { dir: string };
    result: FileEntry[];
  };
  "files:search": {
    payload: { key: string };
    result: FileEntry[];
  };
  "files:mkdir": {
    payload: { dir: string; name: string };
    result: FileOperationResult;
  };
  "files:rename": {
    payload: { path: string; name: string; id: number };
    result: FileOperationResult;
  };
  "files:copy": IpcContract["files:move"];
  "files:move": {
    payload: {
      items: Array<{ path: string; name: string }>;
      dest: string;
    };
    result: FileOperationResult;
  };
  "files:delete": {
    payload: { paths: string[] };
    result: FileOperationResult;
  };
  download: {
    payload: {
      items: DownloadItemPayload[];
      directory?: string;
      setDefault?: boolean;
    };
    result: { failed?: unknown[]; [key: string]: unknown };
  };
  "upload:choose": {
    payload: { dir: string; folder: boolean };
    result: unknown[];
  };
  "upload:drop": {
    payload: { paths: string[]; dir?: string };
    result: unknown[];
  };
  "tasks:list": { payload?: undefined; result: Task[] };
  "tasks:batch": {
    payload: { action: TaskAction; kind: TaskKind; ids: string[] };
    result: BatchResult;
  };
  "tasks:action": {
    payload: { id: string; kind: TaskKind; action: TaskAction };
    result: unknown;
  };
  "tasks:open-file": {
    payload: { id: string; kind: TaskKind; group?: boolean };
    result: void;
  };
  "tasks:open-directory": {
    payload: { id: string; kind?: TaskKind; group?: boolean };
    result: void;
  };
  "directory:pick": { payload?: undefined; result: string };
  "directory:choose": { payload?: undefined; result: Settings };
  "directory:open": { payload?: undefined; result: string };
  "shares:list": { payload?: { page?: number }; result: ShareListResult };
  "shares:create": {
    payload: { paths: string[]; period: number; pwd?: string };
    result: CreateShareResult;
  };
  "shares:detail": { payload: { id: number }; result: ShareDetailResult };
  "shares:cancel": {
    payload: { share_ids: number[] };
    result: { success: boolean };
  };
  "shares:expire": {
    payload: { share_ids: number[]; days: number };
    result: {
      results?: Array<{
        shareId: number;
        success: boolean;
        expiredType?: number;
        expiredTime?: number;
        expireDate?: string;
        error?: string;
      }>;
      successCount?: number;
      failedCount?: number;
      success_count?: number;
      failed_count?: number;
    };
  };
  "transfers:list": { payload?: undefined; result: ShareTransferListResult };
  "transfers:preview": {
    payload: { share_url: string; password?: string };
    result: PreviewShareResult;
  };
  "transfers:create": {
    payload: {
      share_url: string;
      password?: string;
      save_path: string;
      selected_fs_ids?: number[];
    };
    result: { task_id?: string; status?: string; need_password?: boolean };
  };
  "transfers:cancel": { payload: { id: string }; result: unknown };
  "transfers:delete": { payload: { id: string }; result: unknown };
  "subscriptions:list": {
    payload?: undefined;
    result: ShareSubscriptionItem[];
  };
  "subscriptions:create": {
    payload: {
      name: string;
      share_url: string;
      password?: string;
      remote_path: string;
      interval_secs?: number;
    };
    result: ShareSubscriptionItem;
  };
  "subscriptions:enable": { payload: { id: string }; result: unknown };
  "subscriptions:disable": { payload: { id: string }; result: unknown };
  "subscriptions:trigger": { payload: { id: string }; result: unknown };
  "subscriptions:delete": { payload: { id: string }; result: unknown };
  "recycle:verify": { payload?: undefined; result: void };
  "recycle:list": { payload?: { page?: number }; result: RecycleListResult };
  "recycle:restore": { payload: { fs_ids: number[] }; result: unknown };
  "recycle:delete": { payload: { fs_ids: number[] }; result: unknown };
  "recycle:clear": { payload?: undefined; result: { cleared: number } };
}

export type IpcCommand = keyof IpcContract;

export type DesktopEvent =
  | { type: "navigate"; route: string }
  | { type: "settings"; settings: Settings }
  | { type: "settings-section"; section: string }
  | { type: "transfer-upload-drop"; paths: string[] }
  | { type: "floating-upload" }
  | { type: "tasks"; tasks: Task[] }
  | { type: "tasks-changed" }
  | { type: "backend"; status: BackendStatus }
  | { type: "logged-in"; user: User }
  | { type: "logged-out" }
  | { type: "login-error"; message: string }
  | { type: "recovery-error"; message: string }
  | { type: "directory-history"; offset: number };

declare global {
  interface Window {
    desktop: {
      call: (
        command: string,
        payload?: unknown,
      ) => Promise<{
        ok: boolean;
        data?: unknown;
        error?: string;
        code?: string;
      }>;
      filePath: (file: File) => string;
      on: (callback: (event: DesktopEvent) => void) => () => void;
    };
  }
}
