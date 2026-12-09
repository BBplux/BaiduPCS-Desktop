const test = require("node:test");
const assert = require("node:assert/strict");
const { normalizePage } = require("../electron/share-records.cjs");

test("normalizePage maps whitelisted fields and drops unknown properties", () => {
  const result = normalizePage(
    {
      count: 25,
      nextpage: 2,
      list: [
        {
          shareId: 1001,
          typicalPath: "/学习资料/文档.pdf",
          fsIds: [11, 12],
          shortlink: "https://pan.baidu.com/s/1demo",
          status: 0,
          public: 0,
          typicalCategory: 4,
          ctime: 1700000000,
          opExpireDays: 7,
          oriExpiredType: 30,
          expiredType: 0,
          expiredTime: 86400,
          lastExpireTime: 1700086400,
          vCnt: 42,
          dCnt: 3,
          tCnt: 9,
          extraSecretField: "must-not-leak",
        },
      ],
    },
    1,
  );

  assert.equal(result.page, 1);
  assert.equal(result.total, 25);
  assert.equal(result.count, 1);
  assert.equal(result.has_more, true);
  assert.deepEqual(result.list, [
    {
      share_id: 1001,
      typical_path: "/学习资料/文档.pdf",
      fs_ids: [11, 12],
      shortlink: "https://pan.baidu.com/s/1demo",
      status: 0,
      public: 0,
      typical_category: 4,
      share_time: 1700000000,
      valid_days: 7,
      expired_type: 0,
      expired_time: 86400,
      last_expire_time: 1700086400,
      view_count: 42,
      download_count: 3,
      transfer_count: 9,
    },
  ]);
  assert.equal("extraSecretField" in result.list[0], false);
});

test("normalizePage deduplicates repeated shareId and falls back valid_days to oriExpiredType", () => {
  const result = normalizePage(
    {
      count: 2,
      nextpage: 0,
      list: [
        { shareId: 2001, typicalPath: "/a", oriExpiredType: 30, vCnt: 5 },
        { shareId: 2001, typicalPath: "/a-dup", oriExpiredType: 1, vCnt: 9 },
        { shareId: 2002, typicalPath: "/b", typicalCategory: -1 },
      ],
    },
    2,
  );

  assert.equal(result.count, 2);
  assert.equal(result.has_more, false);
  assert.equal(result.list[0].valid_days, 30);
  assert.equal(result.list[0].view_count, 5);
  assert.equal(result.list[1].typical_category, -1);
  assert.equal(result.list[1].valid_days, null);
});

test("normalizePage rejects invalid shareId and handles empty page", () => {
  assert.throws(
    () => normalizePage({ list: [{ shareId: 0 }] }, 1),
    /缺少有效标识/,
  );
  assert.throws(
    () => normalizePage({ list: [{ shareId: "bad" }] }, 1),
    /缺少有效标识/,
  );

  const empty = normalizePage({ count: 0, nextpage: 2, list: [] }, 1);
  assert.equal(empty.count, 0);
  assert.equal(empty.has_more, false);
});
