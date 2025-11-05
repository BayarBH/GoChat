package ctrl

import (
	"hello/args"
	"hello/service"
	"hello/util"
	"net/http"
	"strconv"
)

// TransferMoney 转账接口
func TransferMoney(w http.ResponseWriter, req *http.Request) {
	var arg args.TransferArgs
	util.Bind(req, &arg)

	// 调用服务层进行转账
	transaction, err := service.TransferMoney(arg.Senderid, arg.Receiverid, arg.Amount, arg.Memo)
	if err != nil {
		util.RespFail(w, err.Error())
	} else {
		util.RespOk(w, transaction, "转账成功")
	}
}

// GetBalance 获取余额接口
func GetBalance(w http.ResponseWriter, req *http.Request) {
	// 从URL参数获取用户ID
	userid := req.FormValue("userid")
	if userid == "" {
		util.RespFail(w, "userid is required")
		return
	}

	uid, err := strconv.ParseInt(userid, 10, 64)
	if err != nil {
		util.RespFail(w, "invalid userid")
		return
	}

	// 获取余额
	balance, err := service.GetUserBalance(uid)
	if err != nil {
		util.RespFail(w, err.Error())
	} else {
		result := map[string]interface{}{
			"userid":  uid,
			"balance": balance,
		}
		util.RespOk(w, result, "")
	}
}

// GetTransactionHistory 获取交易历史接口
func GetTransactionHistory(w http.ResponseWriter, req *http.Request) {
	// 从URL参数获取用户ID
	userid := req.FormValue("userid")
	if userid == "" {
		util.RespFail(w, "userid is required")
		return
	}

	uid, err := strconv.ParseInt(userid, 10, 64)
	if err != nil {
		util.RespFail(w, "invalid userid")
		return
	}

	// 获取分页参数
	page := 1
	pagesize := 20
	if pageStr := req.FormValue("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pagesizeStr := req.FormValue("pagesize"); pagesizeStr != "" {
		if ps, err := strconv.Atoi(pagesizeStr); err == nil && ps > 0 && ps <= 100 {
			pagesize = ps
		}
	}

	// 获取交易历史
	transactions, total, err := service.GetTransactionHistory(uid, page, pagesize)
	if err != nil {
		util.RespFail(w, err.Error())
	} else {
		util.RespOkList(w, transactions, int(total))
	}
}

// AddBalance 充值接口(仅用于测试)
func AddBalance(w http.ResponseWriter, req *http.Request) {
	var arg args.AddBalanceArgs
	util.Bind(req, &arg)

	err := service.AddBalance(arg.Userid, arg.Amount)
	if err != nil {
		util.RespFail(w, err.Error())
	} else {
		balance, _ := service.GetUserBalance(arg.Userid)
		result := map[string]interface{}{
			"userid":  arg.Userid,
			"balance": balance,
		}
		util.RespOk(w, result, "充值成功")
	}
}
