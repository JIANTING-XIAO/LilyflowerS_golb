package model

type VisitLog struct {
	BaseModel
	IP        string `gorm:"size:64;not null;index"`
	Path      string `gorm:"size:255;not null;index"`
	Method    string `gorm:"size:16;not null"`
	UserAgent string `gorm:"size:255"`
}

func (VisitLog) TableName() string {
	return "visit_logs"
}
