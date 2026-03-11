CREATE DATABASE IF NOT EXISTS zesty DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE zesty;

-- 1. 系统用户表（保持不变）
CREATE TABLE sys_users (
                           id INT AUTO_INCREMENT PRIMARY KEY COMMENT '用户唯一ID',
                           username VARCHAR(50) NOT NULL UNIQUE COMMENT '登录账号',
                           password VARCHAR(255) NOT NULL COMMENT '登录密码哈希',
                           role ENUM('admin','user') NOT NULL DEFAULT 'user' COMMENT '角色：admin管理员/user普通用户',
                           created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                           updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统用户表';

-- 2. 新增：用例集表（树形结构管理用例）
CREATE TABLE test_suites (
                             id INT AUTO_INCREMENT PRIMARY KEY COMMENT '用例集自增ID',
                             suite_id VARCHAR(50) NOT NULL UNIQUE COMMENT '用例集业务ID',
                             user_id INT NOT NULL COMMENT '创建人ID（数据隔离）',
                             suite_name VARCHAR(200) NOT NULL COMMENT '用例集/模块名称',
                             parent_suite_id VARCHAR(50) DEFAULT NULL COMMENT '父用例集ID，NULL为根目录（支持多级）',
                             description TEXT COMMENT '用例集描述',
                             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                             updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                             INDEX idx_user_id (user_id),
                             INDEX idx_parent_suite (parent_suite_id),
                             CONSTRAINT fk_suites_user
                                 FOREIGN KEY (user_id) REFERENCES sys_users(id)
                                     ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用例集表（树形目录）';

-- 3. 测试用例表（增加 suite_id 关联）
CREATE TABLE test_cases (
                            id INT AUTO_INCREMENT PRIMARY KEY COMMENT '用例自增ID',
                            case_id VARCHAR(50) NOT NULL UNIQUE COMMENT '用例业务ID',
                            user_id INT NOT NULL COMMENT '创建人ID',
                            suite_id VARCHAR(50) DEFAULT NULL COMMENT '所属用例集ID',
                            case_name VARCHAR(200) NOT NULL COMMENT '用例名称',
                            test_category VARCHAR(30) NOT NULL DEFAULT '人工功能测试' COMMENT '测试大类：人工/接口自动化/UI自动化',
                            case_type VARCHAR(30) NOT NULL COMMENT '用例类型：正常/边界/异常/回归',
                            priority ENUM('P0','P1','P2') NOT NULL COMMENT '优先级',
                            is_public TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否共享',
                            case_content JSON NOT NULL COMMENT '前置条件/测试步骤/预期结果',
                            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                            INDEX idx_user_id (user_id),
                            INDEX idx_suite_id (suite_id),
                            INDEX idx_priority (priority),
                            CONSTRAINT fk_cases_user
                                FOREIGN KEY (user_id) REFERENCES sys_users(id)
                                    ON UPDATE CASCADE ON DELETE RESTRICT,
                            CONSTRAINT fk_cases_suite
                                FOREIGN KEY (suite_id) REFERENCES test_suites(suite_id)
                                    ON UPDATE CASCADE ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='测试用例主表';

-- 4. 测试任务表（增加执行策略和环境）
CREATE TABLE test_tasks (
                            id INT AUTO_INCREMENT PRIMARY KEY COMMENT '任务自增ID',
                            task_id VARCHAR(50) NOT NULL UNIQUE COMMENT '任务业务ID',
                            user_id INT NOT NULL COMMENT '创建人ID',
                            task_name VARCHAR(200) NOT NULL COMMENT '任务名称',
                            task_status ENUM('pending','running','completed','failed','canceled') NOT NULL DEFAULT 'pending' COMMENT '任务状态',
                            execute_strategy ENUM('sequential','concurrent') NOT NULL DEFAULT 'sequential' COMMENT '执行策略：顺序/并发',
                            environment VARCHAR(50) DEFAULT NULL COMMENT '测试环境：dev/staging/prod',
                            task_log TEXT COMMENT '任务整体日志',
                            task_result_json JSON COMMENT '任务结构化结果',
                            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                            INDEX idx_user_id (user_id),
                            INDEX idx_task_status (task_status),
                            CONSTRAINT fk_tasks_user
                                FOREIGN KEY (user_id) REFERENCES sys_users(id)
                                    ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='测试任务表';

-- 5. 任务-用例关联表（保持核心关联）
CREATE TABLE test_task_case_relations (
                                          id INT AUTO_INCREMENT PRIMARY KEY COMMENT '关联自增ID',
                                          task_id VARCHAR(50) NOT NULL COMMENT '任务业务ID',
                                          case_id VARCHAR(50) NOT NULL COMMENT '用例业务ID',
                                          execute_order INT NOT NULL DEFAULT 0 COMMENT '用例执行顺序',
                                          UNIQUE KEY uk_task_case (task_id, case_id),
                                          INDEX idx_task_id (task_id),
                                          CONSTRAINT fk_rel_task
                                              FOREIGN KEY (task_id) REFERENCES test_tasks(task_id)
                                                  ON UPDATE CASCADE ON DELETE CASCADE,
                                          CONSTRAINT fk_rel_case
                                              FOREIGN KEY (case_id) REFERENCES test_cases(case_id)
                                                  ON UPDATE CASCADE ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='任务-用例关联表';

-- 6. 用例执行记录表（保持不变）
CREATE TABLE test_case_executions (
                                      id INT AUTO_INCREMENT PRIMARY KEY COMMENT '执行记录自增ID',
                                      execute_id VARCHAR(50) NOT NULL UNIQUE COMMENT '执行记录业务ID',
                                      task_id VARCHAR(50) NOT NULL COMMENT '任务业务ID',
                                      case_id VARCHAR(50) NOT NULL COMMENT '用例业务ID',
                                      executor_id INT NOT NULL COMMENT '执行人ID',
                                      actual_result TEXT COMMENT '实际执行结果',
                                      execute_log TEXT COMMENT '执行日志',
                                      execute_result_json JSON COMMENT '结构化执行结果',
                                      execute_status ENUM('pending','passed','failed','blocked','skipped') NOT NULL DEFAULT 'pending' COMMENT '执行状态',
                                      created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                      INDEX idx_task_id (task_id),
                                      INDEX idx_case_id (case_id),
                                      INDEX idx_execute_status (execute_status),
                                      CONSTRAINT fk_exec_task
                                          FOREIGN KEY (task_id) REFERENCES test_tasks(task_id)
                                              ON UPDATE CASCADE ON DELETE RESTRICT,
                                      CONSTRAINT fk_exec_case
                                          FOREIGN KEY (case_id) REFERENCES test_cases(case_id)
                                              ON UPDATE CASCADE ON DELETE RESTRICT,
                                      CONSTRAINT fk_exec_user
                                          FOREIGN KEY (executor_id) REFERENCES sys_users(id)
                                              ON UPDATE CASCADE ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用例执行记录表';


ALTER TABLE test_suites
    ADD COLUMN is_public TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否共享：1共享/0私有'
        AFTER description;

ALTER TABLE sys_users AUTO_INCREMENT = 10000000;