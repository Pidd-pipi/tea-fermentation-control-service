package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/tea-fermentation-control-service/domain"
)

func newTestStore(t *testing.T) *MemoryStore {
	t.Helper()
	return NewMemoryStore("", false)
}

func TestBatchStoreCRUD(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	b := &domain.FermentBatch{
		ID: "b1", BatchNo: "B1", RoomID: "R1", TeaGrade: "特级",
		InputAmount: 100, Status: domain.BatchStatusInput,
	}
	if err := st.CreateBatch(ctx, b); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetBatch(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	if got.BatchNo != "B1" {
		t.Errorf("读取批次错误：%s", got.BatchNo)
	}

	// 房间索引
	active, err := st.FindActiveByRoom(ctx, "R1")
	if err != nil || active == nil {
		t.Fatalf("应找到进行中批次：%v", err)
	}

	// 完成批次后房间索引应清空
	b.Status = domain.BatchStatusCompleted
	if err := st.UpdateBatch(ctx, b); err != nil {
		t.Fatal(err)
	}
	active, err = st.FindActiveByRoom(ctx, "R1")
	if err != nil || active != nil {
		t.Fatalf("完成后不应有进行中批次：%v", err)
	}

	// 重复创建冲突
	if err := st.CreateBatch(ctx, b); err == nil {
		t.Error("重复创建应冲突")
	}
}

func TestCurveNameUniqueness(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	c1 := &domain.Curve{ID: "c1", Name: "标准曲线", TeaType: "红茶"}
	c2 := &domain.Curve{ID: "c2", Name: "标准曲线", TeaType: "乌龙茶"}
	if err := st.CreateCurve(ctx, c1); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateCurve(ctx, c2); err == nil {
		t.Error("同名曲线应冲突")
	}
	byName, err := st.GetCurveByName(ctx, "标准曲线")
	if err != nil || byName == nil || byName.ID != "c1" {
		t.Errorf("按名称查询失败：%v %v", byName, err)
	}
}

func TestPersistenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "data.json")
	ctx := context.Background()

	st := NewMemoryStore(file, true)
	b := &domain.FermentBatch{
		ID: "b1", BatchNo: "B1", RoomID: "R1", TeaGrade: "特级",
		InputAmount: 100, Status: domain.BatchStatusFermenting,
	}
	if err := st.CreateBatch(ctx, b); err != nil {
		t.Fatal(err)
	}
	r := &domain.EnvReading{
		ID: "r1", BatchID: "b1", RoomID: "R1",
		Temperature: 30, Humidity: 88, Timestamp: st.Now(),
	}
	if err := st.CreateReading(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(file); err != nil {
		t.Fatalf("持久化文件未生成：%v", err)
	}

	// 重新加载
	st2 := NewMemoryStore(file, false)
	if err := st2.Load(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := st2.GetBatch(ctx, "b1")
	if err != nil || got == nil {
		t.Fatalf("加载后批次缺失：%v", err)
	}
	readings, err := st2.ListReadingsByBatch(ctx, "b1")
	if err != nil || len(readings) != 1 {
		t.Fatalf("加载后读数缺失：%v", err)
	}
	active, err := st2.FindActiveByRoom(ctx, "R1")
	if err != nil || active == nil {
		t.Fatalf("加载后房间索引未重建：%v", err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	st := NewMemoryStore(filepath.Join(t.TempDir(), "nope.json"), false)
	if err := st.Load(context.Background()); err != nil {
		t.Fatalf("文件不存在应视为首次启动：%v", err)
	}
}

func TestSeedDefaultCurves(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	n, err := st.SeedDefaultCurves(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("应写入 3 条默认曲线，得到 %d", n)
	}
	n2, err := st.SeedDefaultCurves(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if n2 != 0 {
		t.Errorf("二次播种应跳过，得到 %d", n2)
	}
	list, _ := st.ListCurves(ctx)
	for _, c := range list {
		if c.TargetPoints <= 0 {
			t.Errorf("曲线 %s 目标积分应为正数", c.Name)
		}
	}
}

func TestAlertFilter(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	now := st.Now()
	a1 := domain.NewDeviationAlert("b1", "R1", domain.DeviationTemperature, "temp", now)
	a1.ID = "a1"
	a2 := domain.NewDeviationAlert("b1", "R1", domain.DeviationHumidity, "hum", now)
	a2.ID = "a2"
	if err := st.CreateAlert(ctx, a1); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateAlert(ctx, a2); err != nil {
		t.Fatal(err)
	}
	// 按状态过滤
	open, err := st.ListAlerts(ctx, AlertFilter{Status: "open"})
	if err != nil || len(open) != 2 {
		t.Fatalf("open 过滤错误：%d %v", len(open), err)
	}
	// 处置后过滤
	a1.Status = domain.AlertStatusResolved
	if err := st.UpdateAlert(ctx, a1); err != nil {
		t.Fatal(err)
	}
	open, _ = st.ListAlerts(ctx, AlertFilter{Status: "open"})
	if len(open) != 1 {
		t.Errorf("处置后 open 应为 1 条，得到 %d", len(open))
	}
	// 最近告警索引
	recent, err := st.RecentAlertByBatchAndType(ctx, "b1", domain.DeviationTemperature)
	if err != nil || recent == nil || recent.ID != "a1" {
		t.Errorf("最近告警索引错误：%v %v", recent, err)
	}
}

func TestListCurvesDeterministicOrder(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	now := st.Now()
	// 同批写入、CreatedAt 相同的曲线，排序必须以 ID 决胜，保持稳定。
	names := []string{"曲线B", "曲线A", "曲线C"}
	for i, n := range names {
		c := &domain.Curve{
			ID: "c" + string(rune('0'+i)), Name: n, TeaType: "测试",
			TargetTempMin: 20, TargetTempMax: 30,
			TargetHumidityMin: 70, TargetHumidityMax: 90,
			TargetDurationMin: 60, TargetDurationMax: 120,
			TempWeight: 1, HumidityWeight: 1, CreatedAt: now, UpdatedAt: now,
		}
		if err := st.CreateCurve(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	// 多次读取，顺序必须一致且按 ID 升序。
	first := []string{}
	for i := 0; i < 5; i++ {
		list, err := st.ListCurves(ctx)
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, c := range list {
			got = append(got, c.ID)
		}
		if i == 0 {
			first = got
			continue
		}
		if strings.Join(got, ",") != strings.Join(first, ",") {
			t.Fatalf("曲线列表顺序不稳定：%v vs %v", got, first)
		}
	}
	if len(first) != 3 || first[0] != "c0" || first[2] != "c2" {
		t.Errorf("曲线应按 ID 升序（c0,c1,c2）：%v", first)
	}
}
