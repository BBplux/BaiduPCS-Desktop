const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");

const delay = (ms) => new Promise((r) => setTimeout(r, ms));

exports.run = async ({ mainWindow: window, backend, output, sharesOnly, fileShareOnly }) => {
  await fs.mkdir(output, { recursive: true });
  const js = (code) => window.webContents.executeJavaScript(code);
  const origRequest = backend.request;
  const calls = [];

  const now = Math.floor(Date.now() / 1000);
  const mockShares = [
    {
      shareId: 1001,
      ctime: 1609502400,
      fsIds: [1, 2, 3],
      shortlink: "https://pan.baidu.com/s/1demoFolder",
      status: 0,
      public: 0,
      typicalCategory: -1,
      typicalPath: "/学习资料合集",
      expiredType: 1,
      expiredTime: 0,
      viewCount: 1617,
      transferCount: 34,
      downloadCount: 19,
    },
    {
      shareId: 1002,
      oriExpiredType: 7,
      ctime: 1641038400,
      fsIds: [4],
      shortlink: "https://pan.baidu.com/s/1demoDoc",
      status: 0,
      public: 0,
      typicalCategory: 4,
      typicalPath: "/项目文档/架构设计说明书.pdf",
      expiredType: 0,
      expiredTime: now + 5 * 86400,
      viewCount: 16,
      transferCount: 5,
      downloadCount: 2,
    },
    {
      shareId: 1003,
      fsIds: [5],
      shortlink: "https://pan.baidu.com/s/1demoExpired",
      status: 0,
      public: 0,
      typicalCategory: 5,
      typicalPath: "/历史归档/旧版安装包.zip",
      expiredType: -1,
      expiredTime: 0,
      viewCount: 42,
      transferCount: 11,
      downloadCount: 8,
    },
  ];

  const mockTransfers = [
    {
      id: "tr-1",
      share_url: "https://pan.baidu.com/s/1coursePack",
      save_path: "/我的资源/课程",
      status: "completed",
      error: null,
      transferred_count: 12,
      total_count: 12,
      created_at: now - 3600,
      updated_at: now - 3500,
      file_name: "系统架构进阶课程合集",
    },
    {
      id: "tr-2",
      share_url: "https://pan.baidu.com/s/1designKit",
      save_path: "/设计素材",
      status: "transferring",
      error: null,
      transferred_count: 3,
      total_count: 8,
      created_at: now - 120,
      updated_at: now - 30,
      file_name: "UI组件规范源文件.zip",
    },
  ];

  const mockSubs = [
    {
      id: "sub-1",
      name: "前端周刊资料同步",
      share_url: "https://pan.baidu.com/s/1weeklyDocs",
      targets: [{ kind: "netdisk", remote_path: "/订阅同步/前端周刊" }],
      enabled: true,
      link_invalid: false,
      link_invalid_reason: null,
      poll_config: { enabled: true, mode: "interval", interval_secs: 3600 },
      created_at: new Date((now - 86400) * 1000).toISOString(),
      updated_at: new Date(now * 1000).toISOString(),
    },
    {
      id: "sub-2",
      name: "公开课录像归档",
      share_url: "https://pan.baidu.com/s/1expiredCourse",
      targets: [{ kind: "netdisk", remote_path: "/订阅同步/公开课" }],
      enabled: false,
      link_invalid: true,
      link_invalid_reason: "分享链接已被分享者取消",
      poll_config: { enabled: true, mode: "interval", interval_secs: 86400 },
      created_at: new Date((now - 172800) * 1000).toISOString(),
      updated_at: new Date((now - 3600) * 1000).toISOString(),
    },
  ];

  const origReadPage = backend.readSharePage;
  backend.readSharePage = async () => ({ list: mockShares.map(({viewCount, ...record}) => ({...record, vCnt: viewCount})), nextpage: 0, count: mockShares.length });
  backend.request = async function (endpoint, method = "GET", payload) {
    calls.push({ endpoint, method, payload });
    if (endpoint === "/auth/user") {
      return {
        uid: 123456,
        username: "test_user",
        nickname: "测试账号",
        total_space: 2199023255552,
        used_space: 107374182400,
      };
    }
    if (endpoint.startsWith("/files?")) {
      const list = fileShareOnly ? ["验证目录", "验证文件.txt"].map((name, i) => ({ fs_id: i + 1, path: "/" + name, server_filename: name, isdir: i === 0 ? 1 : 0, category: 0, size: 64, server_mtime: 1700000000 })) : [];
      return { list, has_more: false };
    }
    if (endpoint === "/shares/cancel" && method === "POST") return { ok: true };
    if (fileShareOnly && endpoint === "/shares" && method === "POST") return { link: "https://example.invalid/demo", pwd: "test" };
    if (endpoint.startsWith("/shares/1001")) {
      return {
        shorturl: "https://pan.baidu.com/s/1demoFolder",
        pwd: "ab12",
      };
    }
    if (endpoint === "/shares/expire") {
      return { results: [{ shareId: payload.share_ids[0], success: true }], successCount: 1, failedCount: 0 };
    }
    if (endpoint === "/shares/cancel") {
      return { ok: true };
    }
    if (endpoint === "/transfers" && method === "GET") {
      return { tasks: mockTransfers, total: mockTransfers.length };
    }
    if (endpoint === "/transfers/preview") {
      return {
        files: [
          {
            fs_id: 901,
            path: "/设计文档.pdf",
            name: "设计文档.pdf",
            size: 2457600,
            is_dir: false,
          },
          {
            fs_id: 902,
            path: "/附件目录",
            name: "附件目录",
            size: 0,
            is_dir: true,
          },
        ],
      };
    }
    if (endpoint === "/transfers" && method === "POST") {
      return { task_id: "tr-new", need_password: false };
    }
    if (endpoint === "/share-sync/subscriptions" && method === "GET") {
      return mockSubs;
    }
    if (endpoint.endsWith("/trigger")) {
      return { ok: true };
    }
    return origRequest.call(this, endpoint, method, payload);
  };

  async function waitFor(code, label) {
    for (let i = 0; i < 120; i++) {
      if (await js(code)) return;
      await delay(30);
    }
    throw new Error(`Timed out waiting for ${label || code}`);
  }

  try {
    await window.webContents.reload();
    await waitFor(
      "!!document.querySelector('[data-nav-tab=\"shares\"]')",
      "top nav shares tab",
    );
    await delay(400);

    if (fileShareOnly) {
      await waitFor("document.querySelectorAll('.file-hover-actions [title=分享]').length === 2", "row share actions");
      if (process.argv.includes("--file-menu-test")) {
        const top = '.selection-actions [title="更多"]';
        const menu = '.file-context-menu';
        const labels = () => js(`Array.from(document.querySelectorAll('${menu} button'), b => b.textContent.trim())`);
        const click = selector => js(`document.querySelector('${selector}').click()`);
        const dismiss = () => js(`document.querySelector('${menu}').dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}))`);
        assert.equal(await js(`!!document.querySelector('${top}')`), false);
        await click('.file-table thead input');
        await click(top);
        assert.deepEqual(await labels(), ['移动到','删除','详细信息','分享','下载']);
        await dismiss();
        await js(`document.querySelector('.file-table tbody tr').dispatchEvent(new MouseEvent('contextmenu',{bubbles:true,clientX:200,clientY:300}))`);
        assert.deepEqual(await labels(), ['下载','分享','删除','移动到','详细信息']);
        await dismiss();
        await click('.file-hover-actions [title="更多"]');
        assert.deepEqual(await labels(), ['移动到','重命名','删除','详细信息','分享','下载']);
        await js(`Array.from(document.querySelectorAll('${menu} button')).find(b=>b.textContent.trim()==='详细信息').click()`);
        await waitFor("document.querySelector('.ant-modal-body')?.textContent.includes('/验证目录')", "row details target");
        await click('.ant-modal-close');
        await js(`document.querySelector('.file-table tbody tr').dispatchEvent(new MouseEvent('contextmenu',{bubbles:true,clientX:200,clientY:300}))`);
        assert.deepEqual(await labels(), ['打开','下载','分享','删除','重命名','移动到','详细信息']);
        await dismiss();
        await click('.file-table tbody input');
        assert.equal(await js(`!!document.querySelector('${top}')`), false);
        console.log('File menus: selection visibility, action order and details target passed');
        return;
      }
      const toolbarTitles = () => js("Array.from(document.querySelectorAll('.selection-actions button'), b => b.title)");
      const shareLabel = () => js("document.querySelector('.selection-actions [title=分享]').innerText.trim()");
      for (const index of [0, 1]) {
        const toggle = `document.querySelectorAll('.file-table tbody input')[${index}].click()`;
        await js(toggle);
        assert.deepEqual((await toolbarTitles()).slice(0,2), ['分享','下载']);
        assert.ok(!(await toolbarTitles()).includes('重命名'));
        assert.equal(await shareLabel(), index === 1 ? '分享' : '');
        await js(toggle);
      }
      await js("document.querySelector('.file-table thead input').click()");
      assert.equal(await shareLabel(), '');
      assert.deepEqual((await toolbarTitles()).slice(0,3), ['分享','批量分享','下载']);
      await js("document.querySelector('.selection-actions [title=批量分享]').click()");
      await waitFor("document.querySelectorAll('.batch-results li').length === 2", "batch dialog");
      const before = calls.length;
      await js("document.querySelector('.ant-modal-footer .ant-btn-primary').click()");
      await waitFor("[...document.querySelectorAll('.batch-results li')].every(e=>e.textContent.includes('已创建')) && document.querySelectorAll('.batch-results li').length === 2", "batch links");
      assert.deepEqual(calls.slice(before).filter(c => c.endpoint === '/shares').map(c => c.payload.paths), [['/验证目录'], ['/验证文件.txt']]);
      await js("document.querySelector('.ant-modal-close').click()");
      await js("document.querySelector('.file-table thead input').click()");
      for (const [index, expected] of [[1, "/验证文件.txt"], [0, "/验证目录"]]) {
        await js(`document.querySelectorAll('.file-table tbody tr')[${1-index}].querySelector('input').click()`);
        const target = await js(`(() => { const r=document.querySelectorAll('.file-table tbody tr')[${index}].getBoundingClientRect(); return {x:Math.round(r.left+90), y:Math.round(r.top+r.height/2)} })()`);
        window.webContents.sendInputEvent({type:'mouseMove', ...target});
        await waitFor(`document.querySelectorAll('.file-hover-actions')[${index}].querySelector('button').offsetWidth > 0`, "hover reveals share");
        assert.deepEqual(await js(`Array.from(document.querySelectorAll('.file-hover-actions')[${index}].querySelectorAll('button'), b=>b.title)`), ["分享", "下载", "删除", "更多"]);
        await js(`document.querySelectorAll('.file-hover-actions [title=分享]')[${index}].click()`);
        const child = window.getChildWindows()[0];
        assert.ok(child, "share opens an independent window");
        const cj = code => child.webContents.executeJavaScript(code).catch(() => { throw Error(`分享窗口交互失败：${code}`); });
        for(let attempt=0;attempt<100;attempt++){if(await cj("!!document.querySelector('footer .primary:not(:disabled)')"))break;await delay(40);}
        assert.ok(await cj("document.querySelector('header').textContent.includes(" + JSON.stringify(expected.slice(1)) + ")"));
        if (index === 0) await fs.writeFile(path.join(output, "check-file-share-window.png"), (await child.webContents.capturePage()).toPNG());
        await cj("document.querySelector('footer .primary').click()");
        for(let attempt=0;attempt<100;attempt++){if(await cj("!!document.querySelector('.result')"))break;await delay(40);}
        assert.ok(await cj("!!document.querySelector('.result')"));
        assert.deepEqual(calls.filter(c=>c.endpoint==='/shares').at(-1).payload.paths,[expected]);
        await cj("document.querySelector('header button').click()");
        await delay(150);
      }
      await js("document.querySelector('.file-table thead input').click()");
      await js("document.querySelector('.selection-actions [title=分享]').click()");
      const child = window.getChildWindows()[0];
      const cj = code => child.webContents.executeJavaScript(code).catch(() => { throw Error(`分享窗口交互失败：${code}`); });
      for(let i=0;i<100;i++){if(await cj("!!document.querySelector('footer .secondary:not(:disabled)')"))break;await delay(40);}
      assert.ok(await cj("document.querySelector('header').textContent.includes('共2项')"));
      await cj("[...document.querySelectorAll('.segments button')].find(b=>b.textContent.trim()==='自定义').click()");
      await cj("document.querySelector('footer .primary').click()");
      assert.ok(await cj("!!document.querySelector('[role=alert]')"));
      await cj("[...document.querySelectorAll('.segments button')].find(b=>b.textContent.trim()==='随机生成').click();document.querySelector('footer .secondary').click()");
      for(let i=0;i<100;i++){if(await cj("!!document.querySelector('.result canvas, .result svg')"))break;await delay(40);}
      assert.ok(await cj("!!document.querySelector('.result canvas, .result svg')"));
      assert.deepEqual(calls.filter(c=>c.endpoint==='/shares').at(-1).payload.paths.sort(),["/验证文件.txt","/验证目录"].sort());
      await fs.writeFile(path.join(output,'check-share-window-result.png'),(await child.webContents.capturePage()).toPNG());
      await cj("document.querySelector('header button').click()");
      console.log("File and folder row share checks passed");
      return;
    }
    // 1. 「我的分享」
    await js("document.querySelector('[data-nav-tab=\"shares\"]').click()");
    await waitFor(
      "document.querySelectorAll('.share-table tbody tr').length === 3",
      "share rows rendered",
    );
    await delay(250);

    const shareMetrics = await js(`(() => {
      const th = document.querySelector('.share-table thead th');
      const tr = document.querySelector('.share-table tbody tr');
      const td = tr.querySelector('td');
      return {
        headerHeight: Math.round(th.getBoundingClientRect().height),
        headerBg: getComputedStyle(th).backgroundColor,
        rowHeight: Math.round(tr.getBoundingClientRect().height),
        tdBorderBottom: getComputedStyle(td).borderBottomWidth,
        notice: document.querySelector('.share-notice-text')?.textContent.trim(),
        summary: document.querySelector('.share-table .selection-count')?.textContent.trim(),
        firstViews: document.querySelector('.share-table tbody tr .share-view-cell')?.textContent.trim(),
        firstPwd: document.querySelector('.share-table tbody tr .share-pwd-value')?.textContent.trim(),
      };
    })()`);
    assert.equal(shareMetrics.headerHeight, 48);
    assert.equal(shareMetrics.headerBg, "rgba(0, 0, 0, 0)");
    assert.equal(shareMetrics.rowHeight, 60);
    const dates = () => js("Array.from(document.querySelectorAll('.share-table td.share-time-cell'), el => el.textContent.trim())");
    const initialDates = await dates();
    assert.deepEqual(initialDates, ["2021-01-01", "2022-01-01", "-"]);
    assert.ok(await js("!!document.querySelector('.share-table [data-file-type=folder]')"));
    await js("document.querySelector('.share-time-cell button').click()");
    assert.deepEqual(await dates(), [initialDates[1], initialDates[0], "-"]);
    await js("document.querySelector('.share-time-cell button').click()");
    assert.equal(shareMetrics.tdBorderBottom, "0px");
    assert.equal(
      shareMetrics.notice,
      "链接分享(分享失败超过1年以上的链接记录将被自动清理)",
    );
    assert.equal(shareMetrics.summary, "已全部加载，共3个");
    assert.equal(shareMetrics.firstViews, "1617次");
    assert.equal(shareMetrics.firstPwd, "****");

    await fs.writeFile(
      path.join(output, "check-shares-list.png"),
      (await window.webContents.capturePage()).toPNG(),
    );

    const point = await js(`(() => {
      const r = document.querySelector('.share-table tbody tr').getBoundingClientRect();
      return { x: Math.round(r.left + 60), y: Math.round(r.top + r.height / 2) };
    })()`);
    window.webContents.sendInputEvent({ type: 'mouseMove', ...point });
    await waitFor("document.querySelector('.share-row-hover button').offsetWidth > 0", "share row actions visible");
    const actionBoxes = await js(`Array.from(document.querySelectorAll('.share-row-hover')[0].querySelectorAll('button'), button => {
      const r = button.getBoundingClientRect(), img = button.querySelector('img').getBoundingClientRect();
      return [r.width, r.height, img.width, img.height, img.top - r.top, r.bottom - img.bottom].map(Math.round);
    })`);
    assert.deepEqual(actionBoxes, [[28,28,16,16,6,6], [28,28,16,16,6,6]]);
    const actionsRect = await js(`(() => {
      const r = document.querySelector('.share-row-hover').getBoundingClientRect();
      return {x:Math.floor(r.x)-3, y:Math.floor(r.y)-3, width:Math.ceil(r.width)+6, height:Math.ceil(r.height)+6};
    })()`);
    await fs.writeFile(path.join(output, 'check-share-row-actions.png'), (await window.webContents.capturePage(actionsRect)).toPNG());

    const hiddenEye = await js("document.querySelector('.share-pwd-toggle img').src");
    // Toggle password reveal
    await js("document.querySelector('.share-pwd-toggle').click()");
    await waitFor(
      "document.querySelector('.share-table tbody tr .share-pwd-value')?.textContent.trim() === 'ab12'",
      "pwd revealed",
    );

    assert.notEqual(await js("document.querySelector('.share-pwd-toggle img').src"), hiddenEye);
    await js("document.querySelector('.share-table tbody tr:nth-child(2) .share-validity-btn').click()");
    await waitFor("document.querySelector('.share-expiry-menu img')?.getBoundingClientRect().width > 0", "expiry menu");
    assert.deepEqual(await js("Array.from(document.querySelectorAll('.share-expiry-menu .ant-dropdown-menu-item'), el => el.textContent.trim())"), ["1天有效", "3天有效", "7天有效", "30天有效", "永久有效"]);
    assert.equal(await js("document.querySelector('.share-expiry-menu img').parentElement.textContent.trim()"), "7天有效");
    await js("[...document.querySelectorAll('.share-expiry-menu .ant-dropdown-menu-item')].at(-1).click()");
    await waitFor("!document.querySelector('.share-validity-btn:disabled')", "expiry saved");
    const expireCall = calls.find((c) => c.endpoint === "/shares/expire");
    assert.ok(expireCall, "Expected /shares/expire call");
    assert.deepEqual(expireCall.payload, { share_ids: [1002], days: -1 });

    // Select first row -> verify official selected state (notice stays, right bar shows 复制链接/取消分享/导出链接, header shows 已选中1个文件/文件夹)
    await js(
      "document.querySelector('.share-table tbody tr:first-child').click()",
    );
    await waitFor(
      "!!document.querySelector('.share-batch-bar')",
      "share batch bar visible",
    );
    await delay(150);
    const selectedState = await js(`(() => {
      const notice = document.querySelector('.share-notice-text')?.textContent.trim();
      const heading = document.querySelector('.share-selected-heading')?.textContent.trim();
      const labels = [...document.querySelectorAll('.share-batch-bar button')].map(b => b.textContent.trim());
      const secondRowCheckOpacity = getComputedStyle(
        document.querySelector('.share-table tbody tr:nth-child(2) .check-cell .ant-checkbox-wrapper')
      ).opacity;
      return { notice, heading, labels, secondRowCheckOpacity };
    })()`);
    assert.equal(
      selectedState.notice,
      "链接分享(分享失败超过1年以上的链接记录将被自动清理)",
    );
    assert.equal(await js("document.querySelectorAll('.share-table tbody input:checked').length"), 1);
    assert.equal(await js("document.querySelector('.share-table tbody tr.selected .share-title-text').textContent.trim()"), "学习资料合集");
    assert.equal(selectedState.heading, "已选中1个文件/文件夹");
    assert.deepEqual(selectedState.labels, ["复制链接", "取消分享", "导出链接"]);
    assert.equal(selectedState.secondRowCheckOpacity, "0");

    await fs.writeFile(
      path.join(output, "check-shares-selected.png"),
      (await window.webContents.capturePage()).toPNG(),
    );

    const toggleSecond = () => js("document.querySelector('.share-table tbody tr:nth-child(2)').click()");
    await toggleSecond();
    assert.deepEqual(await js("Array.from(document.querySelectorAll('.share-batch-bar button'), b => b.textContent.trim())"), ["取消分享", "导出链接", "批量复制"]);
    assert.ok(await js("[...document.querySelectorAll('.share-batch-bar img')].length === 3 && [...document.querySelectorAll('.share-batch-bar img')].every(img => img.naturalWidth === 16)"));
    await toggleSecond();

    await js("Object.defineProperty(navigator.clipboard, 'writeText', {configurable:true, value: async text => {window.__shareCopy = text;}})");
    for (const fill of [false, true]) {
      await js("document.querySelector('.share-batch-bar button').click()");
      await waitFor("!!document.querySelector('.share-copy-modal .file-delete-confirm')", "copy choice");
      await js(`document.querySelector('.share-copy-modal .file-delete-${fill ? "confirm" : "cancel"}').click()`);
      assert.equal(await js("window.__shareCopy"), `链接:https://pan.baidu.com/s/1demoFolder${fill ? "?pwd=ab12" : ""} 提取码:ab12 复制这段内容后打开百度网盘手机App，操作更方便哦`);
    }
    await js("delete navigator.clipboard.writeText; delete window.__shareCopy");
    // Cancel confirmation modal geometry via batch bar
    await js(
      "[...document.querySelectorAll('.share-batch-bar button')].find(b => b.textContent.includes('取消分享')).click()",
    );
    await waitFor(
      "!!document.querySelector('.share-cancel-modal .ant-modal-content')?.getBoundingClientRect().width",
      "cancel share dialog visible",
    );
    await delay(450);
    const cancelRect = await js(`(() => {
      const el = document.querySelector('.share-cancel-modal .ant-modal-content');
      const r = el.getBoundingClientRect();
      return { width: Math.ceil(r.width), radius: getComputedStyle(el).borderRadius };
    })()`);
    assert.equal(cancelRect.width, 360);
    assert.equal(cancelRect.radius, "12px");
    await fs.writeFile(
      path.join(output, "check-shares-cancel-dialog.png"),
      (await window.webContents.capturePage()).toPNG(),
    );
    await js("document.querySelector('.share-cancel-modal .file-delete-cancel').click()");
    await waitFor(
      "!document.querySelector('.share-cancel-modal .ant-modal-content')?.getBoundingClientRect().width",
      "cancel dialog closed",
    );

    assert.ok(!calls.some(c => c.endpoint === '/shares/cancel'));
    await js("[...document.querySelectorAll('.share-batch-bar button')].find(b=>b.textContent.includes('取消分享')).click()");
    await waitFor("document.querySelector('.share-cancel-modal .file-delete-title')?.textContent.trim()==='确认取消分享'", "cancel title");
    assert.equal(await js("document.querySelector('.share-cancel-modal .file-delete-confirm').innerText.trim()"), "确定");
    await js("document.querySelector('.share-cancel-modal .file-delete-confirm').click()");
    await waitFor("!document.querySelector('.share-cancel-modal .ant-modal-content')?.getBoundingClientRect().width", "confirmation completed");
    assert.deepEqual(calls.filter(c=>c.endpoint==='/shares/cancel').map(c=>c.payload.share_ids), [[1001]]);

    if (sharesOnly) { console.log("Share page checks passed"); return; }

    // 2. 「转存和订阅」 -> 转存记录
    await js(
      "document.querySelector('[data-nav-tab=\"transfer-sync\"]').click()",
    );
    await waitFor(
      "document.querySelectorAll('.transfer-record-table tbody tr').length === 2",
      "transfer record rows rendered",
    );
    await delay(250);
    await fs.writeFile(
      path.join(output, "check-transfer-records.png"),
      (await window.webContents.capturePage()).toPNG(),
    );

    // Open New Transfer modal, test auto-extract URL + password & preview
    await js("document.querySelector('[data-action=\"new-transfer\"]').click()");
    await waitFor(
      "!!document.querySelector('.feature-dialog-modal .feature-modal-form')",
      "new transfer modal open",
    );
    await js(`(() => {
      const input = document.querySelector('.feature-dialog-modal input');
      const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set;
      setter.call(input, '链接: https://pan.baidu.com/s/1demoTest 提取码: ab12');
      input.dispatchEvent(new Event('input', { bubbles: true }));
    })()`);
    await delay(100);
    const extracted = await js(`(() => {
      const inputs = [...document.querySelectorAll('.feature-dialog-modal input')];
      return { url: inputs[0].value, pwd: inputs[1].value };
    })()`);
    assert.equal(extracted.url, "https://pan.baidu.com/s/1demoTest");
    assert.equal(extracted.pwd, "ab12");

    await js(
      "[...document.querySelectorAll('.feature-dialog-modal button')].find(b => b.textContent.includes('解析文件')).click()",
    );
    await waitFor(
      "document.querySelectorAll('.preview-share-item').length === 2",
      "preview files rendered",
    );
    await delay(200);
    await fs.writeFile(
      path.join(output, "check-transfer-modal.png"),
      (await window.webContents.capturePage()).toPNG(),
    );
    await js(
      "document.querySelector('.feature-dialog-modal .file-delete-confirm').click()",
    );
    await waitFor(
      "!document.querySelector('.feature-dialog-modal .feature-modal-form')?.getBoundingClientRect().width",
      "transfer modal closed",
    );
    const transferCall = calls.find(
      (c) => c.endpoint === "/transfers" && c.method === "POST",
    );
    assert.ok(transferCall, "Expected POST /transfers");
    assert.equal(
      transferCall.payload.share_url,
      "https://pan.baidu.com/s/1demoTest",
    );
    assert.equal(transferCall.payload.password, "ab12");

    // 3. 「转存和订阅」 -> 订阅管理
    await js("document.querySelector('[data-subtab=\"subscription\"]').click()");
    await waitFor(
      "document.querySelectorAll('.subscription-table tbody tr').length === 2",
      "subscription rows rendered",
    );
    await delay(250);
    await fs.writeFile(
      path.join(output, "check-subscriptions-list.png"),
      (await window.webContents.capturePage()).toPNG(),
    );

    // Trigger sync via inline action
    await js(
      "document.querySelector('.subscription-table tbody tr:first-child .primary-inline').click()",
    );
    await delay(200);
    assert.ok(
      calls.some((c) => c.endpoint.endsWith("/trigger")),
      "Expected subscription trigger call",
    );

    console.log("Shares & Transfer/Subscription UI checks passed");
  } finally {
    backend.readSharePage = origReadPage;
    backend.request = origRequest;
  }
};
