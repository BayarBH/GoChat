package model

import "time"

const (
	TRANSACTION_STATUS_SUCCESS = "success"
	TRANSACTION_STATUS_FAILED  = "failed"
	TRANSACTION_STATUS_PENDING = "pending"
)

type Transaction struct {
	// 交易ID
	Id         int64     `xorm:"pk autoincr bigint(20)" form:"id" json:"id"`
	Senderid   int64     `xorm:"bigint(20) index" form:"senderid" json:"senderid"`       // 发送方用户ID
	Receiverid int64     `xorm:"bigint(20) index" form:"receiverid" json:"receiverid"`   // 接收方用户ID
	Amount     float64   `xorm:"decimal(18,2)" form:"amount" json:"amount"`              // 转账金额
	Status     string    `xorm:"varchar(20)" form:"status" json:"status"`                // 交易状态
	Memo       string    `xorm:"varchar(200)" form:"memo" json:"memo"`                   // 备注信息
	Createat   time.Time `xorm:"datetime" form:"createat" json:"createat"`               // 创建时间
}
