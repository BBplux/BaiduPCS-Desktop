package pcs

import "testing"

func TestNormalizeSharePage(t *testing.T) {
	dCnt := int64(3)
	tCnt := int64(9)
	res, err := NormalizeSharePage(rawSharePageResp{
		Count:    25,
		NextPage: 2,
		List: []rawShareRecord{
			{
				ShareID:         1001,
				TypicalPath:     "/资料/架构.pdf",
				FsIDs:           []int64{11, 12},
				Shortlink:       "https://pan.baidu.com/s/1demo",
				TypicalCategory: 4,
				Ctime:           1700000000,
				OpExpireDays:    7,
				OriExpiredType:  30,
				VCnt:            42,
				DCnt:            &dCnt,
				TCnt:            &tCnt,
			},
			{
				ShareID:        1001, // duplicate
				TypicalPath:    "/dup",
				OriExpiredType: 1,
			},
			{
				ShareID:        1002,
				TypicalPath:    "/合集",
				OriExpiredType: 30,
			},
		},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 2 || res.Total != 25 || !res.HasMore {
		t.Fatalf("unexpected page meta: %+v", res)
	}
	if res.List[0].ValidDays == nil || *res.List[0].ValidDays != 7 {
		t.Fatalf("expected valid_days=7, got %+v", res.List[0].ValidDays)
	}
	if res.List[1].ValidDays == nil || *res.List[1].ValidDays != 30 {
		t.Fatalf("expected fallback valid_days=30, got %+v", res.List[1].ValidDays)
	}
}

func TestNormalizeSharePageRejectsInvalidID(t *testing.T) {
	if _, err := NormalizeSharePage(rawSharePageResp{
		List: []rawShareRecord{{ShareID: 0}},
	}, 1); err == nil {
		t.Fatalf("expected error on invalid shareId")
	}
}

func TestParseCookieString(t *testing.T) {
	bduss, stoken, baiduid, _ := ParseCookieString("BAIDUID=aaa; BDUSS=bbb; STOKEN=ccc")
	if bduss != "bbb" || stoken != "ccc" || baiduid != "aaa" {
		t.Fatalf("unexpected parsed cookies: %q %q %q", bduss, stoken, baiduid)
	}
	b2, _, _, c2 := ParseCookieString("raw-bduss-only")
	if b2 != "raw-bduss-only" || c2 != "BDUSS=raw-bduss-only" {
		t.Fatalf("unexpected bare BDUSS parse: %q %q", b2, c2)
	}
}
