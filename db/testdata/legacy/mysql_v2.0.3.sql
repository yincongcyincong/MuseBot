CREATE TABLE IF NOT EXISTS users (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          user_id varchar(100) NOT NULL DEFAULT '0',
          update_time INT(10) NOT NULL DEFAULT 0,
          token BIGINT NOT NULL DEFAULT 0,
          avail_token BIGINT NOT NULL DEFAULT 0,
           create_time INT(10) NOT NULL DEFAULT 0,
           from_bot VARCHAR(255) NOT NULL DEFAULT '',
           llm_config TEXT NOT NULL,
           
           -- 嵌入索引：idx_users_user_id
           INDEX idx_users_user_id (user_id)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS records (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          user_id varchar(100) NOT NULL DEFAULT '0',
          question MEDIUMTEXT NOT NULL,
          answer MEDIUMTEXT NOT NULL,
          content MEDIUMTEXT NOT NULL,
          create_time INT(10) NOT NULL DEFAULT 0,
           update_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,
          token INT(10) NOT NULL DEFAULT 0,
           mode VARCHAR(100) NOT NULL DEFAULT '',
           record_type tinyint(1) NOT NULL DEFAULT 0 COMMENT '0:text, 1:image 2:video 3: web',
           from_bot VARCHAR(255) NOT NULL DEFAULT '',
           
           -- 嵌入索引：idx_records_user_id 和 idx_records_create_time
           INDEX idx_records_user_id (user_id),
           INDEX idx_records_create_time (create_time)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS rag_files (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          file_name VARCHAR(255) NOT NULL DEFAULT '',
          file_md5 VARCHAR(255) NOT NULL DEFAULT '',
          vector_id TEXT NOT NULL,
          create_time INT(10) NOT NULL DEFAULT 0,
          update_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,
          from_bot VARCHAR(255) NOT NULL DEFAULT ''
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS cron (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          cron_name VARCHAR(255) NOT NULL DEFAULT '',
          cron VARCHAR(255) NOT NULL DEFAULT '',
          target_id TEXT NOT NULL,
          group_id TEXT NOT NULL,
          command VARCHAR(255) NOT NULL DEFAULT '',
          prompt TEXT NOT NULL,
          status tinyint(1) NOT NULL DEFAULT 1 COMMENT '0:disable 1:enable',
          cron_job_id INT(10) NOT NULL DEFAULT 0,
          create_time INT(10) NOT NULL DEFAULT 0,
          update_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,
          from_bot VARCHAR(255) NOT NULL DEFAULT '',
          type VARCHAR(255) NOT NULL DEFAULT '',
    	  create_by VARCHAR(255) NOT NULL DEFAULT ''
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS memories (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          user_id varchar(100) NOT NULL DEFAULT '0',
          content TEXT NOT NULL,
          create_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,

          INDEX idx_memories_user_id (user_id)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS webhooks (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          webhook_name VARCHAR(255) NOT NULL DEFAULT '',
          token_hash VARCHAR(255) NOT NULL,
          source VARCHAR(255) NOT NULL DEFAULT 'generic',
          type VARCHAR(255) NOT NULL DEFAULT '',
          target_id TEXT NOT NULL,
          group_id TEXT NOT NULL,
          command VARCHAR(255) NOT NULL DEFAULT '',
          prompt_template TEXT NOT NULL,
          status tinyint(1) NOT NULL DEFAULT 1 COMMENT '0:disable 1:enable',
          create_time INT(10) NOT NULL DEFAULT 0,
          update_time INT(10) NOT NULL DEFAULT 0,
          is_deleted INT(10) NOT NULL DEFAULT 0,
          from_bot VARCHAR(255) NOT NULL DEFAULT '',
          create_by VARCHAR(255) NOT NULL DEFAULT '',

          UNIQUE INDEX idx_webhooks_token_hash (token_hash)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS task_runs (
          id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
          run_id VARCHAR(64) NOT NULL,
          user_id VARCHAR(128) NOT NULL DEFAULT '',
          chat_id VARCHAR(128) NOT NULL DEFAULT '',
          content MEDIUMTEXT NOT NULL,
          state VARCHAR(16) NOT NULL DEFAULT '',
          loop_count INT NOT NULL DEFAULT 0,
          steps MEDIUMTEXT NOT NULL,
          events MEDIUMTEXT NOT NULL,
          final_result MEDIUMTEXT NOT NULL,
          err_msg TEXT NOT NULL,
          start_time INT NOT NULL DEFAULT 0,
          end_time INT NOT NULL DEFAULT 0,
          from_bot VARCHAR(255) NOT NULL DEFAULT '',

          INDEX idx_task_runs_start_time (start_time)
       ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
