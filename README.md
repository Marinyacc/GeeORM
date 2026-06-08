# geeorm

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev/)

**geeorm** 是一个轻量级的 Go 语言 ORM（Object-Relational Mapping）框架，基于 `database/sql` 标准库构建。它提供了简洁的链式 API，支持结构体与数据库表的自动映射、自动建表、迁移、事务和钩子等功能。

## 特性

- **声明式 API**：通过链式调用构建 SQL 查询，无需手写 SQL 字符串
- **结构体映射**：自动将 Go 结构体映射为数据库表，字段类型自动转换
- **自动建表 / 删表**：根据结构体定义自动创建或删除数据库表
- **自动迁移**：检测结构体字段变化，自动添加或移除表列
- **多数据库支持**：通过 Dialect 接口支持 SQLite3、MySQL、PostgreSQL（可扩展）
- **事务支持**：提供自动回滚 / 提交的事务封装
- **生命周期钩子**：支持 Before/After 查询、插入、更新、删除钩子
- **链式条件构造**：支持 `Where`、`OrderBy`、`Limit`、`Join`、`GroupBy`、`Having`
- **日志分级**：可配置日志级别（Info / Error / Disabled）

## 安装

```bash
go get github.com/<your-username>/geeorm
```

然后导入你需要的数据库驱动：

```go
import (
    "geeorm"
    _ "github.com/mattn/go-sqlite3"   // SQLite3
    _ "github.com/go-sql-driver/mysql" // MySQL
    _ "github.com/lib/pq"              // PostgreSQL
)
```

## 快速开始

```go
package main

import (
    "fmt"
    "geeorm"
    _ "github.com/mattn/go-sqlite3"
)

type User struct {
    Name string
    Age  int
}

func main() {
    // 创建 Engine（数据库连接）
    engine, err := geeorm.NewEngine("sqlite3", "gee.db")
    if err != nil {
        panic(err)
    }
    defer engine.Close()

    // 创建 Session
    s := engine.NewSession()

    // 方式一：使用 Raw SQL
    _, _ = s.Raw("DROP TABLE IF EXISTS User;").Exec()
    _, _ = s.Raw("CREATE TABLE User(Name text, Age integer);").Exec()
    result, _ := s.Raw("INSERT INTO User(`Name`, `Age`) values (?, ?)", "Tom", 18).Exec()
    count, _ := result.RowsAffected()
    fmt.Printf("%d rows affected\n", count)

    // 方式二：使用 ORM API
    s.Model(&User{}).CreateTable()

    // 插入数据
    s.Insert(&User{Name: "Alice", Age: 25})

    // 查询数据
    var users []User
    s.Where("Age > ?", 18).OrderBy("Age DESC").Limit(10).Find(&users)

    // 获取第一条记录
    var first User
    s.Where("Name = ?", "Alice").First(&first)

    // 更新数据
    s.Model(&User{}).Where("Name = ?", "Alice").Update("Age", 26)

    // 删除数据
    s.Model(&User{}).Where("Name = ?", "Alice").Delete()

    // 计数
    count, _ := s.Model(&User{}).Where("Age > ?", 18).Count()
    fmt.Printf("Found %d users\n", count)
}
```

## 项目架构

```
geeorm/
├── geeorm.go          # Engine — 数据库引擎入口，管理连接和方言
├── clause/            # SQL 子句生成器
│   ├── clause.go      # Clause 结构和 Type 定义
│   └── generator.go   # 各子句的 SQL 生成函数
├── dialect/           # 数据库方言适配
│   ├── dialect.go     # Dialect 接口定义和注册
│   ├── sqlite3.go     # SQLite3 方言实现
│   ├── mysql.go       # MySQL 方言实现
│   └── postgres.go    # PostgreSQL 方言实现
├── log/               # 日志工具
│   └── log.go         # 分级日志（支持 Info/Error/Disabled 级别）
├── schema/            # 结构体解析和映射
│   └── schema.go      # 将 Go struct 解析为数据库表 Schema
├── session/           # 会话 — 所有数据库操作入口
│   ├── raw.go         # Session 结构 + 原始 SQL 执行
│   ├── record.go      # CRUD 操作（Insert/Find/Update/Delete/Count/First）
│   ├── table.go       # 表操作（CreateTable/DropTable/HasTable/Model）
│   ├── transaction.go # 事务支持（Begin/Commit/Rollback）
│   └── hooks.go       # 钩子机制（Before/After 生命周期回调）
├── examples/          # 示例代码
│   └── main.go        # 基本用法示例
├── go.mod
└── go.sum
```

