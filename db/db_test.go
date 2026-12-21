package db

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) string {
	tmpDir, err := os.MkdirTemp("", "farm2bill_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	dbPath := filepath.Join(tmpDir, "test_pos.db")
	if err := InitDB(dbPath); err != nil {
		t.Fatalf("Failed to init test DB: %v", err)
	}
	return tmpDir
}

func TestBillCreationAndMultiRevision(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	// 1. Insert test product with 100 stock
	p := Product{
		ID:         "P_TEST_01",
		Category:   "Oil",
		CategoryTa: "எண்ணெய்",
		NameEn:     "Groundnut Oil 1L",
		NameTa:     "கடலை எண்ணெய் 1L",
		Price:      150.0,
		MRP:        160.0,
		Stock:      100.0,
		GSTPct:     5.0,
		Unit:       "Ltr",
	}
	if err := SaveProduct(p); err != nil {
		t.Fatalf("Failed to save product: %v", err)
	}

	// 2. Create bill with duplicate SKUs in cart (e.g. user scanned barcode twice: 2 + 3 = 5 items)
	billNo, err := NextBillSeq("FPO", "26-27")
	if err != nil {
		t.Fatalf("Failed to get bill no: %v", err)
	}

	bill := Bill{
		ID:     GenID("b"),
		BillNo: billNo,
		Date:   "2026-10-22",
		Customer: Customer{
			Name:  "Kavitha",
			Phone: "9000000000",
			State: "Tamil Nadu",
		},
		Items: []BillItem{
			{ProductID: p.ID, NameEn: p.NameEn, Qty: 2, Price: 150.0, Amount: 300.0, GSTPct: 5.0},
			{ProductID: p.ID, NameEn: p.NameEn, Qty: 3, Price: 150.0, Amount: 450.0, GSTPct: 5.0},
		},
		Subtotal:   750.0,
		GrandTotal: 750.0,
		Paid:       750.0,
		PayMode:    "Cash",
	}

	created, err := CreateBill(bill)
	if err != nil {
		t.Fatalf("Failed to create bill with duplicate cart items: %v", err)
	}

	// Stock should now be 100 - 5 = 95
	pCheck, err := GetProductByID(p.ID)
	if err != nil {
		t.Fatalf("Failed to get product: %v", err)
	}
	if pCheck.Stock != 95.0 {
		t.Errorf("Expected product stock 95.0, got %.2f", pCheck.Stock)
	}

	// 3. First update on bill: change qty to 10
	created.Items = []BillItem{
		{ProductID: p.ID, NameEn: p.NameEn, Qty: 10, Price: 150.0, Amount: 1500.0, GSTPct: 5.0},
	}
	created.Subtotal = 1500.0
	created.GrandTotal = 1500.0
	created.Paid = 1500.0

	upd1, err := UpdateBill(created)
	if err != nil {
		t.Fatalf("First UpdateBill failed: %v", err)
	}

	pCheck, _ = GetProductByID(p.ID)
	// Stock: 95 was before update. Reversing 5 restored to 100, then deducting 10 gives 90
	if pCheck.Stock != 90.0 {
		t.Errorf("Expected product stock 90.0 after first update, got %.2f", pCheck.Stock)
	}

	// 4. SECOND update on the SAME bill (This used to crash with PRIMARY KEY constraint on sm_upd_%s_%d!)
	upd1.Items = []BillItem{
		{ProductID: p.ID, NameEn: p.NameEn, Qty: 4, Price: 150.0, Amount: 600.0, GSTPct: 5.0},
	}
	upd1.Subtotal = 600.0
	upd1.GrandTotal = 600.0
	upd1.Paid = 600.0

	_, err = UpdateBill(upd1)
	if err != nil {
		t.Fatalf("CRITICAL BUG: Second UpdateBill failed with: %v", err)
	}

	pCheck, _ = GetProductByID(p.ID)
	// Reversing 10 restored to 100, deducting 4 gives 96
	if pCheck.Stock != 96.0 {
		t.Errorf("Expected product stock 96.0 after second update, got %.2f", pCheck.Stock)
	}

	// 5. Cancel bill - stock should restore to 100
	if err := CancelBill(created.ID); err != nil {
		t.Fatalf("CancelBill failed: %v", err)
	}

	pCheck, _ = GetProductByID(p.ID)
	if pCheck.Stock != 100.0 {
		t.Errorf("Expected product stock restored to 100.0 after cancel, got %.2f", pCheck.Stock)
	}
}

func TestSettingsPreservePin(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	// Save custom PIN
	s, err := GetSettings()
	if err != nil {
		t.Fatalf("Failed to get initial settings: %v", err)
	}
	s.MasterPin = "9876"
	if err := SaveSettings(s); err != nil {
		t.Fatalf("Failed to save settings: %v", err)
	}

	if GetMasterPin() != "9876" {
		t.Errorf("Expected master PIN '9876', got '%s'", GetMasterPin())
	}

	// Save settings with empty MasterPin (e.g. from staff terminal update)
	s2, _ := GetSettings()
	s2.MasterPin = ""
	if err := SaveSettings(s2); err != nil {
		t.Fatalf("Failed to save settings with empty PIN: %v", err)
	}

	// PIN should STILL be "9876", not wiped or reset to "1234"
	if GetMasterPin() != "9876" {
		t.Errorf("Expected master PIN preserved as '9876', got '%s'", GetMasterPin())
	}
}

func TestAutoDailyBackupAndCloseDB(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	// Trigger online VACUUM INTO auto backup
	backupPath, err := AutoDailyBackup(14)
	if err != nil {
		t.Fatalf("AutoDailyBackup failed: %v", err)
	}
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("Expected backup file to exist at %s, got: %v", backupPath, err)
	}

	// Verify close flushes WAL cleanly
	if err := CloseDB(); err != nil {
		t.Fatalf("CloseDB failed: %v", err)
	}
}

