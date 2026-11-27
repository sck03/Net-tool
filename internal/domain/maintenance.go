package domain

type StorageStats struct {
	DatabaseBytes    int64          `json:"databaseBytes"`
	ReclaimableBytes int64          `json:"reclaimableBytes"`
	RecordBytes      int64          `json:"recordBytes"`
	Records          map[string]int `json:"records"`
}

type MaintenanceResult struct {
	Before  StorageStats   `json:"before"`
	After   StorageStats   `json:"after"`
	Deleted map[string]int `json:"deleted"`
}
