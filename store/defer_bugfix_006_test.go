package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/tea-fermentation-control-service/domain"
)

// TestPersistFailureLeavesNoTempFiles 持久化失败后数据目录不得残留临时文件。
func TestPersistFailureLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	// 目标路径是目录，os.Rename 必然失败，触发持久化失败路径。
	target := filepath.Join(dir, "data.json")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	st := NewMemoryStore(target, false)
	ctx := context.Background()
	b := &domain.FermentBatch{
		ID: "b1", BatchNo: "B1", RoomID: "R1", TeaGrade: "特级",
		InputAmount: 100, Status: domain.BatchStatusInput,
	}
	if err := st.CreateBatch(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := st.Persist(ctx); err == nil {
		t.Fatal("目标为目录时持久化应失败")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Fatalf("持久化失败后残留临时文件：%s", e.Name())
		}
	}
}