func TestAutoPeriodicBackupAndRetention(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	backupDir := filepath.Join(tmpDir, "backups")
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		t.Fatalf("mkdir backups failed: %v", err)
	}

	oldFile := filepath.Join(backupDir, "pos_auto_20200101_000000.db")
	recentFile := filepath.Join(backupDir, "pos_auto_20261219_120000.db")
	_ = os.WriteFile(oldFile, []byte("old"), 0644)
	_ = os.WriteFile(recentFile, []byte("recent"), 0644)

	oldTime := time.Now().Add(-7 * time.Hour)
	recentTime := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(oldFile, oldTime, oldTime)
	_ = os.Chtimes(recentFile, recentTime, recentTime)

	latestPath, err := AutoPeriodicBackup(AutoBackupRetention)
	if err != nil {
		t.Fatalf("AutoPeriodicBackup failed: %v", err)
	}
	if _, err := os.Stat(latestPath); err != nil {
		t.Fatalf("Expected latest backup to exist at %s: %v", latestPath, err)
	}
	if _, err := os.Stat(recentFile); err != nil {
		t.Fatalf("Expected recent (<6h) backup to be kept, got: %v", err)
	}
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("Expected old (>6h) backup to be deleted, still exists: %s", oldFile)
	}
}

func TestInsufficientStockRejection(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	p := Product{
		ID:       "P_LOW",
		NameEn:   "Test Item",
		Price:    100.0,
		Stock:    2.0, // Only 2 in stock
		Category: "Test",
	}
	_ = SaveProduct(p)

	// Try to bill 5
	billNo, _ := NextBillSeq("FPO", "26-27")
	bill := Bill{
		ID:     GenID("b"),
		BillNo: billNo,
		Customer: Customer{
			Name:  "Customer",
			Phone: "9000000000",
		},
		Items: []BillItem{
			{ProductID: p.ID, NameEn: p.NameEn, Qty: 5, Price: 100.0, Amount: 500.0},
		},
		Subtotal:   500.0,
		GrandTotal: 500.0,
		Paid:       500.0,
	}

	_, err := CreateBill(bill)
	if err == nil {
		t.Error("Expected error when requesting more stock than available, got nil")
	}
}

func TestNextReturnSeqPersistence(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	// Simulate missing return_seq row in meta (migrated DB scenario)
	if _, err := DB.Exec("DELETE FROM meta WHERE key = 'return_seq'"); err != nil {
		t.Fatalf("Failed to delete return_seq: %v", err)
	}

	r1, err := NextReturnSeq("CN", "2026-27")
	if err != nil {
		t.Fatalf("NextReturnSeq #1 failed: %v", err)
	}
	if r1 != "CN/2026-27/0001" {
		t.Errorf("Expected CN/2026-27/0001, got %s", r1)
	}

	// Next call must increment to 0002 even with empty returns table
	r2, err := NextReturnSeq("CN", "2026-27")
	if err != nil {
		t.Fatalf("NextReturnSeq #2 failed: %v", err)
	}
	if r2 != "CN/2026-27/0002" {
		t.Errorf("Expected CN/2026-27/0002 (persisted in meta), got %s", r2)
	}
}

