package args

// TransferArgs 转账请求参数
type TransferArgs struct {
	Senderid   int64   `json:"senderid" form:"senderid"`       // 发送方用户ID
	Receiverid int64   `json:"receiverid" form:"receiverid"`   // 接收方用户ID
	Amount     float64 `json:"amount" form:"amount"`           // 转账金额
	Memo       string  `json:"memo" form:"memo"`               // 备注信息
}

// AddBalanceArgs 充值请求参数(仅用于测试)
type AddBalanceArgs struct {
	Userid int64   `json:"userid" form:"userid"`   // 用户ID
	Amount float64 `json:"amount" form:"amount"`   // 充值金额
}
