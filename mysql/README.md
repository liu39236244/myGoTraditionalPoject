# MySQL 8.0 Docker Compose 部署指南

## 📋 目录结构

```
project-root/
├── docker-compose-mysql.yml          # Docker Compose配置文件
└── mysql/                             # MySQL数据目录
    ├── conf.d/                        # 配置文件目录
    │   └── my.cnf                     # MySQL自定义配置
    ├── init/                          # 初始化脚本目录
    │   └── 01-init.sql                # 初始化SQL脚本
    ├── data/                          # 数据持久化目录（自动创建）
    └── logs/                          # 日志目录（自动创建）
```

## 🚀 快速开始

### 1. 修改配置

编辑 `docker-compose-mysql.yml` 文件，修改以下配置：

```yaml
environment:
  # 修改root密码
  MYSQL_ROOT_PASSWORD: your_root_password_here
  
  # 修改数据库名称（可选）
  MYSQL_DATABASE: app_database
  
  # 修改普通用户（可选）
  MYSQL_USER: app_user
  MYSQL_PASSWORD: app_user_password
```

### 2. 在Portainer中部署

#### 方法一：使用Stacks部署

1. 打开Portainer Web界面
2. 进入 **Stacks** 菜单
3. 点击 **Add stack**
4. 选择 **Upload** 或 **Git repository**
5. 上传 `docker-compose-mysql.yml` 文件
6. 点击 **Deploy the stack**

#### 方法二：使用Editor部署

1. 打开Portainer Web界面
2. 进入 **Stacks** 菜单
3. 点击 **Add stack**
4. 选择 **Web editor**
5. 将 `docker-compose-mysql.yml` 的内容复制粘贴到编辑器中
6. 点击 **Deploy the stack**

### 3. 验证部署

```bash
# 查看容器状态
docker ps | grep mysql

# 查看日志
docker logs mysql-8.0

# 连接MySQL
docker exec -it mysql-8.0 mysql -uroot -p
```

## 🔧 配置说明

### 端口配置

```yaml
ports:
  - "3306:3306"  # 主机端口:容器端口
```

如需修改端口，例如改为3307：
```yaml
ports:
  - "3307:3306"
```

### 数据持久化

```yaml
volumes:
  # 数据目录
  - mysql_data:/var/lib/mysql
  
  # 配置文件
  - ./mysql/conf.d:/etc/mysql/conf.d
  
  # 初始化脚本
  - ./mysql/init:/docker-entrypoint-initdb.d
  
  # 日志目录
  - mysql_logs:/var/log/mysql
```

### 性能调优

在 `docker-compose-mysql.yml` 中调整以下参数：

```yaml
command:
  - --max_connections=1000              # 最大连接数
  - --max_allowed_packet=256M            # 最大数据包大小
  - --innodb_buffer_pool_size=512M       # InnoDB缓冲池大小
  - --innodb_log_file_size=128M          # InnoDB日志文件大小
```

### 资源限制

```yaml
deploy:
  resources:
    limits:
      cpus: '2'      # 最大CPU核心数
      memory: 2G     # 最大内存
    reservations:
      cpus: '0.5'    # 保留CPU核心数
      memory: 512M   # 保留内存
```

## 📊 连接信息

### 本地连接

```bash
# 命令行连接
docker exec -it mysql-8.0 mysql -uroot -p

# MySQL客户端连接
mysql -h 127.0.0.1 -P 3306 -uroot -p
```

### 远程连接

```
主机: your_server_ip
端口: 3306
用户: root
密码: your_root_password_here
数据库: app_database
```

### Go项目连接配置

```yaml
# admin/server/config.yaml
mysql:
  path: 127.0.0.1:3306
  config: charset=utf8mb4&parseTime=True&loc=Local
  db-name: app_database
  username: root
  password: your_root_password_here
```

## 🔐 安全建议

### 1. 修改默认密码

务必修改 `MYSQL_ROOT_PASSWORD` 的值。

### 2. 限制远程访问

如果不需要远程访问，可以删除端口映射或使用防火墙限制访问。

### 3. 使用普通用户

创建普通用户代替root用户进行应用连接：

```sql
-- 连接MySQL后执行
CREATE USER 'app_user'@'%' IDENTIFIED BY 'strong_password';
GRANT ALL PRIVILEGES ON app_database.* TO 'app_user'@'%';
FLUSH PRIVILEGES;
```

### 4. 定期备份

```bash
# 备份单个数据库
docker exec mysql-8.0 mysqldump -uroot -p app_database > backup.sql

# 备份所有数据库
docker exec mysql-8.0 mysqldump -uroot -p --all-databases > all_backup.sql

# 恢复数据库
docker exec -i mysql-8.0 mysql -uroot -p app_database < backup.sql
```

## 🛠️ 常用操作

### 查看容器状态

```bash
docker ps -a | grep mysql
```

### 查看日志

```bash
# 查看所有日志
docker logs mysql-8.0

# 查看最后100行日志
docker logs --tail 100 mysql-8.0

# 实时查看日志
docker logs -f mysql-8.0
```

### 进入容器

```bash
# 进入容器bash
docker exec -it mysql-8.0 bash

# 直接连接MySQL
docker exec -it mysql-8.0 mysql -uroot -p
```

### 重启容器

```bash
docker restart mysql-8.0
```

### 停止容器

```bash
docker stop mysql-8.0
```

### 删除容器

```bash
# 停止并删除容器
docker stop mysql-8.0
docker rm mysql-8.0

# 删除数据卷（谨慎操作！）
docker volume rm mysql_data mysql_logs
```

## 📝 初始化脚本

初始化SQL脚本放在 `mysql/init/` 目录下，文件名按字母顺序执行：

```
mysql/init/
├── 01-init.sql      # 第一个执行的脚本
├── 02-data.sql      # 第二个执行的脚本
└── 03-user.sql      # 第三个执行的脚本
```

## 🔍 故障排查

### 容器无法启动

1. 检查端口是否被占用：
```bash
netstat -ano | findstr :3306
```

2. 查看容器日志：
```bash
docker logs mysql-8.0
```

3. 检查数据卷权限：
```bash
docker volume inspect mysql_data
```

### 无法连接MySQL

1. 检查容器是否运行：
```bash
docker ps | grep mysql
```

2. 检查端口映射：
```bash
docker port mysql-8.0
```

3. 测试连接：
```bash
docker exec -it mysql-8.0 mysql -uroot -p
```

### 数据丢失

检查数据卷是否正确挂载：
```bash
docker inspect mysql-8.0 | grep Mounts
```

## 📚 参考资源

- [MySQL官方文档](https://dev.mysql.com/doc/)
- [Docker Hub MySQL](https://hub.docker.com/_/mysql)
- [Portainer文档](https://docs.portainer.io/)

## ⚠️ 注意事项

1. **数据备份**：定期备份数据，防止数据丢失
2. **密码安全**：使用强密码，不要使用默认密码
3. **资源限制**：根据服务器配置合理设置资源限制
4. **日志管理**：定期清理日志文件，防止磁盘占满
5. **版本升级**：升级前务必备份数据

## 📞 支持

如有问题，请检查：
1. Docker日志
2. MySQL错误日志：`mysql/logs/error.log`
3. 慢查询日志：`mysql/logs/slow.log`

---

**创建时间**: 2026-01-21
**MySQL版本**: 8.0
**Docker Compose版本**: 3.8
