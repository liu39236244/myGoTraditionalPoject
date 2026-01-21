# Portainer部署MySQL 8.0指南

## 📋 两种部署方式

### 方式一：使用Docker命名卷（推荐，适合Portainer）

使用 `docker-compose-mysql-portainer.yml` 文件，所有配置都通过环境变量和命令参数设置，无需挂载本地文件。

**优点**：
- ✅ 只需上传一个compose文件到Portainer
- ✅ 配置简单，适合Portainer部署
- ✅ 数据持久化使用Docker命名卷
- ✅ 所有MySQL配置都在compose文件中

**缺点**：
- ❌ 初始化SQL脚本需要手动执行
- ❌ 自定义配置文件需要通过命令参数设置

### 方式二：使用本地路径挂载（适合本地开发）

使用 `docker-compose-mysql.yml` 文件，需要挂载本地配置文件和初始化脚本。

**优点**：
- ✅ 支持自定义配置文件
- ✅ 支持自动执行初始化SQL脚本
- ✅ 适合本地开发环境

**缺点**：
- ❌ 不适合Portainer部署
- ❌ 需要确保本地文件路径正确

---

## 🚀 方式一：Portainer部署（推荐）

### 步骤1：准备配置文件

使用 `docker-compose-mysql-portainer.yml` 文件，这个文件已经：
- ✅ 移除了本地路径挂载
- ✅ 使用Docker命名卷
- ✅ 所有MySQL配置都在command参数中
- ✅ 只需上传一个文件到Portainer

### 步骤2：修改密码

打开 `docker-compose-mysql-portainer.yml`，修改第11行：

```yaml
MYSQL_ROOT_PASSWORD: your_root_password_here  # 改成你的密码
```

### 步骤3：在Portainer中部署

1. 打开Portainer Web界面
2. 进入 **Stacks** 菜单
3. 点击 **Add stack**
4. 选择 **Web editor**
5. 将 `docker-compose-mysql-portainer.yml` 的内容复制粘贴到编辑器中
6. 点击 **Deploy the stack**

### 步骤4：执行初始化SQL（可选）

如果需要初始化数据库和表，手动执行以下步骤：

```bash
# 1. 复制初始化SQL文件到容器
docker cp mysql/init/01-init.sql mysql-8.0:/tmp/

# 2. 连接MySQL并执行
docker exec -it mysql-8.0 mysql -uroot -p < /tmp/01-init.sql

# 或者直接进入MySQL执行
docker exec -it mysql-8.0 mysql -uroot -p
```

然后在MySQL命令行中执行：

```sql
-- 创建数据库
CREATE DATABASE IF NOT EXISTS `app_database` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE `app_database`;

-- 创建表（复制01-init.sql中的内容）
CREATE TABLE IF NOT EXISTS `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `password` varchar(255) NOT NULL COMMENT '密码',
  `email` varchar(100) DEFAULT NULL COMMENT '邮箱',
  `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '状态：1-正常，0-禁用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 插入数据
INSERT INTO `users` (`username`, `password`, `email`, `phone`, `status`) VALUES
('admin', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iKTVKIUi', 'admin@example.com', '13800138000', 1),
('user', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iKTVKIUi', 'user@example.com', '13800138001', 1);
```

---

## 🚀 方式二：本地路径挂载（仅限本地）

### 步骤1：确保目录结构正确

```
project-root/
├── docker-compose-mysql.yml
└── mysql/
    ├── conf.d/
    │   └── my.cnf
    ├── init/
    │   └── 01-init.sql
    ├── data/      # 自动创建
    └── logs/      # 自动创建
```

### 步骤2：在本地启动

```bash
# 启动服务
docker-compose -f docker-compose-mysql.yml up -d

# 查看日志
docker-compose -f docker-compose-mysql.yml logs -f
```

**注意**：这种方式不适合Portainer部署，因为Portainer无法访问本地文件路径。

---

## 📊 两种方式对比

