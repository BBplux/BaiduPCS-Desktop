import type { DesktopEvent, User } from "./types";

const MOCK_CAPTCHA_SVG =
  "data:image/svg+xml;utf8," +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="98" height="40" viewBox="0 0 98 40"><rect width="98" height="40" rx="6" fill="#f2f6fc"/><path d="M8 29C26 12 45 34 90 14" stroke="#9ecaff" stroke-width="2" fill="none"/><text x="49" y="26" text-anchor="middle" font-family="Consolas,monospace" font-size="18" font-weight="700" fill="#1d6fe8" letter-spacing="3">A8K4</text></svg>',
  );

const MOCK_QR_SVG =
  "data:image/svg+xml;utf8," +
  encodeURIComponent(
    '<svg xmlns="http://www.w3.org/2000/svg" width="134" height="134" viewBox="0 0 134 134"><rect width="134" height="134" fill="#fff"/><rect x="10" y="10" width="34" height="34" fill="#030b1a"/><rect x="16" y="16" width="22" height="22" fill="#fff"/><rect x="21" y="21" width="12" height="12" fill="#030b1a"/><rect x="90" y="10" width="34" height="34" fill="#030b1a"/><rect x="96" y="16" width="22" height="22" fill="#fff"/><rect x="101" y="21" width="12" height="12" fill="#030b1a"/><rect x="10" y="90" width="34" height="34" fill="#030b1a"/><rect x="16" y="96" width="22" height="22" fill="#fff"/><rect x="21" y="101" width="12" height="12" fill="#030b1a"/><rect x="54" y="54" width="26" height="26" rx="4" fill="#06a8ff"/></svg>',
  );

