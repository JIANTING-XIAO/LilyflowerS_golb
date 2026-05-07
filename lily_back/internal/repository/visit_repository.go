package repository

import (
	"time"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type VisitRepository struct {
	db *gorm.DB
}

func NewVisitRepository(db *gorm.DB) *VisitRepository {
	return &VisitRepository{db: db}
}

func (r *VisitRepository) Create(log *model.VisitLog) error {
	return r.db.Create(log).Error
}

func (r *VisitRepository) CountDistinctVisitors() (int64, error) {
	var total int64
	err := r.db.Model(&model.VisitLog{}).Distinct("ip").Count(&total).Error
	return total, err
}

func (r *VisitRepository) CountTodayDistinctVisitors(day time.Time) (int64, error) {
	var total int64
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 0, 1)
	err := r.db.Model(&model.VisitLog{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Distinct("ip").
		Count(&total).Error
	return total, err
}

func (r *VisitRepository) DailyStats(days int) ([]dto.DailyVisitorStat, error) {
	if days <= 0 {
		days = 7
	}

	type row struct {
		Date           string
		UniqueVisitors int64
		RequestCount   int64
	}

	var rows []row
	start := time.Now().AddDate(0, 0, -(days - 1))
	err := r.db.Model(&model.VisitLog{}).
		Select("DATE(created_at) AS date, COUNT(DISTINCT ip) AS unique_visitors, COUNT(*) AS request_count").
		Where("created_at >= ?", time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())).
		Group("DATE(created_at)").
		Order("DATE(created_at) ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	byDate := make(map[string]row, len(rows))
	for _, item := range rows {
		byDate[item.Date] = item
	}

	stats := make([]dto.DailyVisitorStat, 0, days)
	for i := days - 1; i >= 0; i-- {
		day := time.Now().AddDate(0, 0, -i)
		key := day.Format("2006-01-02")
		if item, ok := byDate[key]; ok {
			stats = append(stats, dto.DailyVisitorStat{
				Date:           item.Date,
				UniqueVisitors: item.UniqueVisitors,
				RequestCount:   item.RequestCount,
			})
			continue
		}
		stats = append(stats, dto.DailyVisitorStat{
			Date:           key,
			UniqueVisitors: 0,
			RequestCount:   0,
		})
	}

	return stats, nil
}
