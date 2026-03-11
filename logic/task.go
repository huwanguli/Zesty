package logic

import (
	"zesty/dao/mysql"
	"zesty/logger"
	"zesty/model"
)

func AddTask(p *model.ParamTask) error {
	// 查看是否是 Suite
	if p.IsSuite {
		// 将SuiteID列表转换为CaseID列表
		cases, err := mysql.GetCasesBySuiteIDs(p.Suite)
		if err != nil {
			logger.L().Error("GetCasesBySuiteIDs failed", "error", err)
			return err
		}
		p.Cases = cases
	}

	// 将任务信息写入数据库
	if err := mysql.AddTask(p); err != nil {
		return err
	}
	return nil
}