export function installDevMockBridge() {
  const now = Math.floor(Date.now() / 1000);
  const listeners = new Set<(event: DesktopEvent) => void>();
  const loggedOutByDefault =
    new URLSearchParams(window.location.search).get("guest") === "1";

  let currentUser: User | null = loggedOutByDefault
    ? null
    : {
        uid: 123456,
        username: "test_user",
        nickname: "测试账号",
        total_space: 2199023255552,
        used_space: 107374182400,
      };

  let savedUsernames = ["demo_account@baidu.com", "13800138000"];

  let recycleItems = [
    {
      fs_id: 7001,
      path: "/旧文档/会议纪要.docx",
      server_filename: "会议纪要.docx",
      size: 184320,
      isdir: 0,
      left_time: 9,
      server_ctime: now - 86400,
      server_mtime: now - 86400,
    },
    {
      fs_id: 7002,
      path: "/临时素材包",
      server_filename: "临时素材包",
      size: 0,
      isdir: 1,
      left_time: 7,
      server_ctime: now - 3 * 86400,
      server_mtime: now - 3 * 86400,
    },
  ];

  function emit(event: DesktopEvent) {
    for (const cb of listeners) cb(event);
  }

  function completeMockLogin(name: string): User {
    const user: User = {
      uid: 123456,
      username: name || "test_user",
      nickname: name || "测试账号",
      total_space: 2199023255552,
      used_space: 107374182400,
    };
    currentUser = user;
    emit({ type: "logged-in", user });
    return user;
  }

  window.desktop = {
    call: async (command: string, input?: unknown) => {
      switch (command) {
        case "status":
          return {
            ok: true,
            data: {
              state: "ready",
              error: "",
              connection: "dev-mock",
            },
          };
        case "directory:pick":
          return { ok: true, data: "D:\\Downloads" };
        case "settings:get":
          return {
            ok: true,
            data: {
              downloadDir: "C:\\Users\\Test\\Downloads",
              closeToTray: true,
              floatEnabled: true,
              startAtLogin: false,
              autoResume: true,
              confirmExit: true,
              downloadConflict: "auto_rename",
              uploadConflict: "auto_rename",
            },
          };
        case "auth:avatar":
          return { ok: true, data: "" };
        case "auth:user":
          if (!currentUser) {
            return { ok: false, error: "未登录，请先登录百度网盘账号" };
          }
          return { ok: true, data: currentUser };
        case "auth:logout":
          currentUser = null;
          emit({ type: "logged-out" });
          return { ok: true, data: null };
        case "auth:usernames":
          return { ok: true, data: [...savedUsernames] };
        case "auth:username-delete": {
          const target = (input as { username?: string })?.username || "";
          savedUsernames = savedUsernames.filter((u) => u !== target);
          return { ok: true, data: [...savedUsernames] };
        }
        case "auth:country-codes":
          return {
            ok: true,
            data: [
              { code: "0086", display: "+86", name: "中国大陆" },
              { code: "00852", display: "+852", name: "中国香港" },
              { code: "00853", display: "+853", name: "中国澳门" },
              { code: "00886", display: "+886", name: "中国台湾" },
              { code: "001", display: "+1", name: "美国/加拿大" },
              { code: "0081", display: "+81", name: "日本" },
            ],
          };
        case "auth:password": {
          const req =
            (input as {
              username?: string;
              password?: string;
              verify_code?: string;
            }) || {};
          const name = (req.username || "").trim();
          if (name === "captcha" && !req.verify_code) {
            return {
              ok: true,
              data: {
                status: "need_captcha",
                session_id: "mock-sess-captcha",
                message: "请输入图形验证码",
                captcha_image: MOCK_CAPTCHA_SVG,
                vcode_str: "mock-vcode",
              },
            };
          }
          if (name === "verify") {
            return {
              ok: true,
              data: {
                status: "need_verify",
                session_id: "mock-sess-verify",
                message: "为保障账号安全，请选择手机或邮箱完成验证",
                phone: "138****8000",
                email: "de***@baidu.com",
              },
            };
          }
          if (req.password === "wrong") {
            return { ok: false, error: "账号或密码错误，请重新输入" };
          }
          savedUsernames = [name, ...savedUsernames.filter((u) => u !== name)];
          return {
            ok: true,
            data: { status: "success", user: completeMockLogin(name) },
          };
        }
        case "auth:captcha-refresh":
          return {
            ok: true,
            data: {
              session_id: "mock-sess-captcha",
              captcha_image: MOCK_CAPTCHA_SVG,
              vcode_str: "mock-vcode-2",
            },
          };
        case "auth:verify-send":
          return {
            ok: true,
            data: { status: "sent", message: "验证码已发送，请注意查收" },
          };
        case "auth:verify-submit": {
          const req = (input as { code?: string }) || {};
          if (req.code === "000000") {
            return { ok: false, error: "安全验证码错误或已过期" };
          }
          return {
            ok: true,
            data: {
              status: "success",
              user: completeMockLogin("verified_user"),
            },
          };
        }
        case "auth:sms-send": {
          const req = (input as { phone?: string; verify_code?: string }) || {};
          if (req.phone === "13800000001" && !req.verify_code) {
            return {
              ok: true,
              data: {
                status: "need_captcha",
                session_id: "mock-sms-sess",
                message: "请输入图形验证码后继续获取短信",
                captcha_image: MOCK_CAPTCHA_SVG,
                vcode_str: "mock-sms-vcode",
              },
            };
          }
          return {
            ok: true,
            data: {
              status: "sent",
              session_id: "mock-sms-sess",
              message: "验证码已发送，请注意查收短信",
              sms_code_length: 6,
            },
          };
        }
        case "auth:sms-login": {
          const req =
            (input as { phone?: string; dynamic_pass?: string }) || {};
          if (req.dynamic_pass === "000000") {
            return { ok: false, error: "短信验证码错误或已过期，请重新获取" };
          }
          return {
            ok: true,
            data: {
              status: "success",
              user: completeMockLogin(req.phone || "sms_user"),
            },
          };
        }
        case "auth:cookie": {
          return { ok: true, data: completeMockLogin("cookie_user") };
        }
        case "auth:qr":
          return {
            ok: true,
            data: { sign: "mock-qr-sign", image_base64: MOCK_QR_SVG },
          };
        case "auth:qr-status":
          return { ok: true, data: { status: "waiting" } };
        case "files:search":
        case "files:list":
          return {
            ok: true,
            data: [
              {
                fs_id: 1,
                path: "/学习资料",
                server_filename: "学习资料",
                size: 0,
                isdir: 1,
                server_mtime: now - 7200,
              },
              {
                fs_id: 2,
                path: "/架构设计说明书.pdf",
                server_filename: "架构设计说明书.pdf",
                size: 4823449,
                isdir: 0,
                server_mtime: now - 3600,
              },
            ],
          };
        case "shares:list":
          return {
            ok: true,
            data: {
              list: [
                {
                  share_id: 1001,
                  fs_ids: [1],
                  shortlink: "https://pan.baidu.com/s/1demoFolder",
                  status: 0,
                  public: 0,
                  typical_category: -1,
                  typical_path: "/学习资料",
                  share_time: now - 86400 * 30,
                  valid_days: null,
                  expired_type: 1,
                  expired_time: 0,
                  last_expire_time: 0,
                  view_count: 1617,
                  download_count: 19,
                  transfer_count: 34,
                },
                {
                  share_id: 1002,
                  fs_ids: [2],
                  shortlink: "https://pan.baidu.com/s/1demoDoc",
                  status: 0,
                  public: 0,
                  typical_category: 4,
                  typical_path: "/架构设计说明书.pdf",
                  share_time: now - 86400 * 2,
                  valid_days: 7,
                  expired_type: 0,
                  expired_time: 5 * 86400,
                  last_expire_time: now + 5 * 86400,
                  view_count: 16,
                  download_count: 2,
                  transfer_count: 5,
                },
              ],
              total: 2,
              count: 2,
              has_more: false,
              page: 1,
            },
          };
        case "transfers:list":
          return {
            ok: true,
            data: {
              tasks: [
                {
                  id: "tr-1",
                  share_url: "https://pan.baidu.com/s/1coursePack",
                  save_path: "/我的资源/课程",
                  status: "completed",
                  transferred_count: 12,
                  total_count: 12,
                  created_at: now - 3600,
                  updated_at: now - 3500,
                  file_name: "系统架构进阶课程合集",
                },
              ],
              total: 1,
            },
          };
        case "subscriptions:list":
          return {
            ok: true,
            data: [
              {
                id: "sub-1",
                name: "前端周刊资料同步",
                share_url: "https://pan.baidu.com/s/1weeklyDocs",
                targets: [
                  { kind: "netdisk", remote_path: "/订阅同步/前端周刊" },
                ],
                enabled: true,
                link_invalid: false,
                poll_config: {
                  enabled: true,
                  mode: "interval",
                  interval_secs: 3600,
                },
                created_at: new Date((now - 86400) * 1000).toISOString(),
                updated_at: new Date(now * 1000).toISOString(),
              },
            ],
          };
        case "recycle:list":
          return {
            ok: true,
            data: { list: recycleItems, has_more: false, page: 1 },
          };
        case "recycle:restore":
        case "recycle:delete": {
          const ids = (input as { fs_ids?: number[] })?.fs_ids || [];
          recycleItems = recycleItems.filter((it) => !ids.includes(it.fs_id));
          return { ok: true, data: { ok: true } };
        }
        case "recycle:clear":
          recycleItems = [];
          return { ok: true, data: { cleared: 2 } };
        case "tasks:list":
          return { ok: true, data: [] };
        default:
          return { ok: true, data: {} };
      }
    },
    filePath: (file: File) => file.name,
    on: (cb: (event: DesktopEvent) => void) => {
      listeners.add(cb);
      return () => listeners.delete(cb);
    },
  };
}
