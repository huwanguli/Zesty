package mysql

import (
	"zesty/logger"
	"zesty/model"
)

// CheckTaskExist 检查任务是否存在
func CheckTaskExist(taskID string) (bool, error) {
	sqlStr := `SELECT COUNT(task_id) FROM test_tasks WHERE task_id = ?`
	var count int
	if err := db.Get(&count, sqlStr, taskID); err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddTask 添加任务，包括将任务信息写入test_tasks表和将任务与用例的关联信息写入test_task_case_relations表（使用事务保证数据一致性）
func AddTask(p *model.ParamTask) error {
	var exist bool
	var err error
	if exist, err = CheckTaskExist(p.TaskID); err != nil {
		logger.L().Error("CheckTaskExist failed", "error", err)
		return err
	}
	if exist {
		logger.L().Error("task already exists", "task_id", p.TaskID)
		return ErrorTaskExist
	}
	// 使用事务将任务信息和任务与用例的关联信息一起写入数据库，保证数据的一致性
	tx, err := db.Begin()
	if err != nil {
		logger.L().Error("begin transaction failed", "error", err)
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()
	// 先将任务信息写入test_tasks表
	sqlStr1 := `INSERT INTO test_tasks(task_id, user_id, task_name, execute_strategy, environment) VALUES (?, ?, ?, ?, ?)`
	rs, err := tx.Exec(sqlStr1, p.TaskID, p.UserID, p.TaskName, p.ExecuteStrategy, p.Environment)
	if err != nil {
		return err
	}
	n, err := rs.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrorInsertTask
	}

	// 将任务与用例关联起来
	for _, caseID := range p.Cases {
		sqlStr2 := `INSERT INTO test_task_case_relations (task_id, case_id) VALUES (?, ?)`
		rs, err := tx.Exec(sqlStr2, p.TaskID, caseID)
		if err != nil {
			return err
		}
		n, err := rs.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrorInsertTaskCaseRelation
		}
	}
	return nil
}