### 核心设计

| 组件 | 职责 |
|------|------|
| **Engine** | 数据库连接管理、方言选择、迁移入口 |
| **Session** | 承载单次数据库交互的上下文，包含 SQL 构建、CRUD、事务 |
| **Schema** | 利用反射将 Go struct 解析为表元数据（字段名、类型、标签） |
| **Dialect** | 抽象不同数据库的类型映射和查询差异 |
| **Clause** | 按类型存储 SQL 片段，按指定顺序拼接成完整 SQL |

## API 参考

### Engine

```go
// 创建数据库引擎
engine, err := geeorm.NewEngine(driver, source string) (*Engine, error)

// 创建新会话（非并发安全，每个 goroutine 应创建独立 Session）
session := engine.NewSession() *session.Session

// 事务封装（自动处理 Begin/Commit/Rollback）
result, err := engine.Transaction(func(s *session.Session) (interface{}, error) {
    // ... 在事务中执行操作
    return someResult, nil
})

// 自动迁移表结构
err := engine.Migrate(&MyStruct{})

// 关闭数据库连接
err := engine.Close()
```

### Session — 表操作

```go
// 设置当前操作的模型（表）
s.Model(&User{}) *Session

// 获取当前模型的表元信息
s.RefTable() *schema.Schema

// 根据模型创建表
s.CreateTable() error

// 删除表
s.DropTable() error

// 检查表是否存在
s.HasTable() bool
```

### Session — CRUD

```go
// 插入一条或多条记录
s.Insert(&User{Name: "Tom", Age: 18}, &User{Name: "Sam", Age: 20}) (int64, error)

// 查询多条记录
s.Where("Age > ?", 18).OrderBy("Age DESC").Limit(10).Find(&users) error

// 查询第一条记录（找不到返回 ErrNotFound）
s.Where("Name = ?", "Tom").First(&user) error

// 更新记录（支持 map 或键值对）
s.Model(&User{}).Where("Name = ?", "Tom").Update("Age", 19) (int64, error)
s.Model(&User{}).Where("Name = ?", "Tom").Update(map[string]interface{}{"Age": 19}) (int64, error)

// 删除记录
s.Model(&User{}).Where("Name = ?", "Tom").Delete() (int64, error)

// 统计记录数
s.Model(&User{}).Where("Age > ?", 18).Count() (int64, error)
```

### Session — 条件子句

```go
// WHERE 子句（支持参数化查询）
s.Where("name = ? AND age > ?", "Tom", 18) *Session

// ORDER BY 子句
s.OrderBy("age DESC") *Session

// LIMIT 子句
s.Limit(10) *Session

// JOIN 子句
s.Join("LEFT", "Orders", "User.Id = Orders.UserId") *Session

// GROUP BY 子句
s.GroupBy("city", "age") *Session

// HAVING 子句
s.Having("count(*) > ?", 5) *Session
```

### Session — 原始 SQL

```go
// 执行原始 SQL
result, err := s.Raw("INSERT INTO User(Name) VALUES(?)", "Tom").Exec()

// 查询单行
row := s.Raw("SELECT * FROM User WHERE Name = ?", "Tom").QueryRow()

// 查询多行
rows, err := s.Raw("SELECT * FROM User WHERE Age > ?", 18).QueryRows()
```

### Session — 事务

```go
s.Begin()    // 开始事务
s.Commit()   // 提交事务
s.Rollback() // 回滚事务
```

### 生命周期钩子

模型结构体可以实现以下方法，Session 会在对应的 CRUD 操作前后自动调用：

| 钩子方法 | 调用时机 |
|----------|----------|
| `BeforeQuery(*session.Session) error` | 查询前 |
| `AfterQuery(*session.Session) error` | 查询后 |
| `BeforeInsert(*session.Session) error` | 插入前 |
| `AfterInsert(*session.Session) error` | 插入后 |
| `BeforeUpdate(*session.Session) error` | 更新前 |
| `AfterUpdate(*session.Session) error` | 更新后 |
| `BeforeDelete(*session.Session) error` | 删除前 |
| `AfterDelete(*session.Session) error` | 删除后 |

示例：

