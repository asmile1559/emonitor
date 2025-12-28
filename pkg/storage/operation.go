package storage

import (
	"time"

	"github.com/asmile1559/emonitor/pkg/fetch"
	smodels "github.com/asmile1559/emonitor/pkg/storage/models"
	"gorm.io/gorm/clause"
)

func SavePowerUsageRecords(records []fetch.PowerUsageRecord) error {
	if len(records) == 0 {
		return nil
	}

	var models []smodels.PowerUsageModel
	for _, r := range records {
		models = append(models, smodels.PowerUsageModel{
			Money:   r.Money,
			Balance: r.Balance,
			RoomNo:  r.RoomNo,
			Rate:    r.Rate,
			Time:    r.Time,
			Energy:  r.Energy,
		})
	}

	result := DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "time"}},
		UpdateAll: true,
	}).Create(&models)

	return result.Error
}

func GetPowerUsageRecords(endDateStr string) ([]fetch.PowerUsageRecord, error) {
	var models []smodels.PowerUsageModel

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		return nil, err
	}
	year, month, day := endDate.Date()
	startDate := time.Date(year, month, day, 0, 0, 0, 0, endDate.Location()).AddDate(0, 0, -1)
	startDateStr := startDate.Format("2006-01-02")

	err = DB.Where("time >= ? AND time <= ?", startDateStr+" 21:00:00", endDateStr+" 23:59:59").
		Order("time asc").
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	var records []fetch.PowerUsageRecord
	for _, m := range models {
		records = append(records, fetch.PowerUsageRecord{
			Money:   m.Money,
			Balance: m.Balance,
			RoomNo:  m.RoomNo,
			Rate:    m.Rate,
			Time:    m.Time,
			Energy:  m.Energy,
		})
	}
	return records, nil
}

func GetAvailableDates() ([]string, error) {
	var dates []string
	err := DB.Model(&smodels.PowerUsageModel{}).Distinct("DATE(time)").Order("DATE(time) desc").Pluck("DATE(time)", &dates).Error
	if err != nil {
		return nil, err
	}
	return dates, nil
}

func SaveToken(id uint, token string, expiresAt time.Time) error {
	model := smodels.TokenModel{
		ID:        id,
		Token:     token,
		ExpiresAt: expiresAt,
	}

	result := DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		UpdateAll: true,
	}).Create(&model)
	return result.Error
}

func GetToken(id uint) (string, time.Time, error) {
	var model smodels.TokenModel
	err := DB.First(&model, id).Error
	if err != nil {
		return "", time.Time{}, err
	}
	return model.Token, model.ExpiresAt, nil
}