| 特性 | 方式一（Portainer） | 方式二（本地） |
|------|-------------------|---------------|
| Portainer支持 | ✅ 完美支持 | ❌ 不支持 |
| 文件上传数量 | 1个文件 | 需要多个文件 |
| 初始化SQL | 需手动执行 | 自动执行 |
| 自定义配置 | 通过命令参数 | 通过配置文件 |
| 数据持久化 | Docker命名卷 | 本地路径 |
| 适用场景 | Portainer部署 | 本地开发 |

---

## 🔧 Portainer高级配置

### 如果一定要使用自定义配置文件

如果你坚持要在Portainer中使用自定义配置文件，有以下几种方案：

#### 方案A：使用Config（不推荐，仅Linux支持）

```yaml
version: '3.8'

configs:
  mysql_config:
    file: ./mysql/conf.d/my.cnf

services:
  mysql:
    image: mysql:8.0
    configs:
      - source: mysql_config
        target: /etc/mysql/conf.d/custom.cnf
```

**缺点**：Windows的Docker Desktop不支持configs。

#### 方案B：使用Volume绑定（需要提前创建卷）

1. 在Docker中创建命名卷并绑定本地路径：

```bash
# 在Docker Desktop中配置
# Settings -> Resources -> File sharing
# 添加项目路径
```

2. 修改compose文件：

```yaml
volumes:
  - mysql_conf:/etc/mysql/conf.d

volumes:
  mysql_conf:
    driver: local
    driver_opts:
      type: none
      o: bind
      device: /absolute/path/to/mysql/conf.d  # 使用绝对路径
```

**缺点**：配置复杂，Windows路径处理麻烦。

#### 方案C：将配置文件内容嵌入到compose文件（推荐）

将配置文件的内容直接写入到环境变量或命令参数中（推荐使用 `docker-compose-mysql-portainer.yml`）。

---

## 📝 推荐方案

### 对于Portainer部署

**强烈推荐使用 `docker-compose-mysql-portainer.yml`**，原因：

1. ✅ 只需上传一个文件
2. ✅ 配置简单，易于管理
3. ✅ 所有MySQL配置都在一个文件中
4. ✅ 适合Portainer的部署方式
5. ✅ 初始化SQL可以手动执行（一次性操作）

### 对于本地开发

可以使用 `docker-compose-mysql.yml`，享受自动初始化的便利。

---

## 🔍 常见问题

### Q1: 为什么Portainer不能使用本地路径挂载？

A: Portainer运行在Docker容器中，无法访问宿主机的文件系统。相对路径 `./mysql/conf.d` 在Portainer中无法解析。

### Q2: 如何在Portainer中初始化数据库？

A: 有两种方法：
1. 手动执行SQL脚本（推荐）
2. 使用环境变量 `MYSQL_DATABASE` 创建数据库，然后手动创建表

### Q3: 数据持久化在哪里？

A: 使用Docker命名卷，数据存储在Docker的数据卷中。可以通过以下命令查看：

```bash
docker volume ls
docker volume inspect mysql_mysql_data
```

### Q4: 如何备份数据？

A: 使用docker exec命令：

```bash
# 备份
docker exec mysql-8.0 mysqldump -uroot -p app_database > backup.sql

# 恢复
docker exec -i mysql-8.0 mysql -uroot -p app_database < backup.sql
```

### Q5: 如何查看MySQL配置？

A: 进入容器查看：

```bash
docker exec -it mysql-8.0 bash
cat /etc/my.cnf
```

---

## 📚 总结

对于Portainer部署，**推荐使用 `docker-compose-mysql-portainer.yml`**：

1. 只需上传一个compose文件
2. 所有配置都在文件中
3. 使用Docker命名卷持久化数据
4. 初始化SQL可以手动执行

如果需要自动执行初始化脚本，建议在本地使用 `docker-compose-mysql.yml`，或者手动在Portainer中执行SQL脚本。

---

**创建时间**: 2026-01-21
**适用版本**: Portainer 2.x, Docker Desktop for Windows
