# Portainer Volumes 使用指南

## 📚 Portainer Volumes 类型

Portainer支持三种类型的Volumes：

### 1. Named Volumes（命名卷）⭐ 推荐
- 由Docker管理
- 存储在Docker的数据目录中
- 不需要预先配置
- 在compose文件中直接定义即可使用

**优点**：
- ✅ 跨平台兼容
- ✅ Docker自动管理
- ✅ 不需要配置文件共享
- ✅ 适合Portainer部署

**示例**：
```yaml
volumes:
  mysql_data:
    driver: local
```

### 2. Bind Mounts（绑定挂载）
- 挂载宿主机的具体路径
- 需要预先在Docker Desktop中配置File Sharing
- 使用绝对路径

**优点**：
- ✅ 可以访问宿主机文件
- ✅ 适合本地开发
- ✅ 可以直接编辑配置文件

**缺点**：
- ❌ 需要配置File Sharing
- ❌ 路径问题（Windows vs Linux）
- ❌ Portainer中需要使用绝对路径

**示例**：
```yaml
volumes:
  - /absolute/path/to/mysql/conf.d:/etc/mysql/conf.d
```

### 3. tmpfs（临时文件系统）
- 存储在内存中
- 容器删除后数据丢失
- 适合临时数据

**示例**：
```yaml
volumes:
  - /tmp/cache:rw
```

---

## 🚀 方案一：使用Named Volumes（推荐）

### 步骤1：创建Docker Compose文件

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: mysql-8.0
    restart: always
    
    environment:
      MYSQL_ROOT_PASSWORD: your_root_password_here
      MYSQL_DATABASE: app_database
      TZ: Asia/Shanghai
    
    ports:
      - "3306:3306"
    
    volumes:
      # 使用命名卷
      - mysql_data:/var/lib/mysql
      - mysql_logs:/var/log/mysql
    
    command:
      - --character-set-server=utf8mb4
      - --collation-server=utf8mb4_unicode_ci
      # ... 其他配置

volumes:
  mysql_data:
    driver: local
  
  mysql_logs:
    driver: local
```

### 步骤2：在Portainer中部署

1. 打开Portainer
2. 进入 **Stacks**
3. 点击 **Add stack**
4. 粘贴compose文件
5. 点击 **Deploy**

**注意**：Named Volumes会在部署时自动创建，无需预先配置。

---

## 🚀 方案二：使用Bind Mounts（需要配置File Sharing）

### 步骤1：在Docker Desktop中配置File Sharing

1. 打开Docker Desktop
2. 点击 **Settings**（设置）
3. 进入 **Resources** → **File sharing**
4. 点击 **+** 添加项目路径：
   ```
   E:\project-all-code\go-all-code\src\com.shuke.myGoTraditionalPoject\mysql
   ```
5. 点击 **Apply & Restart**

### 步骤2：创建Docker Compose文件（使用绝对路径）

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: mysql-8.0
    restart: always
    
    environment:
      MYSQL_ROOT_PASSWORD: your_root_password_here
      MYSQL_DATABASE: app_database
      TZ: Asia/Shanghai
    
    ports:
      - "3306:3306"
    
    volumes:
      # 数据目录（使用绝对路径）
      - /e/project-all-code/go-all-code/src/com.shuke.myGoTraditionalPoject/mysql/data:/var/lib/mysql
      
      # 配置文件（使用绝对路径）
      - /e/project-all-code/go-all-code/src/com.shuke.myGoTraditionalPoject/mysql/conf.d:/etc/mysql/conf.d
      
      # 初始化脚本（使用绝对路径）
      - /e/project-all-code/go-all-code/src/com.shuke.myGoTraditionalPoject/mysql/init:/docker-entrypoint-initdb.d
      
      # 日志目录（使用绝对路径）
      - /e/project-all-code/go-all-code/src/com.shuke.myGoTraditionalPoject/mysql/logs:/var/log/mysql
    
    command:
      - --character-set-server=utf8mb4
      - --collation-server=utf8mb4_unicode_ci
      # ... 其他配置
```

