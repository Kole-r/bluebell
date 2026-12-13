# GORM 速查手册（Go）

面向 Go 开发中随用随查的 GORM v2 常用写法。示例假设已初始化 `db`（`*gorm.DB`），并定义了 `User` 模型。标记说明：**常用**适合日常查询和增删改；**了解**按需查阅。

```go
 type User struct {
     ID       uint
     Name     string
     Age      int
     Email    string
     IsActive bool
 }
```

> 下面示例中的 `user`、`users`、`db` 等变量需按自己的代码替换。GORM 链式调用通常返回新的 `*gorm.DB` 查询对象；执行查询或写入的方法会执行 SQL，并通过 `.Error` 获取错误。

## 1. 模型与表名

| 用法                                 | 分类           | 说明                                           |
| ------------------------------------ | -------------- | ---------------------------------------------- |
| `db.Model(&User{})`                | **常用** | 指定模型，继续构造查询或更新                   |
| `db.Table("users")`                | **常用** | 直接指定表名，不依赖模型表名规则               |
| `db.Table("users AS u")`           | **了解** | 指定表别名                                     |
| `db.AutoMigrate(&User{})`          | **常用** | 根据模型创建或调整表结构（不会删除未使用的列） |
| `db.Migrator().HasTable(&User{})`  | **了解** | 检查表是否存在                                 |
| `db.Migrator().DropTable(&User{})` | **了解** | 删除表；谨慎使用                               |

默认情况下，模型 `User` 通常映射到复数蛇形表名 `users`。可以通过实现 `TableName() string` 自定义表名。

```go
// 显式指定表名
err := db.Table("users").Where("id = ?", 1).Find(&users).Error

// 使用模型
err = db.Model(&User{}).Where("id = ?", 1).Find(&users).Error
```

## 2. 查询

### 查询方法

| 用法                      | 分类           | 说明                                                        |
| ------------------------- | -------------- | ----------------------------------------------------------- |
| `First(&user)`          | **常用** | 查一条，按主键排序；没找到时返回 `gorm.ErrRecordNotFound` |
| `Last(&user)`           | **常用** | 查一条，按主键倒序                                          |
| `Take(&user)`           | **常用** | 查一条，不指定排序                                          |
| `Find(&users)`          | **常用** | 查多条；结果放入切片                                        |
| `Scan(&result)`         | **常用** | 将查询结果映射到结构体或切片（可用自定义结果结构）          |
| `Pluck("name", &names)` | **了解** | 只取一列，放入切片                                          |
| `Row()` / `Rows()`    | **了解** | 使用 `database/sql` 行对象处理结果                        |

```go
var user User
err := db.First(&user, 10).Error // 按主键查 ID=10

var users []User
err = db.Where("age >= ?", 18).Find(&users).Error
```

### 条件、排序与分页

| 用法                                             | 分类           | 说明                                               |
| ------------------------------------------------ | -------------- | -------------------------------------------------- |
| `Where("name = ?", name)`                      | **常用** | 添加条件；用 `?` 绑定值                          |
| `Where(&User{Age: 18})`                        | **了解** | 根据非零字段构造条件；零值字段通常会被忽略         |
| `Where(map[string]any{"age": 0})`              | **了解** | 用 map 条件，可表达零值                            |
| `Or("name = ?", name)`                         | **常用** | 添加 OR 条件                                       |
| `Not("name = ?", name)`                        | **了解** | 添加 NOT 条件                                      |
| `Order("age DESC")`                            | **常用** | 排序；排序字段应来自可信代码，不要直接拼接用户输入 |
| `Limit(10)` / `Offset(20)`                   | **常用** | 限制条数 / 跳过条数，常用于分页                    |
| `Distinct("name")`                             | **了解** | 去重                                               |
| `Group("age")` / `Having("count(*) > ?", 1)` | **了解** | 分组与分组条件                                     |
| `Joins("...", args...)`                        | **了解** | Join 查询；SQL 条件中的值应使用参数绑定            |
| `Preload("Orders")`                            | **了解** | 预加载关联数据，避免逐条查询关联记录               |

```go
err := db.Where("is_active = ? AND age >= ?", true, 18).
    Order("created_at DESC").Limit(20).Offset(0).
    Find(&users).Error
```

### 选择字段、统计与结果

