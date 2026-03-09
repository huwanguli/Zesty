CREATE DATABASE IF NOT EXISTS zesty DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE zesty;

CREATE TABLE sys_users (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '用户唯一ID',
    username VARCHAR(50) NOT NULL UNIQUE COMMENT '登录账号',
    password VARCHAR(255) NOT NULL COMMENT '登录密码哈希',
    role ENUM('admin','user') NOT NULL DEFAULT 'user' COMMENT '角色：admin管理员/user普通用户',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统用户表';

CREATE TABLE test_cases (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '用例自增ID',
    case_id VARCHAR(50) NOT NULL UNIQUE COMMENT '用例业务ID',
    user_id INT NOT NULL COMMENT '创建人ID（数据隔离）',
    case_name VARCHAR(200) NOT NULL COMMENT '用例名称',
    test_category VARCHAR(30) NOT NULL DEFAULT '人工功能测试' COMMENT '测试执行大类：人工功能测试/接口自动化/UI自动化/游戏专项测试',
    case_type VARCHAR(30) NOT NULL COMMENT '用例类型：正常/边界/异常/回归',
    module VARCHAR(50) NOT NULL COMMENT '所属模块/玩法',
    priority ENUM('P0','P1','P2') NOT NULL COMMENT '优先级：P0/P1/P2',
    is_public TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否共享：1共享/0私有',
    case_content JSON NOT NULL COMMENT '核心：JSON存前置条件precondition、测试步骤test_steps、预期结果expected_result',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_user_id (user_id),
    INDEX idx_case_type (case_type),
    INDEX idx_module (module),
    INDEX idx_test_category (test_category),
    INDEX idx_priority (priority),
    INDEX idx_user_category_priority (user_id, test_category, priority),
    CONSTRAINT fk_test_cases_user
        FOREIGN KEY (user_id) REFERENCES sys_users(id)
        ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='测试用例主表';

CREATE TABLE test_tasks (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '任务自增ID',
    task_id VARCHAR(50) NOT NULL UNIQUE COMMENT '任务业务ID',
    user_id INT NOT NULL COMMENT '创建人ID',
    task_name VARCHAR(200) NOT NULL COMMENT '任务名称',
    task_status ENUM('pending','running','completed','failed','canceled')
        NOT NULL DEFAULT 'pending' COMMENT '任务状态',
    task_log TEXT COMMENT 'Task整体日志（长文本）',
    task_result_json JSON COMMENT 'Task结构化整体结果（JSON，执行端生成）',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_user_id (user_id),
    INDEX idx_task_status (task_status),
    INDEX idx_user_status_created (user_id, task_status, created_at),
    CONSTRAINT fk_test_tasks_user
        FOREIGN KEY (user_id) REFERENCES sys_users(id)
        ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='测试任务表';

CREATE TABLE test_task_case_relations (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '关联自增ID',
    task_id VARCHAR(50) NOT NULL COMMENT '任务业务ID',
    case_id VARCHAR(50) NOT NULL COMMENT '用例业务ID',
    execute_order INT NOT NULL DEFAULT 0 COMMENT '用例执行顺序',
    UNIQUE KEY uk_task_case (task_id, case_id),
    INDEX idx_task_id (task_id),
    CONSTRAINT fk_rel_task_bid
        FOREIGN KEY (task_id) REFERENCES test_tasks(task_id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT fk_rel_case_bid
        FOREIGN KEY (case_id) REFERENCES test_cases(case_id)
        ON UPDATE CASCADE ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='任务-用例关联表';

CREATE TABLE test_case_executions (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '执行记录自增ID',
    execute_id VARCHAR(50) NOT NULL UNIQUE COMMENT '执行记录业务ID',
    task_id VARCHAR(50) NOT NULL COMMENT '任务业务ID',
    case_id VARCHAR(50) NOT NULL COMMENT '用例业务ID',
    executor_id INT NOT NULL COMMENT '执行人ID',
    actual_result TEXT COMMENT '实际执行结果',
    execute_log TEXT COMMENT '执行日志（长文本）',
    execute_result_json JSON COMMENT '结构化执行结果（JSON）',
    execute_status ENUM('pending','passed','failed','blocked','skipped')
        NOT NULL DEFAULT 'pending' COMMENT '执行状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_task_id (task_id),
    INDEX idx_case_id (case_id),
    INDEX idx_execute_status (execute_status),
    INDEX idx_executor_id (executor_id),
    INDEX idx_task_status_created (task_id, execute_status, created_at),
    CONSTRAINT fk_exec_task_bid
        FOREIGN KEY (task_id) REFERENCES test_tasks(task_id)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_exec_case_bid
        FOREIGN KEY (case_id) REFERENCES test_cases(case_id)
        ON UPDATE CASCADE ON DELETE RESTRICT,
    CONSTRAINT fk_exec_user
        FOREIGN KEY (executor_id) REFERENCES sys_users(id)
        ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用例执行记录表';