func TestBlankBarcodeMultipleProductsAndNoSeqGap(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	// Two distinct products with blank barcodes must both succeed (stored as NULL, not "")
	p1 := Product{ID: "nb1", NameEn: "No Barcode 1", Barcode: "", Price: 50, Stock: 2, Category: "Test"}
	p2 := Product{ID: "nb2", NameEn: "No Barcode 2", Barcode: "   ", Price: 60, Stock: 10, Category: "Test"}
	if err := SaveProduct(p1); err != nil {
		t.Fatalf("SaveProduct p1 blank barcode failed: %v", err)
	}
	if err := SaveProduct(p2); err != nil {
		t.Fatalf("SaveProduct p2 blank barcode failed: %v", err)
	}

	// Failed CreateBillWithSeq must NOT consume a sequential GST invoice number
	badBill := Bill{
		ID:       GenID("b"),
		Date:     "2026-12-20",
		Customer: Customer{Name: "Test", Phone: "9000000000"},
		Items:    []BillItem{{ProductID: "nb1", NameEn: "No Barcode 1", Qty: 99, Price: 50, Amount: 4950}},
	}
	if _, err := CreateBillWithSeq(badBill, "FPO", "2026-27"); err == nil {
		t.Fatal("expected insufficient stock error")
	}

	goodBill := Bill{
		ID:       GenID("b"),
		Date:     "2026-12-20",
		Customer: Customer{Name: "Test", Phone: "9000000000"},
		Items:    []BillItem{{ProductID: "nb1", NameEn: "No Barcode 1", Qty: 1, Price: 50, Amount: 50}},
	}
	saved, err := CreateBillWithSeq(goodBill, "FPO", "2026-27")
	if err != nil {
		t.Fatalf("CreateBillWithSeq good bill failed: %v", err)
	}
	if saved.BillNo != "FPO/2026-27/0001" {
		t.Fatalf("expected first valid bill to keep 0001 (no skipped seq), got %s", saved.BillNo)
	}
}

func TestCancelLatestBillReusesNumber(t *testing.T) {
	tmpDir := setupTestDB(t)
	defer os.RemoveAll(tmpDir)

	p := Product{ID: "cr1", NameEn: "Oil 1L", Price: 100, Stock: 20, Category: "Test"}
	if err := SaveProduct(p); err != nil {
		t.Fatalf("SaveProduct: %v", err)
	}

	makeBill := func() Bill {
		b, err := CreateBillWithSeq(Bill{
			ID:       GenID("b"),
			Date:     "2026-12-21",
			Customer: Customer{Name: "Test", Phone: "9000000000"},
			Items:    []BillItem{{ProductID: "cr1", NameEn: "Oil 1L", Qty: 1, Price: 100, Amount: 100}},
		}, "FPO", "2026-27")
		if err != nil {
			t.Fatalf("CreateBillWithSeq: %v", err)
		}
		return b
	}

	b1 := makeBill() // 0001
	b2 := makeBill() // 0002
	if b1.BillNo != "FPO/2026-27/0001" || b2.BillNo != "FPO/2026-27/0002" {
		t.Fatalf("unexpected initial bills: %s, %s", b1.BillNo, b2.BillNo)
	}

	// Cancel latest bill (0002) -> next bill must reuse 0002
	if err := CancelBill(b2.ID); err != nil {
		t.Fatalf("CancelBill latest: %v", err)
	}
	b2Again := makeBill()
	if b2Again.BillNo != "FPO/2026-27/0002" {
		t.Fatalf("expected cancelled latest bill number 0002 to be reused, got %s", b2Again.BillNo)
	}

	// Cancel older bill (0001) while 0002 exists -> next bill must NOT drop back to 0001
	if err := CancelBill(b1.ID); err != nil {
		t.Fatalf("CancelBill older: %v", err)
	}
	b3 := makeBill()
	if b3.BillNo != "FPO/2026-27/0003" {
		t.Fatalf("expected next bill after cancelling older bill to be 0003, got %s", b3.BillNo)
	}
}