| 用法                                  | 分类           | 说明                  |
| ------------------------------------- | -------------- | --------------------- |
| `Select("id", "name")`              | **常用** | 只查询指定字段        |
| `Omit("password")`                  | **了解** | 查询时排除字段        |
| `Count(&count)`                     | **常用** | 统计匹配记录数        |
| `RowsAffected`                      | **常用** | 获取受影响行数        |
| `First(&user, "email = ?", email)`  | **常用** | 查询一条并附加条件    |
| `First(&user, map[string]any{...})` | **了解** | 使用 map 构造查询条件 |

```go
var count int64
err := db.Model(&User{}).Where("is_active = ?", true).Count(&count).Error
```

## 3. 新增

| 用法                                    | 分类           | 说明                                     |
| --------------------------------------- | -------------- | ---------------------------------------- |
| `Create(&user)`                       | **常用** | 新增一条；主键等生成字段通常回填到结构体 |
| `Create(&users)`                      | **常用** | 批量新增切片中的记录                     |
| `CreateInBatches(&users, 100)`        | **了解** | 指定批次大小批量新增                     |
| `Select("Name", "Age").Create(&user)` | **了解** | 只写入指定字段                           |
| `Omit("Field").Create(&user)`         | **了解** | 新增时忽略指定字段                       |

```go
user := User{Name: "Alice", Age: 20}
result := db.Create(&user)
if result.Error != nil {
    // 处理错误
}
fmt.Println(user.ID, result.RowsAffected)
```

## 4. 更新

| 用法                                     | 分类           | 说明                                                             |
| ---------------------------------------- | -------------- | ---------------------------------------------------------------- |
| `Save(&user)`                          | **了解** | 保存整个对象；主键存在时更新，不存在时新增。注意可能写入所有字段 |
| `Updates(User{...})`                   | **常用** | 更新多个非零字段；零值字段默认会被忽略                           |
| `Updates(map[string]any{...})`         | **常用** | 更新 map 中列出的字段，可更新为 `0`、`false`、`""`         |
| `Update("name", value)`                | **常用** | 更新单列                                                         |
| `UpdateColumn(...)`                    | **了解** | 更新列，跳过钩子和自动更新时间等行为                             |
| `UpdateColumns(...)`                   | **了解** | 更新多列，跳过钩子和自动更新时间等行为                           |
| `Select("Name", "Age").Updates(&user)` | **了解** | 指定要更新的字段                                                 |
| `Omit("Name").Updates(&user)`          | **了解** | 排除指定字段                                                     |

```go
// 更新非零字段
err := db.Model(&User{}).Where("id = ?", 1).
    Updates(User{Name: "Alice", Age: 0}).Error // Age=0 默认会被忽略

// 用 map 明确更新零值
err = db.Model(&User{}).Where("id = ?", 1).
    Updates(map[string]any{"age": 0, "is_active": false}).Error
```

> 更新时通常加上 `Where` 条件，避免误更新整张表。GORM 默认会阻止无条件批量更新；不要为了绕过保护而随意启用 `AllowGlobalUpdate`。

## 5. 删除

| 用法                                   | 分类           | 说明                         |
| -------------------------------------- | -------------- | ---------------------------- |
| `Delete(&user, id)`                  | **常用** | 按主键删除一条               |
| `Where(...).Delete(&User{})`         | **常用** | 按条件删除匹配记录           |
| `Unscoped().Delete(&user)`           | **了解** | 永久删除软删除记录；谨慎使用 |
| `Unscoped().Where(...).Find(&users)` | **了解** | 查询软删除记录               |

```go
result := db.Delete(&User{}, 1)
err := result.Error
rows := result.RowsAffected
```

如果模型包含 `gorm.DeletedAt`（例如嵌入 `gorm.Model`），`Delete` 默认执行软删除：设置删除时间，不会立即从数据库物理移除。普通查询默认不返回软删除记录。

## 6. 原生 SQL 与表达式

| 用法                                                         | 分类           | 说明                                                    |
| ------------------------------------------------------------ | -------------- | ------------------------------------------------------- |
| `Raw("SELECT ...", args...).Scan(&result)`                 | **常用** | 执行原生查询并映射结果                                  |
| `Exec("UPDATE ...", args...)`                              | **常用** | 执行原生写入、更新或删除 SQL                            |
| `db.Model(&User{}).Update("age", gorm.Expr("age + ?", 1))` | **了解** | 在数据库端执行表达式                                    |
| `ToSQL(func(tx *gorm.DB) *gorm.DB {...})`                  | **了解** | 生成 SQL 字符串，适合调试；生成结果不要直接执行用户输入 |

