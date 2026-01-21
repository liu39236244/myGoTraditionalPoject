# Docker File Sharing 配置指南

## 🔍 如何找到File Sharing选项

### Docker Desktop for Windows（不同版本）

#### 版本 4.0+（最新版本）

1. 打开Docker Desktop
2. 点击右上角的齿轮图标 ⚙️（Settings）
3. 在左侧菜单中查找：
   - **Resources** → **File sharing**（如果有的话）
   - 或者 **General** → **File sharing**
   - 或者 **Shared Drives**
   - 或者 **Disk locations**

#### 版本 3.x

1. 打开Docker Desktop
2. 点击右上角的齿轮图标 ⚙️（Settings）
3. 选择 **Resources**
4. 点击 **File sharing**
5. 添加需要共享的路径

#### 版本 2.x

1. 打开Docker Desktop
2. 点击右上角的齿轮图标 ⚙️（Settings）
3. 选择 **Shared Drives**
4. 勾选需要共享的驱动器

### Docker Desktop for Mac

1. 打开Docker Desktop
2. 点击右上角的齿轮图标 ⚙️（Preferences）
3. 选择 **Resources**
4. 点击 **File sharing**
5. 添加需要共享的路径

---

## 🚨 如果找不到File Sharing选项

### 可能的原因

1. **Docker版本过新**：新版本可能移除了File Sharing选项
2. **使用WSL 2**：WSL 2不需要配置File Sharing
3. **使用Linux容器**：Linux容器可以直接访问文件系统

---

## 💡 解决方案

### 方案一：使用Named Volumes（推荐）⭐

**不需要File Sharing！**

使用 `docker-compose-mysql-portainer.yml`：

```yaml
volumes:
  - mysql_data:/var/lib/mysql

volumes:
  mysql_data:
    driver: local
```

**优点**：
- ✅ 不需要配置File Sharing
- ✅ 配置最简单
- ✅ 跨平台兼容
- ✅ Docker自动管理

**步骤**：
1. 修改密码
2. 粘贴到Portainer
3. Deploy

---

### 方案二：使用WSL 2（Windows 10/11）

如果你的Docker使用WSL 2后端，可以直接访问文件系统：

1. 打开PowerShell
2. 检查Docker后端：
```powershell
docker info | findstr "OSType"
```

如果显示 `OSType: linux`，说明使用WSL 2。

3. 直接使用 `docker-compose-mysql-bindmount.yml`，但路径需要转换：
```yaml
volumes:
  - /mnt/e/project-all-code/go-all-code/src/com.shuke.myGoTraditionalPoject/mysql/data:/var/lib/mysql
```

**注意**：
- Windows路径：`E:\` → WSL路径：`/mnt/e/`
- 不需要配置File Sharing

---

### 方案三：使用Docker命令行创建Volume

在Portainer中预先创建Volume：

1. 打开PowerShell
2. 创建Volume：
```powershell
docker volume create mysql_data
docker volume create mysql_logs
```

3. 在compose文件中引用：
```yaml
volumes:
  - mysql_data:/var/lib/mysql
  - mysql_logs:/var/log/mysql

volumes:
  mysql_data:
    external: true
  mysql_logs:
    external: true
```

---

### 方案四：使用Docker Desktop的Volumes界面

1. 打开Docker Desktop
2. 点击左侧的 **Volumes**
3. 点击 **Create Volume**
4. 填写：
   - Name: `mysql_data`
   - Driver: `local`
5. 点击 **Create**

然后在compose文件中引用：
```yaml
volumes:
  - mysql_data:/var/lib/mysql

volumes:
  mysql_data:
    external: true
```

---

## 📊 推荐方案对比

| 方案 | 需要File Sharing | 配置复杂度 | 推荐度 |
|------|----------------|------------|--------|
| Named Volumes | ❌ 不需要 | ⭐ 简单 | ⭐⭐⭐⭐⭐ |
| WSL 2 | ❌ 不需要 | ⭐⭐ 中等 | ⭐⭐⭐⭐ |
| 命令行创建Volume | ❌ 不需要 | ⭐⭐ 中等 | ⭐⭐⭐ |
| Docker Desktop界面 | ❌ 不需要 | ⭐⭐ 中等 | ⭐⭐⭐ |
| Bind Mounts | ✅ 需要 | ⭐⭐⭐ 复杂 | ⭐⭐ |

---

## 🎯 最佳实践

### 推荐使用Named Volumes

**原因**：
1. 不需要配置File Sharing
2. 配置最简单
3. 跨平台兼容
4. Docker自动管理

**使用**：`docker-compose-mysql-portainer.yml`

### 如果需要访问宿主机文件

**方法1：使用docker cp命令**

```powershell
# 复制文件到容器
docker cp mysql/conf.d/my.cnf mysql-8.0:/etc/mysql/conf.d/

# 从容器复制文件
docker cp mysql-8.0:/var/log/mysql/error.log ./mysql/logs/
```

**方法2：进入容器查看**

```powershell
docker exec -it mysql-8.0 bash
cat /var/log/mysql/error.log
```

**方法3：使用docker logs**

```powershell
# 查看日志
docker logs mysql-8.0

# 查看最后100行
docker logs --tail 100 mysql-8.0

# 实时查看
docker logs -f mysql-8.0
```

---

## 🔧 如何检查Docker版本

### Windows

```powershell
# 查看Docker Desktop版本
docker --version
docker-compose --version

# 查看Docker信息
docker info
```

### Mac

```bash
# 查看Docker Desktop版本
docker --version
docker-compose --version

# 查看Docker信息
docker info
```

---

## 📝 常见问题

### Q1: 为什么我的Docker Desktop没有File Sharing选项？

A: 可能的原因：
1. Docker版本过新，移除了File Sharing选项
2. 使用WSL 2后端，不需要File Sharing
3. 使用的是Docker Desktop for Mac，位置不同

### Q2: 不配置File Sharing能使用Bind Mounts吗？

A: 可以，但需要：
1. 使用WSL 2路径：`/mnt/e/...`
2. 或者使用Named Volumes（推荐）

### Q3: Named Volumes的数据在哪里？

A: 在Docker的数据目录中：
- Windows: `\\wsl$\docker-desktop-data\data\docker\volumes\`
- Mac: `/var/lib/docker/volumes/`

可以使用以下命令查看：
```powershell
docker volume inspect mysql_data
```

### Q4: 如何备份Named Volumes的数据？

A: 使用docker命令：
```powershell
# 备份
docker run --rm -v mysql_data:/data -v %cd%:/backup alpine tar czf /backup/mysql_backup.tar.gz /data

# 恢复
docker run --rm -v mysql_data:/data -v %cd%:/backup alpine tar xzf /backup/mysql_backup.tar.gz -C /
```

---

## 🎯 总结

### 如果找不到File Sharing选项

**推荐使用Named Volumes**：

1. 使用 `docker-compose-mysql-portainer.yml`
2. 不需要任何配置
3. 直接在Portainer中部署

### 如果需要访问宿主机文件

**使用docker命令**：
- `docker cp` - 复制文件
- `docker exec` - 进入容器
- `docker logs` - 查看日志

### 如果使用WSL 2

**可以使用Bind Mounts**：
- 路径格式：`/mnt/e/project/...`
- 不需要配置File Sharing

---

**创建时间**: 2026-01-21
**适用版本**: Docker Desktop for Windows/Mac
