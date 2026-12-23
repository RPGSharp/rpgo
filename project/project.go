// Package project 编辑器的事件数据层：GORM + SQLite（纯 Go 驱动）。
//
// 这里的类型会被 mygo.Bind 暴露给前端，导出的方法和文档注释
// 由 `mygo generate` 转成 src/mygo.ts 里的类型安全调用。
package project

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Event 是一个事件条目。BlocksJSON 存 Blockly 工作区序列化结果，
// 不做关系化拆分（见架构决策：积木树用 JSON 列）。
type Event struct {
	ID         int64  `gorm:"primaryKey" json:"id"`
	Order      int    `gorm:"column:sort_order" json:"order"` // order 是 SQLite 保留字
	Name       string `json:"name"`
	BlocksJSON string `gorm:"type:text" json:"-"`
}

// EventInfo 是发给前端的条目摘要（不含积木正文）。
type EventInfo struct {
	ID    int64  `json:"id"`
	Order int    `json:"order"`
	Name  string `json:"name"`
}

// Project 是绑定给前端的编辑数据服务。
type Project struct {
	mu sync.Mutex
	db *gorm.DB
}

// New 返回服务实例；数据库在首次调用时才打开（那时应用已就绪，
// 能拿到用户数据目录）。
func New() *Project {
	return &Project{}
}

func (p *Project) ensure() error {
	if p.db != nil {
		return nil
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return fmt.Errorf("取应用数据目录失败: %w", err)
	}
	db, err := gorm.Open(sqlite.Open(filepath.Join(dir, "rpgo.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	if err := db.AutoMigrate(&Event{}); err != nil {
		return err
	}
	var count int64
	db.Model(&Event{}).Count(&count)
	if count == 0 {
		db.Create(&[]Event{
			{Order: 0, Name: "开始事件"},
			{Order: 1, Name: "测试事件"},
		})
	}
	p.db = db
	return nil
}

// ListEvents 返回全部事件，按 Order 排序。
func (p *Project) ListEvents() ([]EventInfo, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensure(); err != nil {
		return nil, err
	}
	var events []Event
	if err := p.db.Order("sort_order").Find(&events).Error; err != nil {
		return nil, err
	}
	infos := make([]EventInfo, 0, len(events))
	for _, e := range events {
		infos = append(infos, EventInfo{ID: e.ID, Order: e.Order, Name: e.Name})
	}
	return infos, nil
}

// AddEvent 新建事件并返回它，blocksJSON 为工作区初始内容（可为空串）。
func (p *Project) AddEvent(name string, blocksJSON string) (EventInfo, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensure(); err != nil {
		return EventInfo{}, err
	}
	if name == "" {
		return EventInfo{}, fmt.Errorf("事件名不能为空")
	}
	var last Event
	order := 0
	if p.db.Order("sort_order desc").First(&last).Error == nil {
		order = last.Order + 1
	}
	ev := Event{Order: order, Name: name, BlocksJSON: blocksJSON}
	if err := p.db.Create(&ev).Error; err != nil {
		return EventInfo{}, err
	}
	return EventInfo{ID: ev.ID, Order: ev.Order, Name: ev.Name}, nil
}

// RenameEvent 重命名事件。
func (p *Project) RenameEvent(id int64, name string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensure(); err != nil {
		return err
	}
	res := p.db.Model(&Event{}).Where("id = ?", id).Update("name", name)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("事件 %d 不存在", id)
	}
	return nil
}

// DeleteEvent 删除事件。
func (p *Project) DeleteEvent(id int64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensure(); err != nil {
		return err
	}
	return p.db.Delete(&Event{}, id).Error
}

// LoadBlocks 返回事件的 Blockly 工作区 JSON；从未编辑过时为空串。
func (p *Project) LoadBlocks(id int64) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensure(); err != nil {
		return "", err
	}
	var ev Event
	if err := p.db.First(&ev, id).Error; err != nil {
		return "", err
	}
	return ev.BlocksJSON, nil
}

// SaveBlocks 保存整个工作区 JSON（发布/运行时由 engine/blockjson 解码为 IR）。
func (p *Project) SaveBlocks(id int64, blocksJSON string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensure(); err != nil {
		return err
	}
	res := p.db.Model(&Event{}).Where("id = ?", id).Update("blocks_json", blocksJSON)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("事件 %d 不存在", id)
	}
	return nil
}