```go
type User struct {
    Name string
    Age  int
}

func (u *User) BeforeInsert(s *session.Session) error {
    log.Println("About to insert user:", u.Name)
    return nil
}
```

### 结构体标签

使用 `geeorm` 标签可以指定列的额外约束：

```go
type User struct {
    ID   int    `geeorm:"PRIMARY KEY AUTOINCREMENT"`
    Name string `geeorm:"NOT NULL UNIQUE"`
    Age  int    `geeorm:"DEFAULT 0"`
}
```

### 日志控制

```go
log.SetLevel(log.InfoLevel)   // 显示所有日志（默认）
log.SetLevel(log.ErrorLevel)  // 仅显示错误日志
log.SetLevel(log.Disabled)    // 禁用所有日志
```

## 支持的数据库

| 数据库 | 驱动 | Dialect | 占位符 | 状态 |
|--------|------|---------|--------|------|
| SQLite3 | `github.com/mattn/go-sqlite3` | ✅ | `?` | 完全支持 |
| MySQL | `github.com/go-sql-driver/mysql` | ✅ | `?` | 完全支持 |
| PostgreSQL | `github.com/lib/pq` | ✅ | `$1, $2, ...` | 部分支持¹ |

> ¹ PostgreSQL：Dialect 已完整支持表结构操作（建表、类型映射、表存在性检查）。由于 clause 生成器默认使用 `?` 占位符，PostgreSQL 用户在进行参数化 CRUD 操作时，建议使用 `Raw()` 方法配合 `$1, $2, ...` 占位符。

### 扩展新数据库

实现 `Dialect` 接口并注册即可添加新数据库支持：

```go
type Dialect interface {
    DataTypeOf(typ reflect.Value) string
    TableExistSQL(tableName string) (string, []interface{})
}

// 在 init() 中注册
func init() {
    dialect.RegisterDialect("mydb", &myDialect{})
}
```

## 已知限制

- **非并发安全**：单个 Session 实例不可在多个 goroutine 间共享。每个 goroutine 应创建自己的 Session
- **无关联关系**：不支持 1:1、1:N、M:N 等表关联映射（但支持手动 JOIN 查询）
- **无连接池配置**：连接池参数使用 `database/sql` 的默认值
- **迁移无版本控制**：`Migrate` 是简单的列对比，不支持迁移版本记录和回滚
- **PostgreSQL 占位符**：clause 生成器统一使用 `?`，PostgreSQL 参数化查询需用 `Raw()`
- **无 `context.Context` 支持**：暂不支持请求超时和取消（计划中）
- **子句构建顺序敏感**：必须按 SQL 语法顺序调用条件方法

## 改进日志

以下是本版本相比原始代码的主要改进：

### 🔧 结构性修复
- **包名修正**：`geeorm.go` 从 `package main` 改为 `package geeorm`，使项目可作为标准 Go 库被外部导入
- **示例分离**：`main.go` 移至 `examples/` 目录，保持项目根目录整洁
- **添加 `Engine.Close()`**：修复了原代码中调用但不存在的方法
- **移除废弃依赖**：`log` 包中 `io/ioutil.Discard` → `io.Discard`

### 🛡️ 安全性改进
- **类型断言保护**：`clause/generator.go` 中所有类型断言都添加了 comma-ok 检查和有意义的 panic 信息
- **空指针防护**：`RefTable()` 返回 nil 时，`HasTable()`、`CreateTable()`、`DropTable()` 优雅处理而非 panic
- **`RecordValues` 防护**：使用 `fv.IsValid() && fv.CanInterface()` 防止对未导出字段调用 `.Interface()` 导致 panic
- **`Update` 参数校验**：添加了对空参数、奇数个键值对、非字符串键的校验
- **钩子空模型检查**：`CallMethod` 添加了对 nil Model 的防护

### ✨ 功能增强
- **MySQL 方言**：新增 `dialect/mysql.go`，支持类型映射和表存在性检查
- **PostgreSQL 方言**：新增 `dialect/postgres.go`，支持类型映射和表存在性检查
- **JOIN 子句**：新增 `Join(joinType, tableName, onClause string)` 方法
- **GROUP BY 子句**：新增 `GroupBy(cols ...string)` 方法
- **HAVING 子句**：新增 `Having(desc string, args ...interface{})` 方法
- **哨兵错误**：新增 `ErrNotFound`，替代原来的字符串错误

## License

MIT
