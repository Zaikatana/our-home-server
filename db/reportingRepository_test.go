package db

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildReport_Empty(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)

	report := buildReport(nil, start, end)

	if report.StartDate != "2026-01-01" || report.EndDate != "2026-01-31" {
		t.Errorf("dates: got %s..%s", report.StartDate, report.EndDate)
	}
	if report.TransactionCount != 0 {
		t.Errorf("transactionCount: got %d, want 0", report.TransactionCount)
	}
	if report.TotalSpentInCents != 0 || report.TotalIncomeInCents != 0 {
		t.Errorf("totals: got spent=%d income=%d, want 0/0", report.TotalSpentInCents, report.TotalIncomeInCents)
	}
	if report.AverageTransactionInCents != 0 {
		t.Errorf("average: got %d, want 0", report.AverageTransactionInCents)
	}
	if report.TopSpender != nil {
		t.Errorf("topSpender: got %+v, want nil", report.TopSpender)
	}
	// Slices should be non-nil so they marshal to [] rather than null.
	if report.OwnerTotals == nil || report.DailyTotals == nil || report.CategoryTotals == nil || report.LargeTransactions == nil {
		t.Errorf("expected non-nil empty slices, got %+v", report)
	}
}

func TestBuildReport_Aggregations(t *testing.T) {
	alice := Owner{OwnerID: uuid.New(), OwnerName: "Alice"}
	bob := Owner{OwnerID: uuid.New(), OwnerName: "Bob"}

	groceries := TransactionCategory{TransactionCategoryID: uuid.New(), CategoryName: "Groceries"}
	rent := TransactionCategory{TransactionCategoryID: uuid.New(), CategoryName: "Rent"}

	day5 := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	day10 := time.Date(2026, 1, 10, 8, 30, 0, 0, time.UTC)

	t1 := Transaction{ // DEBIT 9000, shared -> 4500 each
		TransactionID: uuid.New(), AmountInCents: 9000, TransactionType: Debit,
		TransactionCategoryID: groceries.TransactionCategoryID, TransactionCategory: groceries,
		Owners: []Owner{alice, bob}, CreatedAt: day5,
	}
	t2 := Transaction{ // DEBIT 6000, Alice only
		TransactionID: uuid.New(), AmountInCents: 6000, TransactionType: Debit,
		TransactionCategoryID: groceries.TransactionCategoryID, TransactionCategory: groceries,
		Owners: []Owner{alice}, CreatedAt: day5,
	}
	t3 := Transaction{ // CREDIT 5000 -> income, not spending
		TransactionID: uuid.New(), AmountInCents: 5000, TransactionType: Credit,
		TransactionCategoryID: rent.TransactionCategoryID, TransactionCategory: rent,
		Owners: []Owner{bob}, CreatedAt: day10,
	}
	t4 := Transaction{ // DEBIT 20000, shared -> 10000 each; large (>10000)
		TransactionID: uuid.New(), AmountInCents: 20000, TransactionType: Debit,
		TransactionCategoryID: rent.TransactionCategoryID, TransactionCategory: rent,
		Owners: []Owner{alice, bob}, CreatedAt: day10,
	}

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	report := buildReport([]Transaction{t1, t2, t3, t4}, start, end)

	if report.TransactionCount != 4 {
		t.Errorf("transactionCount: got %d, want 4", report.TransactionCount)
	}
	if report.TotalSpentInCents != 35000 {
		t.Errorf("totalSpent: got %d, want 35000", report.TotalSpentInCents)
	}
	if report.TotalIncomeInCents != 5000 {
		t.Errorf("totalIncome: got %d, want 5000", report.TotalIncomeInCents)
	}
	if report.AverageTransactionInCents != 10000 { // (9000+6000+5000+20000)/4
		t.Errorf("average: got %d, want 10000", report.AverageTransactionInCents)
	}

	// Owner totals (even split): Alice 4500+6000+10000=20500, Bob 4500+10000=14500
	if len(report.OwnerTotals) != 2 {
		t.Fatalf("ownerTotals length: got %d, want 2", len(report.OwnerTotals))
	}
	if report.OwnerTotals[0].OwnerName != "Alice" || report.OwnerTotals[0].AmountInCents != 20500 {
		t.Errorf("ownerTotals[0]: got %+v, want Alice/20500", report.OwnerTotals[0])
	}
	if report.OwnerTotals[1].OwnerName != "Bob" || report.OwnerTotals[1].AmountInCents != 14500 {
		t.Errorf("ownerTotals[1]: got %+v, want Bob/14500", report.OwnerTotals[1])
	}
	if report.TopSpender == nil || report.TopSpender.OwnerName != "Alice" || report.TopSpender.AmountInCents != 20500 {
		t.Errorf("topSpender: got %+v, want Alice/20500", report.TopSpender)
	}

	// Per-owner spending reconciles to total spent (no rounding loss here).
	var ownerSum int64
	for _, o := range report.OwnerTotals {
		ownerSum += o.AmountInCents
	}
	if ownerSum != report.TotalSpentInCents {
		t.Errorf("owner totals sum %d != totalSpent %d", ownerSum, report.TotalSpentInCents)
	}

	// Daily totals (DEBIT only), ascending: 01-05 -> 15000, 01-10 -> 20000
	if len(report.DailyTotals) != 2 {
		t.Fatalf("dailyTotals length: got %d, want 2", len(report.DailyTotals))
	}
	if report.DailyTotals[0].Date != "2026-01-05" || report.DailyTotals[0].AmountInCents != 15000 {
		t.Errorf("dailyTotals[0]: got %+v, want 2026-01-05/15000", report.DailyTotals[0])
	}
	if report.DailyTotals[1].Date != "2026-01-10" || report.DailyTotals[1].AmountInCents != 20000 {
		t.Errorf("dailyTotals[1]: got %+v, want 2026-01-10/20000", report.DailyTotals[1])
	}

	// Category totals (DEBIT only), desc by amount: Rent 20000, Groceries 15000
	if len(report.CategoryTotals) != 2 {
		t.Fatalf("categoryTotals length: got %d, want 2", len(report.CategoryTotals))
	}
	if report.CategoryTotals[0].CategoryName != "Rent" || report.CategoryTotals[0].AmountInCents != 20000 {
		t.Errorf("categoryTotals[0]: got %+v, want Rent/20000", report.CategoryTotals[0])
	}
	if report.CategoryTotals[1].CategoryName != "Groceries" || report.CategoryTotals[1].AmountInCents != 15000 {
		t.Errorf("categoryTotals[1]: got %+v, want Groceries/15000", report.CategoryTotals[1])
	}

	// Large transactions: only t4 (20000 > 10000)
	if len(report.LargeTransactions) != 1 || report.LargeTransactions[0].TransactionID != t4.TransactionID {
		t.Errorf("largeTransactions: got %+v, want [t4]", report.LargeTransactions)
	}
}

func TestBuildReport_DebitWithNoOwners(t *testing.T) {
	cat := TransactionCategory{TransactionCategoryID: uuid.New(), CategoryName: "Misc"}
	txn := Transaction{
		TransactionID: uuid.New(), AmountInCents: 3000, TransactionType: Debit,
		TransactionCategoryID: cat.TransactionCategoryID, TransactionCategory: cat,
		Owners: nil, CreatedAt: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC),
	}

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	report := buildReport([]Transaction{txn}, start, start)

	if report.TotalSpentInCents != 3000 {
		t.Errorf("totalSpent: got %d, want 3000", report.TotalSpentInCents)
	}
	// Counts toward the total but is attributed to no owner.
	if len(report.OwnerTotals) != 0 || report.TopSpender != nil {
		t.Errorf("expected no owner attribution, got ownerTotals=%+v topSpender=%+v", report.OwnerTotals, report.TopSpender)
	}
}
