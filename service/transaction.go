package service

import (
	"errors"
	"fmt"
	"hello/model"
	"time"
)

// TransferMoney 转账功能 - 使用数据库事务确保原子性
func TransferMoney(senderid, receiverid int64, amount float64, memo string) (*model.Transaction, error) {
	// 参数验证
	if senderid <= 0 || receiverid <= 0 {
		return nil, errors.New("invalid user id")
	}
	if amount <= 0 {
		return nil, errors.New("transfer amount must be greater than 0")
	}
	if senderid == receiverid {
		return nil, errors.New("cannot transfer money to yourself")
	}

	// 开启数据库事务
	session := DbEngin.NewSession()
	defer session.Close()

	err := session.Begin()
	if err != nil {
		return nil, err
	}

	// 查询发送方用户
	sender := &model.User{}
	has, err := session.ID(senderid).Get(sender)
	if err != nil {
		session.Rollback()
		return nil, err
	}
	if !has {
		session.Rollback()
		return nil, errors.New("sender not found")
	}

	// 检查发送方余额
	if sender.Balance < amount {
		session.Rollback()
		return nil, errors.New("insufficient balance")
	}

	// 查询接收方用户
	receiver := &model.User{}
	has, err = session.ID(receiverid).Get(receiver)
	if err != nil {
		session.Rollback()
		return nil, err
	}
	if !has {
		session.Rollback()
		return nil, errors.New("receiver not found")
	}

	// 扣减发送方余额
	sender.Balance -= amount
	_, err = session.ID(senderid).Cols("balance").Update(sender)
	if err != nil {
		session.Rollback()
		return nil, err
	}

	// 增加接收方余额
	receiver.Balance += amount
	_, err = session.ID(receiverid).Cols("balance").Update(receiver)
	if err != nil {
		session.Rollback()
		return nil, err
	}

	// 创建交易记录
	transaction := &model.Transaction{
		Senderid:   senderid,
		Receiverid: receiverid,
		Amount:     amount,
		Status:     model.TRANSACTION_STATUS_SUCCESS,
		Memo:       memo,
		Createat:   time.Now(),
	}
	_, err = session.Insert(transaction)
	if err != nil {
		session.Rollback()
		return nil, err
	}

	// 提交事务
	err = session.Commit()
	if err != nil {
		return nil, err
	}

	return transaction, nil
}

// GetUserBalance 获取用户余额
func GetUserBalance(userid int64) (float64, error) {
	user := &model.User{}
	has, err := DbEngin.ID(userid).Get(user)
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, errors.New("user not found")
	}
	return user.Balance, nil
}

// GetTransactionHistory 获取用户交易记录
func GetTransactionHistory(userid int64, page, pagesize int) ([]map[string]interface{}, int64, error) {
	if page < 1 {
		page = 1
	}
	if pagesize < 1 || pagesize > 100 {
		pagesize = 20
	}

	transactions := make([]model.Transaction, 0)

	// 查询发送或接收的交易记录
	err := DbEngin.Where("senderid = ? OR receiverid = ?", userid, userid).
		Desc("createat").
		Limit(pagesize, (page-1)*pagesize).
		Find(&transactions)

	if err != nil {
		return nil, 0, err
	}

	// 统计总数
	total, err := DbEngin.Where("senderid = ? OR receiverid = ?", userid, userid).
		Count(&model.Transaction{})
	if err != nil {
		return nil, 0, err
	}

	// 填充用户信息
	result := make([]map[string]interface{}, 0)
	for _, trans := range transactions {
		item := map[string]interface{}{
			"id":         trans.Id,
			"senderid":   trans.Senderid,
			"receiverid": trans.Receiverid,
			"amount":     trans.Amount,
			"status":     trans.Status,
			"memo":       trans.Memo,
			"createat":   trans.Createat,
		}

		// 判断是收入还是支出
		if trans.Senderid == userid {
			item["type"] = "sent"
			// 获取接收方信息
			receiver := &model.User{}
			has, _ := DbEngin.ID(trans.Receiverid).Get(receiver)
			if has {
				item["other_user"] = map[string]interface{}{
					"id":       receiver.Id,
					"nickname": receiver.Nickname,
					"avatar":   receiver.Avatar,
				}
			}
		} else {
			item["type"] = "received"
			// 获取发送方信息
			sender := &model.User{}
			has, _ := DbEngin.ID(trans.Senderid).Get(sender)
			if has {
				item["other_user"] = map[string]interface{}{
					"id":       sender.Id,
					"nickname": sender.Nickname,
					"avatar":   sender.Avatar,
				}
			}
		}

		result = append(result, item)
	}

	return result, total, nil
}

// AddBalance 为用户充值(仅用于测试)
func AddBalance(userid int64, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	user := &model.User{}
	has, err := DbEngin.ID(userid).Get(user)
	if err != nil {
		return err
	}
	if !has {
		return errors.New("user not found")
	}

	user.Balance += amount
	_, err = DbEngin.ID(userid).Cols("balance").Update(user)
	if err != nil {
		return err
	}

	fmt.Printf("Added %.2f to user %d, new balance: %.2f\n", amount, userid, user.Balance)
	return nil
}
