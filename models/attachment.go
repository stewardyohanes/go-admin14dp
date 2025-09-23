package models

type Attachment struct {
	BaseModel
	DataID      uint   `json:"data_id"`
	Key         string `json:"key"`
	FileName    string `json:"file_name"`
	FilePath    string `json:"file_path"`
	FileSize    int64  `json:"file_size"`
	MimeType    string `json:"mime_type"`
	Description string `json:"description"`
}

func (Attachment) TableName() string {
	return "attachments"
}

type LogActivity struct {
	BaseModel
	DataID      uint   `json:"data_id"`
	Key         string `json:"key"`
	Action      string `json:"action"`
	Description string `json:"description"`
	UserID      uint   `json:"user_id"`
	IPAddress   string `json:"ip_address"`
	UserAgent   string `json:"user_agent"`

	// Relationships
	User Member `json:"user" gorm:"foreignKey:UserID"`
}

func (LogActivity) TableName() string {
	return "log_activities"
}