```go
var users []User
err := db.Raw("SELECT * FROM users WHERE age > ?", 18).Scan(&users).Error

result := db.Exec("UPDATE users SET age = age + ? WHERE id = ?", 1, 10)
```

## 7. 事务

| 用法                                              | 分类           | 说明                                    |
| ------------------------------------------------- | -------------- | --------------------------------------- |
| `db.Transaction(func(tx *gorm.DB) error {...})` | **常用** | 回调返回 `nil` 则提交，返回错误则回滚 |
| `tx.Begin()` / `Commit()` / `Rollback()`    | **了解** | 手动控制事务                            |

```go
err := db.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&user).Error; err != nil {
        return err // 回滚
    }
    return tx.Create(&profile).Error // nil 时提交
})
```

## 8. 关联与钩子（了解）

| 用法                                     | 说明                             |
| ---------------------------------------- | -------------------------------- |
| `Preload("Orders")`                    | 预加载关联记录，通常使用额外查询 |
| `Joins("Company")`                     | 通过 Join 查询关联数据           |
| `Association("Orders").Append(&order)` | 添加关联                         |
| `Association("Orders").Delete(&order)` | 移除关联关系                     |
| `Association("Orders").Clear()`        | 清空关联关系                     |
| `Association("Orders").Count()`        | 统计关联记录                     |
| `BeforeCreate` / `AfterCreate`       | 创建前后钩子                     |
| `BeforeUpdate` / `AfterUpdate`       | 更新前后钩子                     |
| `BeforeDelete` / `AfterDelete`       | 删除前后钩子                     |
| `BeforeSave` / `AfterSave`           | 保存前后钩子                     |

## 9. 链式查询辅助方法（了解）

| 用法                            | 说明                             |
| ------------------------------- | -------------------------------- |
| `Scopes(scope1, scope2)`      | 复用查询条件函数                 |
| `Session(&gorm.Session{...})` | 配置本次会话行为                 |
| `WithContext(ctx)`            | 传入上下文，用于取消或超时控制   |
| `Debug()`                     | 输出本次操作的 SQL 日志          |
| `Distinct(...)`               | 查询去重结果                     |
| `Clauses(...)`                | 添加数据库子句，如锁定等高级能力 |

## 10. 错误处理与安全提示

| 场景               | 示例                                       |
| ------------------ | ------------------------------------------ |
| 检查查询或写入错误 | `if result.Error != nil { ... }`         |
| 判断记录不存在     | `errors.Is(err, gorm.ErrRecordNotFound)` |
| 获取影响行数       | `result.RowsAffected`                    |
| 绑定查询参数       | `db.Where("name = ?", name)`             |

```go
err := db.Where("email = ?", email).First(&user).Error
if errors.Is(err, gorm.ErrRecordNotFound) {
    // 没查到记录
} else if err != nil {
    // 其他数据库错误
}
```

不要把用户输入直接拼进 SQL 字符串。例如应写 `Where("name = ?", name)`，而不是 `Where("name = '" + name + "'")`。`?` 用来绑定**值**，表名、列名和排序表达式通常不能用 `?` 代替；动态字段名需从代码中的白名单选择。

## 11. 快速记忆

| 目的     | 典型写法                                                      |
| -------- | ------------------------------------------------------------- |
| 指定表   | `db.Table("users")`                                         |
| 指定模型 | `db.Model(&User{})`                                         |
| 查一条   | `db.Where("id = ?", id).First(&user)`                       |
| 查多条   | `db.Where("age > ?", age).Find(&users)`                     |
| 新增     | `db.Create(&user)`                                          |
| 更新     | `db.Model(&user).Updates(map[string]any{...})`              |
| 删除     | `db.Delete(&User{}, id)`                                    |
| 统计     | `db.Model(&User{}).Where(...).Count(&count)`                |
| 分页     | `db.Order(...).Limit(pageSize).Offset(offset).Find(&users)` |
| 原生查询 | `db.Raw("SELECT ... WHERE id = ?", id).Scan(&result)`       |
| 事务     | `db.Transaction(func(tx *gorm.DB) error { ... })`           |
