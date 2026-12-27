package db

import (
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

// largeTransactionThresholdInCents is the amount above which a transaction is
// surfaced in Report.LargeTransactions.
const largeTransactionThresholdInCents int64 = 10000

type OwnerTotal struct {
	OwnerID       uuid.UUID `json:"ownerId"`
	OwnerName     string    `json:"ownerName"`
	AmountInCents int64     `json:"amountInCents"`
}

type DailyTotal struct {
	Date          string `json:"date"`
	AmountInCents int64  `json:"amountInCents"`
}

type CategoryTotal struct {
	CategoryID    uuid.UUID `json:"categoryId"`
	CategoryName  string    `json:"categoryName"`
	AmountInCents int64     `json:"amountInCents"`
}

type Report struct {
	StartDate                 string          `json:"startDate"`
	EndDate                   string          `json:"endDate"`
	TotalSpentInCents         int64           `json:"totalSpentInCents"`  // DEBIT only
	TotalIncomeInCents        int64           `json:"totalIncomeInCents"` // CREDIT only
	TransactionCount          int             `json:"transactionCount"`
	TopSpender                *OwnerTotal     `json:"topSpender"` // nil when there is no DEBIT spend
	OwnerTotals               []OwnerTotal    `json:"ownerTotals"`
	DailyTotals               []DailyTotal    `json:"dailyTotals"`
	Transactions              []Transaction   `json:"transactions"`
	CategoryTotals            []CategoryTotal `json:"categoryTotals"`
	AverageTransactionInCents int64           `json:"averageTransactionInCents"`
	LargeTransactions         []Transaction   `json:"largeTransactions"`
}

// GetReport fetches every transaction whose CreatedAt falls within the inclusive
// [startDate, endDate] day range and aggregates it into a Report. The end day is
// fully included via a half-open upper bound (endDate + 1 day).
func GetReport(startDate, endDate time.Time) (*Report, error) {
	var transactions []Transaction

	res := db.Preload("TransactionCategory").Preload("Owners").
		Where("created_at >= ? AND created_at < ?", startDate, endDate.AddDate(0, 0, 1)).
		Order("created_at asc").
		Find(&transactions)
	if res.Error != nil {
		return nil, errors.New("error fetching transactions for report")
	}

	return buildReport(transactions, startDate, endDate), nil
}

// buildReport computes every report metric from an already-fetched slice of
// transactions. It performs no database access so it can be unit-tested directly.
//
// Spending metrics (total spent, per-owner, per-day, per-category, top spender)
// count DEBIT transactions only; CREDIT transactions are summed separately as
// income. A transaction's amount is split evenly across its owners; integer
// division means per-owner totals may trail TotalSpentInCents by a few cents on
// uneven splits, and a DEBIT with no owners contributes to the total but to no
// owner.
func buildReport(transactions []Transaction, startDate, endDate time.Time) *Report {
	report := &Report{
		StartDate:         startDate.Format(dateLayout),
		EndDate:           endDate.Format(dateLayout),
		TransactionCount:  len(transactions),
		Transactions:      transactions,
		OwnerTotals:       []OwnerTotal{},
		DailyTotals:       []DailyTotal{},
		CategoryTotals:    []CategoryTotal{},
		LargeTransactions: []Transaction{},
	}

	ownerAmounts := map[uuid.UUID]int64{}
	ownerNames := map[uuid.UUID]string{}
	dailyAmounts := map[string]int64{}
	categoryAmounts := map[uuid.UUID]int64{}
	categoryNames := map[uuid.UUID]string{}

	var totalAmountInCents int64

	for _, t := range transactions {
		totalAmountInCents += t.AmountInCents

		if t.AmountInCents > largeTransactionThresholdInCents {
			report.LargeTransactions = append(report.LargeTransactions, t)
		}

		if t.TransactionType == Credit {
			report.TotalIncomeInCents += t.AmountInCents
			continue
		}

		// DEBIT == spending.
		report.TotalSpentInCents += t.AmountInCents

		dailyAmounts[t.CreatedAt.Format(dateLayout)] += t.AmountInCents

		categoryAmounts[t.TransactionCategoryID] += t.AmountInCents
		categoryNames[t.TransactionCategoryID] = t.TransactionCategory.CategoryName

		if len(t.Owners) > 0 {
			share := t.AmountInCents / int64(len(t.Owners))
			for _, o := range t.Owners {
				ownerAmounts[o.OwnerID] += share
				ownerNames[o.OwnerID] = o.OwnerName
			}
		}
	}

	for id, amount := range ownerAmounts {
		report.OwnerTotals = append(report.OwnerTotals, OwnerTotal{
			OwnerID:       id,
			OwnerName:     ownerNames[id],
			AmountInCents: amount,
		})
	}
	sort.Slice(report.OwnerTotals, func(i, j int) bool {
		if report.OwnerTotals[i].AmountInCents != report.OwnerTotals[j].AmountInCents {
			return report.OwnerTotals[i].AmountInCents > report.OwnerTotals[j].AmountInCents
		}
		return report.OwnerTotals[i].OwnerName < report.OwnerTotals[j].OwnerName
	})
	if len(report.OwnerTotals) > 0 {
		top := report.OwnerTotals[0]
		report.TopSpender = &top
	}

	for day, amount := range dailyAmounts {
		report.DailyTotals = append(report.DailyTotals, DailyTotal{Date: day, AmountInCents: amount})
	}
	sort.Slice(report.DailyTotals, func(i, j int) bool {
		return report.DailyTotals[i].Date < report.DailyTotals[j].Date
	})

	for id, amount := range categoryAmounts {
		report.CategoryTotals = append(report.CategoryTotals, CategoryTotal{
			CategoryID:    id,
			CategoryName:  categoryNames[id],
			AmountInCents: amount,
		})
	}
	sort.Slice(report.CategoryTotals, func(i, j int) bool {
		if report.CategoryTotals[i].AmountInCents != report.CategoryTotals[j].AmountInCents {
			return report.CategoryTotals[i].AmountInCents > report.CategoryTotals[j].AmountInCents
		}
		return report.CategoryTotals[i].CategoryName < report.CategoryTotals[j].CategoryName
	})

	if report.TransactionCount > 0 {
		report.AverageTransactionInCents = totalAmountInCents / int64(report.TransactionCount)
	}

	return report
}
