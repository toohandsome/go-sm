package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"github.com/myserver/go-server/models"
)

// DatabaseTableInfo 数据库表信息
type DatabaseTableInfo struct {
	Name    string `json:"name"`
	Count   int64  `json:"count"`
	Columns []DatabaseColumnInfo `json:"columns"`
}

// DatabaseColumnInfo 数据库列信息
type DatabaseColumnInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Primary  bool   `json:"primary"`
}

// DatabaseQueryRequest 数据库查询请求
type DatabaseQueryRequest struct {
	SQL string `json:"sql" binding:"required"`
}

// DatabaseQueryResponse 数据库查询响应
type DatabaseQueryResponse struct {
	Columns []string                 `json:"columns"`
	Rows    []map[string]interface{} `json:"rows"`
	Message string                   `json:"message,omitempty"`
}

// GetDatabaseTables 获取所有数据库表信息
func GetDatabaseTables(c *gin.Context) {
	db := models.GetDB()
	
	// 获取所有表名
	var tables []string
	rows, err := db.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Rows()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	
	for rows.Next() {
		var tableName string
		rows.Scan(&tableName)
		tables = append(tables, tableName)
	}
	
	// 获取每个表的详细信息
	var tableInfos []DatabaseTableInfo
	for _, tableName := range tables {
		// 获取表记录数
		var count int64
		db.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName)).Row().Scan(&count)
		
		// 获取表结构
		columns, err := getTableColumns(db, tableName)
		if err != nil {
			continue
		}
		
		tableInfos = append(tableInfos, DatabaseTableInfo{
			Name:    tableName,
			Count:   count,
			Columns: columns,
		})
	}
	
	c.JSON(http.StatusOK, tableInfos)
}

// GetTableData 获取指定表的数据
func GetTableData(c *gin.Context) {
	tableName := c.Param("table")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 1000 {
		limit = 50
	}
	
	offset := (page - 1) * limit
	
	db := models.GetDB()
	
	// 验证表名是否存在
	if !isValidTable(db, tableName) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "表不存在"})
		return
	}
	
	// 获取总记录数
	var total int64
	db.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName)).Row().Scan(&total)
	
	// 获取数据
	rows, err := db.Raw(fmt.Sprintf("SELECT * FROM %s LIMIT %d OFFSET %d", tableName, limit, offset)).Rows()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	
	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	// 读取数据
	var data []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		
		rows.Scan(valuePtrs...)
		
		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		data = append(data, row)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  data,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// ExecuteSQL 执行SQL语句
func ExecuteSQL(c *gin.Context) {
	var request DatabaseQueryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	db := models.GetDB()
	sql := strings.TrimSpace(request.SQL)
	
	// 安全检查：禁止危险操作
	dangerousKeywords := []string{"DROP", "TRUNCATE", "ALTER"}
	sqlUpper := strings.ToUpper(sql)
	for _, keyword := range dangerousKeywords {
		if strings.Contains(sqlUpper, keyword) {
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("禁止执行包含 %s 的SQL语句", keyword)})
			return
		}
	}
	
	// 判断是查询还是修改操作
	if strings.HasPrefix(sqlUpper, "SELECT") {
		// 查询操作
		rows, err := db.Raw(sql).Rows()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()
		
		// 获取列名
		columns, err := rows.Columns()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		
		// 读取数据
		var data []map[string]interface{}
		for rows.Next() {
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range values {
				valuePtrs[i] = &values[i]
			}
			
			rows.Scan(valuePtrs...)
			
			row := make(map[string]interface{})
			for i, col := range columns {
				val := values[i]
				if b, ok := val.([]byte); ok {
					row[col] = string(b)
				} else {
					row[col] = val
				}
			}
			data = append(data, row)
		}
		
		c.JSON(http.StatusOK, DatabaseQueryResponse{
			Columns: columns,
			Rows:    data,
		})
	} else {
		// 修改操作（INSERT, UPDATE, DELETE）
		result := db.Exec(sql)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}
		
		c.JSON(http.StatusOK, DatabaseQueryResponse{
			Message: fmt.Sprintf("操作成功，影响了 %d 行", result.RowsAffected),
		})
	}
}

// 辅助函数：获取表的列信息
func getTableColumns(db *gorm.DB, tableName string) ([]DatabaseColumnInfo, error) {
	rows, err := db.Raw(fmt.Sprintf("PRAGMA table_info(%s)", tableName)).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var columns []DatabaseColumnInfo
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, pk int
		var defaultValue interface{}
		
		rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk)
		
		columns = append(columns, DatabaseColumnInfo{
			Name:     name,
			Type:     dataType,
			Nullable: notNull == 0,
			Primary:  pk == 1,
		})
	}
	
	return columns, nil
}

// 辅助函数：验证表名是否存在
func isValidTable(db *gorm.DB, tableName string) bool {
	var count int
	db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", tableName).Row().Scan(&count)
	return count > 0
}