**注意**：
- Windows路径需要转换：`E:\` → `/e/`
- 路径必须是绝对路径
- 必须在Docker Desktop的File Sharing中配置

### 步骤3：在Portainer中部署

1. 打开Portainer
2. 进入 **Stacks**
3. 点击 **Add stack**
4. 粘贴compose文件
5. 点击 **Deploy**

---

## 🚀 方案三：在Portainer中预先创建Named Volume

### 步骤1：在Portainer中创建Volume

1. 打开Portainer
2. 进入 **Volumes**
3. 点击 **Add volume**
4. 填写信息：
   - Name: `mysql_data`
   - Driver: `local`
5. 点击 **Create**

### 步骤2：创建Docker Compose文件（引用已创建的Volume）

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    container_name: mysql-8.0
    restart: always
    
    environment:
      MYSQL_ROOT_PASSWORD: your_root_password_here
      MYSQL_DATABASE: app_database
      TZ: Asia/Shanghai
    
    ports:
      - "3306:3306"
    
    volumes:
      # 引用已创建的Volume
      - mysql_data:/var/lib/mysql
      - mysql_logs:/var/log/mysql

volumes:
  mysql_data:
    external: true  # 引用外部已创建的Volume
  
  mysql_logs:
    external: true  # 引用外部已创建的Volume
```

**注意**：使用`external: true`表示引用已存在的Volume。

---

## 📊 三种方案对比

| 特性 | Named Volumes | Bind Mounts | 预创建Volume |
|------|--------------|-------------|-------------|
| 需要预先配置 | ❌ 不需要 | ✅ File Sharing | ✅ Portainer |
| 访问宿主机文件 | ❌ 不可以 | ✅ 可以 | ❌ 不可以 |
| 跨平台兼容 | ✅ 完美 | ⚠️ 需要转换路径 | ✅ 完美 |
| 配置复杂度 | ⭐ 简单 | ⭐⭐⭐ 复杂 | ⭐⭐ 中等 |
| 适合场景 | Portainer部署 | 本地开发 | 特殊需求 |

---

## 💡 推荐方案

### 对于Portainer部署

**推荐使用Named Volumes（方案一）**：

1. ✅ 配置最简单
2. ✅ 不需要预先配置
3. ✅ 跨平台兼容
4. ✅ Docker自动管理

### 对于本地开发

**推荐使用Bind Mounts（方案二）**：

1. ✅ 可以直接编辑配置文件
2. ✅ 可以查看日志文件
3. ✅ 适合开发调试

---

## 🔧 Windows路径转换

在Docker中使用Windows路径时，需要转换：

| Windows路径 | Docker路径 |
|------------|-----------|
| `E:\project\mysql` | `/e/project/mysql` |
| `C:\Users\name\data` | `/c/Users/name/data` |
| `D:\docker\config` | `/d/docker/config` |

**规则**：
- 驱动器号小写 + `:`
- 反斜杠 `\` 改为正斜杠 `/`

---

## ⚠️ 注意事项

### 1. File Sharing配置

使用Bind Mounts时，必须在Docker Desktop中配置File Sharing：

1. Docker Desktop → Settings → Resources → File sharing
2. 添加需要共享的路径
3. 点击 Apply & Restart

### 2. 权限问题

Windows文件系统权限可能与Linux容器不同，注意：
- 文件权限
- 文件所有者
- SELinux（Linux）

### 3. 路径大小写

Linux区分大小写，Windows不区分：
- Windows：`C:\Data` 和 `c:\data` 相同
- Linux：`/data` 和 `/Data` 不同

---

## 🎯 实战建议

### 快速开始（推荐）

使用 **docker-compose-mysql-portainer.yml**（Named Volumes）：

```yaml
volumes:
  - mysql_data:/var/lib/mysql
  - mysql_logs:/var/log/mysql

volumes:
  mysql_data:
    driver: local
  mysql_logs:
    driver: local
```

### 如果需要访问宿主机文件

1. 配置Docker Desktop File Sharing
2. 使用绝对路径
3. 转换Windows路径格式

---

## 📚 总结

**你的理解是正确的**：

Portainer的Volumes确实可以预先配置路径映射，然后在stack中使用。但是：

1. **Named Volumes**：不需要预先配置，在compose文件中定义即可
2. **Bind Mounts**：需要配置File Sharing，使用绝对路径
3. **预创建Volume**：在Portainer中创建，然后引用

**对于MySQL部署，推荐使用Named Volumes**，因为：
- 配置简单
- 不需要File Sharing
- 跨平台兼容
- Docker自动管理

如果确实需要访问宿主机文件（如编辑配置文件），才使用Bind Mounts。

---

**创建时间**: 2026-01-21
**适用版本**: Portainer 2.x, Docker Desktop for Windows
