package inventory

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"time"

	"github.com/google/uuid"
)

// StockIn increases an item's stock by req.Quantity (must be > 0), updates the item stock,
// and records a stock-in transaction attributed to actor.
func (s *inventoryService) StockIn(id string, req *dto.StockInRequest, actor string) error {
	item, err := s.repo.GetItemById(id)
	if err != nil {
		return err
	}
	if req.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	newStock := item.CurrentStock + req.Quantity
	_ = s.repo.UpdateItemStock(id, newStock)

	tx := &InventoryTransaction{
		Id:           uuid.New().String(),
		ItemId:       item.Id,
		Type:         TransactionTypeStockIn,
		Quantity:     req.Quantity,
		BalanceAfter: newStock,
		Reference:    req.Reference,
		Note:         req.Note,
		CreatedBy:    actor,
		CreatedAt:    time.Now(),
	}
	return s.repo.CreateTransaction(tx)
}

// Usage decreases an item's stock by req.Quantity (must be > 0 and <= current stock),
// updates the item stock, and records a usage transaction attributed to actor.
func (s *inventoryService) Usage(id string, req *dto.UsageRequest, actor string) error {
	item, err := s.repo.GetItemById(id)
	if err != nil {
		return err
	}
	if req.Quantity <= 0 {
		return errors.New("quantity should be greater than zero")
	}
	if item.CurrentStock < req.Quantity {
		return errors.New("insufficient stock for this item")
	}

	newStock := item.CurrentStock - req.Quantity
	_ = s.repo.UpdateItemStock(id, newStock)

	tx := &InventoryTransaction{
		Id:           uuid.New().String(),
		ItemId:       item.Id,
		Type:         TransactionTypeUsage,
		Quantity:     req.Quantity,
		BalanceAfter: newStock,
		Reference:    req.Reference,
		Note:         req.Note,
		CreatedBy:    actor,
		CreatedAt:    time.Now(),
	}
	return s.repo.CreateTransaction(tx)
}

// StockTake records a physical stock count for req.ItemId (ActualStock must be >= 0),
// reconciles CurrentStock to ActualStock, and records an adjustment transaction if variance != 0.
func (s *inventoryService) StockTake(req *dto.StockTakeRequest, actor string) error {
	item, err := s.repo.GetItemById(req.ItemId)
	if err != nil {
		return err
	}
	if req.ActualStock < 0 {
		return errors.New("actual stock cannot be negative")
	}

	systemStock := item.CurrentStock
	variance := req.ActualStock - systemStock

	st := &InventoryStockTake{
		Id:          uuid.New().String(),
		ItemId:      item.Id,
		SystemStock: systemStock,
		ActualStock: req.ActualStock,
		Variance:    variance,
		Note:        req.Note,
		CheckedBy:   actor,
		CreatedAt:   time.Now(),
	}
	if err := s.repo.CreateStockTake(st); err != nil {
		return err
	}

	_ = s.repo.UpdateItemStock(item.Id, req.ActualStock)

	// Record the difference as an adjustment transaction
	if variance != 0 {
		txType := TransactionTypeAdjust
		tx := &InventoryTransaction{
			Id:           uuid.New().String(),
			ItemId:       item.Id,
			Type:         txType,
			Quantity:     variance,
			BalanceAfter: req.ActualStock,
			Reference:    "STOCK-TAKE",
			Note:         req.Note,
			CreatedBy:    actor,
			CreatedAt:    time.Now(),
		}
		_ = s.repo.CreateTransaction(tx)
	}

	return nil
}

// ListTransactions returns inventory transactions within the optional [from, to] range.
func (s *inventoryService) ListTransactions(from time.Time, to time.Time) ([]InventoryTransaction, error) {
	return s.repo.GetTransactions(from, to)
}

// Report computes opening stock, stock-in, usage, closing stock, and low-stock flags for
// every inventory item over the [from, to] transaction window.
func (s *inventoryService) Report(from time.Time, to time.Time) (*dto.ReportResponse, error) {
	items, err := s.repo.GetItems()
	if err != nil {
		return nil, err
	}
	txs, err := s.repo.GetTransactions(from, to)
	if err != nil {
		return nil, err
	}

	stockInByItem := map[string]int{}
	usageByItem := map[string]int{}
	firstTxAt := map[string]time.Time{}

	for _, tx := range txs {
		key := tx.ItemId
		switch tx.Type {
		case TransactionTypeStockIn:
			stockInByItem[key] += tx.Quantity
		case TransactionTypeUsage:
			usageByItem[key] += tx.Quantity
		}
		if t, ok := firstTxAt[key]; !ok || tx.CreatedAt.Before(t) {
			firstTxAt[key] = tx.CreatedAt
		}
	}

	summary := make([]dto.InventoryReportItem, 0, len(items))
	lowStock := make([]dto.InventoryReportItem, 0)

	for _, item := range items {
		opening := item.CurrentStock - stockInByItem[item.Id] + usageByItem[item.Id]
		if opening < 0 {
			opening = 0
		}
		row := dto.InventoryReportItem{
			Item: dto.InventoryItemReport{
				Id:           item.Id,
				Name:         item.Name,
				Category:     item.Category,
				Unit:         item.Unit,
				ReorderLevel: item.ReorderLevel,
			},
			OpeningStock: opening,
			StockIn:      stockInByItem[item.Id],
			Usage:        usageByItem[item.Id],
			ClosingStock: item.CurrentStock,
		}

		row.IsLowStock = item.ReorderLevel > 0 && item.CurrentStock <= item.ReorderLevel
		summary = append(summary, row)
		if row.IsLowStock {
			lowStock = append(lowStock, row)
		}
	}

	return &dto.ReportResponse{
		From:     from,
		To:       to,
		Summary:  summary,
		LowStock: lowStock,
	}, nil
}
