package main

import (
	"fmt"

	"geeorm"
	"geeorm/session"

	_ "github.com/mattn/go-sqlite3"
)

// User 定义用户模型，geeorm 会根据 struct 字段自动推断数据库表结构。
// 导出的字段会被映射为数据库列，未导出的字段会被忽略。
// struct tag `geeorm:"..."` 用于添加列约束（如 PRIMARY KEY, NOT NULL 等）。
type User struct {
	ID   int    `geeorm:"PRIMARY KEY AUTOINCREMENT"`
	Name string `geeorm:"NOT NULL"`
	Age  int
	City string
}

// BeforeInsert 是 Hook 方法，在 Insert 之前自动调用。
// 方法签名必须为 func(*session.Session) error。
func (u *User) BeforeInsert(s *session.Session) error {
	fmt.Printf("  [Hook] BeforeInsert: 即将插入用户 %s\n", u.Name)
	return nil
}

// AfterInsert 是 Hook 方法，在 Insert 之后自动调用。
func (u *User) AfterInsert(s *session.Session) error {
	fmt.Printf("  [Hook] AfterInsert: 已插入用户 %s, ID=%d\n", u.Name, u.ID)
	return nil
}

func main() {
	// ========================================================================
	// 1. 创建 Engine — 连接数据库
	// ========================================================================
	fmt.Println("=== 1. 创建 Engine，连接 SQLite 数据库 ===")
	engine, err := geeorm.NewEngine("sqlite3", "gee.db")
	if err != nil {
		panic(err)
	}
	defer engine.Close()

	s := engine.NewSession()

	// 清理旧表（确保示例可重复运行）
	_, _ = s.Raw("DROP TABLE IF EXISTS User;").Exec()
	fmt.Println("旧表已清理")

	// ========================================================================
	// 2. Migrate — 根据 struct 自动建表/迁移
	// ========================================================================
	fmt.Println("\n=== 2. Migrate: 自动建表 ===")
	if err := engine.Migrate(&User{}); err != nil {
		panic(err)
	}
	fmt.Println("Migrate 成功: User 表已根据 struct 自动创建")

	// ========================================================================
	// 3. Insert — 插入记录
	// ========================================================================
	fmt.Println("\n=== 3. Insert: 插入记录 ===")

	// 插入多条记录（手动指定 ID，因为 ORM 会将所有字段包括主键写入 INSERT）
	users := []*User{
		{ID: 1, Name: "Tom", Age: 18, City: "Beijing"},
		{ID: 2, Name: "Sam", Age: 22, City: "Shanghai"},
		{ID: 3, Name: "Alice", Age: 25, City: "Shenzhen"},
		{ID: 4, Name: "Bob", Age: 20, City: "Beijing"},
		{ID: 5, Name: "Eve", Age: 30, City: "Guangzhou"},
	}
	for _, u := range users {
		n, err := s.Insert(u)
		if err != nil {
			panic(err)
		}
		fmt.Printf("  插入 %s: %d 条记录受影响\n", u.Name, n)
	}

	// Insert 也支持批量插入多条记录：
	// s.Insert(&User{...}, &User{...}, &User{...})

	// ========================================================================
	// 4. Find — 查询记录
	// ========================================================================
	fmt.Println("\n=== 4. Find: 查询所有记录 ===")
	var allUsers []User
	if err := s.Find(&allUsers); err != nil {
		panic(err)
	}
	fmt.Printf("共查询到 %d 条记录:\n", len(allUsers))
	for _, u := range allUsers {
		fmt.Printf("  User{ID: %d, Name: %s, Age: %d, City: %s}\n",
			u.ID, u.Name, u.Age, u.City)
	}

	// ========================================================================
	// 5. Where + Find — 条件查询
	// ========================================================================
	fmt.Println("\n=== 5. Where + Find: 条件查询 ===")
	var beijingUsers []User
	if err := s.Where("City = ?", "Beijing").Find(&beijingUsers); err != nil {
		panic(err)
	}
	fmt.Printf("北京用户 (%d 人):\n", len(beijingUsers))
	for _, u := range beijingUsers {
		fmt.Printf("  User{ID: %d, Name: %s, Age: %d, City: %s}\n",
			u.ID, u.Name, u.Age, u.City)
	}

	// ========================================================================
	// 6. Where + OrderBy + Limit — 组合条件查询
	// ========================================================================
	fmt.Println("\n=== 6. Where + OrderBy + Limit: 组合查询 ===")
	var youngUsers []User
	if err := s.Where("Age > ?", 18).
		OrderBy("Age ASC").
		Limit(3).
		Find(&youngUsers); err != nil {
		panic(err)
	}
	fmt.Println("年龄 > 18 的前3个用户（按年龄升序）:")
	for _, u := range youngUsers {
		fmt.Printf("  User{ID: %d, Name: %s, Age: %d, City: %s}\n",
			u.ID, u.Name, u.Age, u.City)
	}

	// ========================================================================
	// 7. First — 查询单条记录
	// ========================================================================
	fmt.Println("\n=== 7. First: 查询单条记录 ===")
	var shanghaiUser User
	if err := s.Where("City = ?", "Shanghai").First(&shanghaiUser); err != nil {
		fmt.Printf("查询失败: %v\n", err)
	} else {
		fmt.Printf("上海用户: User{ID: %d, Name: %s, Age: %d, City: %s}\n",
			shanghaiUser.ID, shanghaiUser.Name, shanghaiUser.Age, shanghaiUser.City)
	}

	// First 找不到记录时返回 ErrNotFound
	var notFound User
	if err := s.Where("Name = ?", "Nobody").First(&notFound); err != nil {
		fmt.Printf("First 未找到 (预期行为): %v\n", err)
	}

	// ========================================================================
	// 8. Count — 统计记录数
	// ========================================================================
	fmt.Println("\n=== 8. Count: 统计记录数 ===")
	total, err := s.Model(&User{}).Count()
	if err != nil {
		panic(err)
	}
	fmt.Printf("总用户数: %d\n", total)

	beijingCount, err := s.Model(&User{}).Where("City = ?", "Beijing").Count()
	if err != nil {
		panic(err)
	}
	fmt.Printf("北京用户数: %d\n", beijingCount)

	// ========================================================================
	// 9. Update — 更新记录
	// ========================================================================
	fmt.Println("\n=== 9. Update: 更新记录 ===")

	// 方式一：使用 key-value 参数对
	var affected int64
	affected, err = s.Model(&User{}).Where("Name = ?", "Tom").
		Update("Age", 19, "City", "Hangzhou")
	if err != nil {
		panic(err)
	}
	fmt.Printf("更新 Tom (key-value 方式): %d 条记录受影响\n", affected)

	// 方式二：使用 map[string]interface{} 参数
	affected, err = s.Model(&User{}).Where("Name = ?", "Bob").Update(map[string]any{
		"Age":  21,
		"City": "Chengdu",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("更新 Bob (map 方式): %d 条记录受影响\n", affected)

	// 验证更新结果
	var tom User
	if err := s.Where("Name = ?", "Tom").First(&tom); err != nil {
		panic(err)
	}
	fmt.Printf("更新后的 Tom: User{ID: %d, Name: %s, Age: %d, City: %s}\n",
		tom.ID, tom.Name, tom.Age, tom.City)

	// ========================================================================
	// 10. Transaction — 事务操作（Insert + Update 组合）
	// ========================================================================
	fmt.Println("\n=== 10. Transaction: 事务操作 ===")
	result, err := engine.Transaction(func(sess *session.Session) (any, error) {
		// 在事务中插入新用户
		_, err := sess.Insert(&User{Name: "Charlie", Age: 28, City: "Wuhan"})
		if err != nil {
			return nil, err
		}
		fmt.Println("  事务内: 插入 Charlie 成功")

		// 在事务中更新记录
		affected, err := sess.Model(&User{}).Where("City = ?", "Beijing").
			Update("Age", 21)
		if err != nil {
			return nil, err
		}
		fmt.Printf("  事务内: 更新了 %d 个北京用户\n", affected)

		return "事务提交成功", nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("事务返回: %v\n", result)

	// ========================================================================
	// 11. 最终查询 — 验证所有操作结果
	// ========================================================================
	fmt.Println("\n=== 11. 最终查询: 所有用户 ===")
	var finalUsers []User
	if err := s.Find(&finalUsers); err != nil {
		panic(err)
	}
	fmt.Printf("共 %d 条记录:\n", len(finalUsers))
	for _, u := range finalUsers {
		fmt.Printf("  User{ID: %d, Name: %s, Age: %d, City: %s}\n",
			u.ID, u.Name, u.Age, u.City)
	}

	// ========================================================================
	// 12. Delete — 删除记录
	// ========================================================================
	fmt.Println("\n=== 12. Delete: 删除记录 ===")
	affected, err = s.Model(&User{}).Where("Name = ?", "Eve").Delete()
	if err != nil {
		panic(err)
	}
	fmt.Printf("删除 Eve: %d 条记录受影响\n", affected)

	// 验证删除成功
	if err := s.Where("Name = ?", "Eve").First(&notFound); err != nil {
		fmt.Printf("验证: Eve 已被删除 (%v)\n", err)
	}

	fmt.Println("\n=== 示例程序运行结束 ===")
}
