package finance

import (
	"citramascoweb-backend/internal/dto"
	"mime/multipart"
	"time"

	"github.com/xuri/excelize/v2"
)

// GetAllCOA returns all chart of account records from the repository.
func (s *financeService) GetAllCOA() ([]ChartOfAccount, error) {
	return s.repo.GetAllCOA()
}

// GetCOAByCode retrieves a single chart of account record matching the given code.
func (s *financeService) GetCOAByCode(code string) (*ChartOfAccount, error) {
	return s.repo.GetCOAByCode(code)
}

// CreateCOA constructs and persists a new chart of account entry from req.
func (s *financeService) CreateCOA(req *dto.CreateCOARequest) (*ChartOfAccount, error) {
	coa := &ChartOfAccount{
		Code:      req.Code,
		Name:      req.Name,
		Type:      req.Type,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateCOA(coa); err != nil {
		return nil, err
	}
	return coa, nil
}

// UpdateCOA updates non-empty name and type fields on the chart of account identified by code.
func (s *financeService) UpdateCOA(code string, req *dto.UpdateCOARequest) error {
	coa := &ChartOfAccount{
		UpdatedAt: time.Now(),
	}
	if req.Name != "" {
		coa.Name = req.Name
	}
	if req.Type != "" {
		coa.Type = req.Type
	}
	return s.repo.UpdateCOA(coa, code)
}

// DeleteCOA deletes the chart of account record identified by code.
func (s *financeService) DeleteCOA(code string) error {
	return s.repo.DeleteCOA(code)
}

// ImportCOA parses the first sheet of an uploaded Excel file (skipping the header row and rows with fewer than 3 columns or empty code) and bulk upserts chart of account records.
func (s *financeService) ImportCOA(file multipart.File) error {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return err
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		sheetName = "Sheet1"
	}

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return err
	}

	var coas []ChartOfAccount
	for i, row := range rows {
		if i == 0 || len(row) < 3 {
			continue
		}
		code, name, accType := row[0], row[1], row[2]
		if code == "" {
			continue
		}
		var parentCode *string
		if len(row) >= 4 && row[3] != "" {
			pc := row[3]
			parentCode = &pc
		}
		coas = append(coas, ChartOfAccount{
			Code:       code,
			Name:       name,
			Type:       accType,
			ParentCode: parentCode,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		})
	}

	if len(coas) > 0 {
		return s.repo.BulkUpsertCOA(coas)
	}
	return nil
}
