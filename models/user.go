package models

type User struct {
	id          int64  `gorm:"PrimaryKey" json:"id"`
	NamaLengkap string `gorm:"varchar(300)" json:"nama_lengkap"`
	Username    string `gorm:"varchar(500)" json:"username"`
	Password    string `gorm:"varchar(500)" json:"password"`
}
