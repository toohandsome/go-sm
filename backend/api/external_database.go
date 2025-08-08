package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/denisenkom/go-mssqldb" // SQL Server driver
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq" // PostgreSQL driver
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
)

// ExternalDatabaseConfig 外部数据库配置
type ExternalDatabaseConfig struct {
	Type     string `json:"type" binding:"required"` // sqlserver 或 postgresql
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port" binding:"required"`
	Database string `json:"database"` // 数据库名称可选
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// SavedExternalDatabaseConfig 保存的外部数据库配置
type SavedExternalDatabaseConfig struct {
	ID        int    `json:"id" db:"id"`
	Name      string `json:"name" binding:"required" db:"name"`
	Type      string `json:"type" binding:"required" db:"type"`
	Host      string `json:"host" binding:"required" db:"host"`
	Port      int    `json:"port" binding:"required" db:"port"`
	Database  string `json:"database" db:"database"` // 数据库名称可选
	Username  string `json:"username" binding:"required" db:"username"`
	Password  string `json:"password" binding:"required" db:"password"`
	CreatedAt string `json:"created_at" db:"created_at"`
}

// ExternalDatabaseInfo 外部数据库信息
type ExternalDatabaseInfo struct {
	Name     string                 `json:"name"`
	Tables   []ExternalTableInfo    `json:"tables"`
	Children []ExternalDatabaseInfo `json:"children,omitempty"`
	Type     string                 `json:"type"` // database, table
	Schema   string                 `json:"schema,omitempty"`
	Database string                 `json:"database,omitempty"`
}

// ExternalTableInfo 外部数据库表信息
type ExternalTableInfo struct {
	Name    string               `json:"name"`
	Schema  string               `json:"schema,omitempty"`
	Count   int64                `json:"count"`
	Columns []ExternalColumnInfo `json:"columns"`
	Type    string               `json:"type"` // table
}

// ExternalColumnInfo 外部数据库列信息
type ExternalColumnInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Primary  bool   `json:"primary"`
}

// ExternalQueryRequest 外部数据库查询请求
type ExternalQueryRequest struct {
	Config ExternalDatabaseConfig `json:"config" binding:"required"`
	SQL    string                 `json:"sql" binding:"required"`
}

// ExternalQueryResponse 外部数据库查询响应
type ExternalQueryResponse struct {
	Columns []string                 `json:"columns"`
	Rows    []map[string]interface{} `json:"rows"`
	Message string                   `json:"message,omitempty"`
}

// TestExternalDatabaseConnection 测试外部数据库连接
func TestExternalDatabaseConnection(c *gin.Context) {
	var config ExternalDatabaseConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db, err := connectToExternalDatabase(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接测试失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "连接成功"})
}

// GetExternalDatabaseStructure 获取外部数据库结构（树状）
func GetExternalDatabaseStructure(c *gin.Context) {
	var config ExternalDatabaseConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db, err := connectToExternalDatabase(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	var structure []ExternalDatabaseInfo

	if config.Type == "sqlserver" {
		if config.Database != "" {
			structure, err = getSQLServerStructure(db, config.Database)
		} else {
			structure, err = getAllSQLServerDatabases(db)
		}
	} else if config.Type == "postgresql" {
		if config.Database != "" {
			structure, err = getPostgreSQLStructure(db, config.Database)
		} else {
			structure, err = getAllPostgreSQLDatabases(db)
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的数据库类型"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取数据库结构失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, structure)
}

// GetExternalTableData 获取外部数据库表数据
func GetExternalTableData(c *gin.Context) {
	var request struct {
		Config    ExternalDatabaseConfig `json:"config" binding:"required"`
		Schema    string                 `json:"schema"`
		TableName string                 `json:"table_name" binding:"required"`
		Page      int                    `json:"page"`
		Limit     int                    `json:"limit"`
		Filters   map[string]interface{} `json:"filters,omitempty"` // 筛选条件
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if request.Page < 1 {
		request.Page = 1
	}
	if request.Limit < 1 || request.Limit > 1000 {
		request.Limit = 50
	}

	db, err := connectToExternalDatabase(request.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	offset := (request.Page - 1) * request.Limit

	// 构建表名
	tableName := request.TableName
	if request.Schema != "" {
		if request.Config.Type == "sqlserver" {
			// SQL Server需要包含数据库名称
			if request.Config.Database != "" {
				tableName = fmt.Sprintf("[%s].[%s].[%s]", request.Config.Database, request.Schema, request.TableName)
			} else {
				tableName = fmt.Sprintf("[%s].[%s]", request.Schema, request.TableName)
			}
		} else {
			// PostgreSQL格式
			tableName = fmt.Sprintf("\"%s\".\"%s\"", request.Schema, request.TableName)
		}
	} else {
		// 没有schema的情况
		if request.Config.Type == "sqlserver" && request.Config.Database != "" {
			tableName = fmt.Sprintf("[%s].[%s]", request.Config.Database, request.TableName)
		}
	}

	// 构建WHERE条件
	var whereClause string
	var filterValues []interface{}
	if len(request.Filters) > 0 {
		var whereParts []string
		for column, value := range request.Filters {
			// 对字段名进行转义处理
			formattedColumn := formatColumnName(column, request.Config.Type)
			whereParts = append(whereParts, formattedColumn+" = ?")
			filterValues = append(filterValues, value)
		}
		whereClause = " WHERE " + strings.Join(whereParts, " AND ")
	}

	// 获取总记录数
	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", tableName, whereClause)
	err = db.QueryRow(countSQL, filterValues...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取记录数失败: " + err.Error()})
		return
	}

	// 获取数据
	var dataSQL string
	if request.Config.Type == "sqlserver" {
		dataSQL = fmt.Sprintf("SELECT * FROM %s%s ORDER BY (SELECT NULL) OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", tableName, whereClause, offset, request.Limit)
	} else {
		dataSQL = fmt.Sprintf("SELECT * FROM %s%s LIMIT %d OFFSET %d", tableName, whereClause, request.Limit, offset)
	}

	rows, err := db.Query(dataSQL, filterValues...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询数据失败: " + err.Error()})
		return
	}
	defer rows.Close()

	// 获取列名
	columns, err := rows.Columns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取列信息失败: " + err.Error()})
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
		"page":  request.Page,
		"limit": request.Limit,
	})
}

// ExecuteExternalSQL 执行外部数据库SQL语句
func ExecuteExternalSQL(c *gin.Context) {
	var request ExternalQueryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db, err := connectToExternalDatabase(request.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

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
		rows, err := db.Query(sql)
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

		c.JSON(http.StatusOK, ExternalQueryResponse{
			Columns: columns,
			Rows:    data,
		})
	} else {
		// 修改操作（INSERT, UPDATE, DELETE）
		result, err := db.Exec(sql)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		c.JSON(http.StatusOK, ExternalQueryResponse{
			Message: fmt.Sprintf("操作成功，影响了 %d 行", rowsAffected),
		})
	}
}

// 连接到外部数据库
func connectToExternalDatabase(config ExternalDatabaseConfig) (*sql.DB, error) {
	var dsn string
	var driverName string

	switch config.Type {
	case "sqlserver":
		driverName = "mssql"
		if config.Database != "" {
			dsn = fmt.Sprintf("server=%s;port=%d;database=%s;user id=%s;password=%s",
				config.Host, config.Port, config.Database, config.Username, config.Password)
		} else {
			// 不指定数据库，连接到默认数据库
			dsn = fmt.Sprintf("server=%s;port=%d;user id=%s;password=%s",
				config.Host, config.Port, config.Username, config.Password)
		}
	case "postgresql":
		driverName = "postgres"
		if config.Database != "" {
			dsn = fmt.Sprintf("host=%s port=%d dbname=%s user=%s password=%s sslmode=disable",
				config.Host, config.Port, config.Database, config.Username, config.Password)
		} else {
			// 连接到postgres默认数据库
			dsn = fmt.Sprintf("host=%s port=%d dbname=postgres user=%s password=%s sslmode=disable",
				config.Host, config.Port, config.Username, config.Password)
		}
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", config.Type)
	}

	return sql.Open(driverName, dsn)
}

// 获取SQL Server数据库结构
func getSQLServerStructure(db *sql.DB, dbName string) ([]ExternalDatabaseInfo, error) {
	// 获取所有schema
	schemaQuery := `
		SELECT DISTINCT schema_name 
		FROM information_schema.schemata 
		WHERE schema_name NOT IN ('information_schema', 'sys', 'db_owner', 'db_accessadmin', 'db_securityadmin', 'db_ddladmin', 'db_backupoperator', 'db_datareader', 'db_datawriter', 'db_denydatareader', 'db_denydatawriter')
		ORDER BY schema_name
	`

	rows, err := db.Query(schemaQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var structure []ExternalDatabaseInfo

	for rows.Next() {
		var schemaName string
		rows.Scan(&schemaName)

		// 获取该schema下的所有表
		tables, err := getSQLServerTables(db, schemaName)
		if err != nil {
			continue
		}

		schemaInfo := ExternalDatabaseInfo{
			Name: schemaName,
			Type: "schema",
		}

		// 将表转换为子节点
		for _, table := range tables {
			schemaInfo.Children = append(schemaInfo.Children, ExternalDatabaseInfo{
				Name:     table.Name,
				Type:     "table",
				Schema:   table.Schema,
				Database: dbName,
			})
		}

		structure = append(structure, schemaInfo)
	}

	return structure, nil
}

// 获取PostgreSQL数据库结构
func getPostgreSQLStructure(db *sql.DB, dbName string) ([]ExternalDatabaseInfo, error) {
	// 获取所有schema
	schemaQuery := `
		SELECT schema_name 
		FROM information_schema.schemata 
		WHERE schema_name NOT IN ('information_schema', 'pg_catalog', 'pg_toast')
		ORDER BY schema_name
	`

	rows, err := db.Query(schemaQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var structure []ExternalDatabaseInfo

	for rows.Next() {
		var schemaName string
		rows.Scan(&schemaName)

		// 获取该schema下的所有表
		tables, err := getPostgreSQLTables(db, schemaName)
		if err != nil {
			continue
		}

		schemaInfo := ExternalDatabaseInfo{
			Name: schemaName,
			Type: "schema",
		}

		// 将表转换为子节点
		for _, table := range tables {
			schemaInfo.Children = append(schemaInfo.Children, ExternalDatabaseInfo{
				Name:     table.Name,
				Type:     "table",
				Schema:   table.Schema,
				Database: dbName,
			})
		}

		structure = append(structure, schemaInfo)
	}

	return structure, nil
}

// 获取SQL Server表信息
func getSQLServerTables(db *sql.DB, schema string) ([]ExternalTableInfo, error) {
	tableQuery := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = ? AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`

	rows, err := db.Query(tableQuery, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []ExternalTableInfo
	for rows.Next() {
		var tableName string
		rows.Scan(&tableName)

		// 获取表记录数
		var count int64
		countSQL := fmt.Sprintf("SELECT COUNT(*) FROM [%s].[%s]", schema, tableName)
		db.QueryRow(countSQL).Scan(&count)

		tables = append(tables, ExternalTableInfo{
			Name:   tableName,
			Schema: schema,
			Count:  count,
			Type:   "table",
		})
	}

	return tables, nil
}

// SaveExternalDatabaseConfig 保存外部数据库配置
func SaveExternalDatabaseConfig(c *gin.Context) {
	var config SavedExternalDatabaseConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	gormDB := models.GetDB()
	db := gormDB.DB() // 获取原始的 *sql.DB
	config.CreatedAt = time.Now().UTC().Format(constants.TimeFormat)

	// 创建表（如果不存在）
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS external_db_configs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			host TEXT NOT NULL,
			port INTEGER NOT NULL,
			database TEXT,
			username TEXT NOT NULL,
			password TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`
	_, err := db.Exec(createTableSQL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建表失败: " + err.Error()})
		return
	}

	// 插入配置
	insertSQL := `
		INSERT INTO external_db_configs (name, type, host, port, database, username, password, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := db.Exec(insertSQL, config.Name, config.Type, config.Host, config.Port, config.Database, config.Username, config.Password, config.CreatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存配置失败: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	config.ID = int(id)

	c.JSON(http.StatusOK, config)
}

// GetExternalDatabaseConfigs 获取所有保存的外部数据库配置
func GetExternalDatabaseConfigs(c *gin.Context) {
	gormDB := models.GetDB()
	db := gormDB.DB() // 获取原始的 *sql.DB

	// 创建表（如果不存在）
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS external_db_configs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			host TEXT NOT NULL,
			port INTEGER NOT NULL,
			database TEXT,
			username TEXT NOT NULL,
			password TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`
	_, err := db.Exec(createTableSQL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建表失败: " + err.Error()})
		return
	}

	// 查询所有配置
	rows, err := db.Query("SELECT id, name, type, host, port, database, username, password, created_at FROM external_db_configs ORDER BY created_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询配置失败: " + err.Error()})
		return
	}
	defer rows.Close()

	var configs []SavedExternalDatabaseConfig
	for rows.Next() {
		var config SavedExternalDatabaseConfig
		err := rows.Scan(&config.ID, &config.Name, &config.Type, &config.Host, &config.Port, &config.Database, &config.Username, &config.Password, &config.CreatedAt)
		if err != nil {
			continue
		}
		configs = append(configs, config)
	}

	c.JSON(http.StatusOK, configs)
}

// DeleteExternalDatabaseConfig 删除外部数据库配置
func DeleteExternalDatabaseConfig(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	gormDB := models.GetDB()
	db := gormDB.DB() // 获取原始的 *sql.DB
	result, err := db.Exec("DELETE FROM external_db_configs WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除配置失败: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "配置不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// ExternalTableRecord 外部数据库表记录操作请求
type ExternalTableRecord struct {
	Config    ExternalDatabaseConfig `json:"config"`
	TableName string                 `json:"tableName"`
	Data      map[string]interface{} `json:"data"`
	Where     map[string]interface{} `json:"where,omitempty"`
}

// AddExternalTableRecord 新增外部数据库表记录
func AddExternalTableRecord(c *gin.Context) {
	var request ExternalTableRecord
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db, err := connectToExternalDatabase(request.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	// 格式化表名
	tableName := formatTableName(request.TableName, request.Config.Type)

	// 构建INSERT语句
	var columns []string
	var placeholders []string
	var values []interface{}

	for column, value := range request.Data {
		// 对字段名进行转义处理
		formattedColumn := formatColumnName(column, request.Config.Type)
		columns = append(columns, formattedColumn)
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}

	insertSQL := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		tableName,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	result, err := db.Exec(insertSQL, values...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "新增记录失败: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("新增成功，影响了 %d 行", rowsAffected),
		"success": true,
	})
}

// UpdateExternalTableRecord 修改外部数据库表记录
func UpdateExternalTableRecord(c *gin.Context) {
	var request ExternalTableRecord
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(request.Where) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少WHERE条件"})
		return
	}

	db, err := connectToExternalDatabase(request.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	// 格式化表名
	tableName := formatTableName(request.TableName, request.Config.Type)

	// 获取表的主键信息
	primaryKeys, err := getPrimaryKeys(db, request.TableName, request.Config.Type)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取主键信息失败: " + err.Error()})
		return
	}

	// 构建UPDATE语句，排除主键字段
	var setParts []string
	var values []interface{}

	for column, value := range request.Data {
		// 检查是否为主键字段，如果是则跳过
		isPrimaryKey := false
		for _, pk := range primaryKeys {
			if column == pk {
				isPrimaryKey = true
				break
			}
		}
		if !isPrimaryKey {
			// 对字段名进行转义处理
			formattedColumn := formatColumnName(column, request.Config.Type)
			setParts = append(setParts, formattedColumn+" = ?")
			values = append(values, value)
		}
	}

	if len(setParts) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有可更新的字段（不能更新主键字段）"})
		return
	}

	var whereParts []string
	for column, value := range request.Where {
		// 对WHERE条件中的字段名进行转义处理
		formattedColumn := formatColumnName(column, request.Config.Type)
		whereParts = append(whereParts, formattedColumn+" = ?")
		values = append(values, value)
	}

	updateSQL := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		tableName,
		strings.Join(setParts, ", "),
		strings.Join(whereParts, " AND "))

	result, err := db.Exec(updateSQL, values...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改记录失败: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("修改成功，影响了 %d 行", rowsAffected),
		"success": true,
	})
}

// DeleteExternalTableRecord 删除外部数据库表记录
func DeleteExternalTableRecord(c *gin.Context) {
	var request ExternalTableRecord
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(request.Where) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少WHERE条件"})
		return
	}

	db, err := connectToExternalDatabase(request.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	// 格式化表名
	tableName := formatTableName(request.TableName, request.Config.Type)

	// 构建DELETE语句
	var whereParts []string
	var values []interface{}

	for column, value := range request.Where {
		// 对WHERE条件中的字段名进行转义处理
		formattedColumn := formatColumnName(column, request.Config.Type)
		whereParts = append(whereParts, formattedColumn+" = ?")
		values = append(values, value)
	}

	deleteSQL := fmt.Sprintf("DELETE FROM %s WHERE %s",
		tableName,
		strings.Join(whereParts, " AND "))

	result, err := db.Exec(deleteSQL, values...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除记录失败: " + err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("删除成功，影响了 %d 行", rowsAffected),
		"success": true,
	})
}

// 获取PostgreSQL表信息
func getPostgreSQLTables(db *sql.DB, schema string) ([]ExternalTableInfo, error) {
	tableQuery := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = $1 AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`

	rows, err := db.Query(tableQuery, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []ExternalTableInfo
	for rows.Next() {
		var tableName string
		rows.Scan(&tableName)

		// 获取表记录数
		var count int64
		countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM "%s"."%s"`, schema, tableName)
		db.QueryRow(countSQL).Scan(&count)

		tables = append(tables, ExternalTableInfo{
			Name:   tableName,
			Schema: schema,
			Count:  count,
			Type:   "table",
		})
	}

	return tables, nil
}

// 获取所有SQL Server数据库
func getAllSQLServerDatabases(db *sql.DB) ([]ExternalDatabaseInfo, error) {
	databaseQuery := `
		SELECT name 
		FROM sys.databases 
		WHERE name NOT IN ('master', 'tempdb', 'model', 'msdb')
		ORDER BY name
	`

	rows, err := db.Query(databaseQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var structure []ExternalDatabaseInfo
	for rows.Next() {
		var dbName string
		rows.Scan(&dbName)

		structure = append(structure, ExternalDatabaseInfo{
			Name: dbName,
			Type: "database",
		})
	}

	return structure, nil
}

// 获取所有PostgreSQL数据库
func getAllPostgreSQLDatabases(db *sql.DB) ([]ExternalDatabaseInfo, error) {
	databaseQuery := `
		SELECT datname 
		FROM pg_database 
		WHERE datistemplate = false AND datname NOT IN ('postgres')
		ORDER BY datname
	`

	rows, err := db.Query(databaseQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var structure []ExternalDatabaseInfo
	for rows.Next() {
		var dbName string
		rows.Scan(&dbName)

		structure = append(structure, ExternalDatabaseInfo{
			Name: dbName,
			Type: "database",
		})
	}

	return structure, nil
}

// getPrimaryKeys 获取表的主键信息
func getPrimaryKeys(db *sql.DB, tableName string, dbType string) ([]string, error) {
	var primaryKeys []string

	if dbType == "sqlserver" {
		// 解析表名，提取数据库名、模式名和表名
		parts := strings.Split(tableName, ".")
		var database, schema, table string

		if len(parts) == 3 {
			database = strings.Trim(parts[0], "[]")
			schema = strings.Trim(parts[1], "[]")
			table = strings.Trim(parts[2], "[]")
		} else if len(parts) == 2 {
			schema = strings.Trim(parts[0], "[]")
			table = strings.Trim(parts[1], "[]")
		} else {
			table = strings.Trim(tableName, "[]")
			schema = "dbo" // 默认模式
		}

		query := `
			SELECT c.COLUMN_NAME
			FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS tc
			JOIN INFORMATION_SCHEMA.CONSTRAINT_COLUMN_USAGE c
				ON tc.CONSTRAINT_NAME = c.CONSTRAINT_NAME
			WHERE tc.CONSTRAINT_TYPE = 'PRIMARY KEY'
				AND tc.TABLE_NAME = ?
				AND tc.TABLE_SCHEMA = ?`

		if database != "" {
			query += " AND tc.TABLE_CATALOG = ?"
			rows, err := db.Query(query, table, schema, database)
			if err != nil {
				return nil, err
			}
			defer rows.Close()

			for rows.Next() {
				var columnName string
				if err := rows.Scan(&columnName); err != nil {
					return nil, err
				}
				primaryKeys = append(primaryKeys, columnName)
			}
		} else {
			rows, err := db.Query(query, table, schema)
			if err != nil {
				return nil, err
			}
			defer rows.Close()

			for rows.Next() {
				var columnName string
				if err := rows.Scan(&columnName); err != nil {
					return nil, err
				}
				primaryKeys = append(primaryKeys, columnName)
			}
		}
	} else if dbType == "postgresql" {
		// 解析表名，提取模式名和表名
		parts := strings.Split(tableName, ".")
		var schema, table string

		if len(parts) == 2 {
			schema = strings.Trim(parts[0], `"`)
			table = strings.Trim(parts[1], `"`)
		} else {
			table = strings.Trim(tableName, `"`)
			schema = "public" // 默认模式
		}

		query := `
			SELECT a.attname
			FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = (SELECT oid FROM pg_class WHERE relname = $1 AND relnamespace = (SELECT oid FROM pg_namespace WHERE nspname = $2))
				AND i.indisprimary`

		rows, err := db.Query(query, table, schema)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var columnName string
			if err := rows.Scan(&columnName); err != nil {
				return nil, err
			}
			primaryKeys = append(primaryKeys, columnName)
		}
	}

	return primaryKeys, nil
}

// formatTableName 格式化表名以适应不同的数据库类型
func formatTableName(tableName string, dbType string) string {
	// 如果表名已经包含了完整的格式（包含点号），直接返回
	if strings.Contains(tableName, ".") {
		if dbType == "sqlserver" {
			// 对于SQL Server，确保使用方括号包围
			parts := strings.Split(tableName, ".")
			for i, part := range parts {
				if !strings.HasPrefix(part, "[") {
					parts[i] = "[" + part + "]"
				}
			}
			return strings.Join(parts, ".")
		} else if dbType == "postgresql" {
			// 对于PostgreSQL，确保使用双引号包围
			parts := strings.Split(tableName, ".")
			for i, part := range parts {
				if !strings.HasPrefix(part, "\"") {
					parts[i] = "\"" + part + "\""
				}
			}
			return strings.Join(parts, ".")
		}
	}

	// 如果是简单表名，根据数据库类型添加适当的引号
	if dbType == "sqlserver" {
		return "[" + tableName + "]"
	} else if dbType == "postgresql" {
		return "\"" + tableName + "\""
	}

	return tableName
}

// formatColumnName 格式化字段名以适应不同的数据库类型，避免与关键字冲突
func formatColumnName(columnName string, dbType string) string {
	// 如果字段名已经被转义，直接返回
	if dbType == "sqlserver" {
		if strings.HasPrefix(columnName, "[") && strings.HasSuffix(columnName, "]") {
			return columnName
		}
		return "[" + columnName + "]"
	} else if dbType == "postgresql" {
		if strings.HasPrefix(columnName, "\"") && strings.HasSuffix(columnName, "\"") {
			return columnName
		}
		return "\"" + columnName + "\""
	}

	return columnName
}

// TableStructureColumn 表结构列信息
type TableStructureColumn struct {
	ColumnName   string  `json:"column_name"`
	DataType     string  `json:"data_type"`
	MaxLength    *int    `json:"max_length"`
	Precision    *int    `json:"precision"`
	Scale        *int    `json:"scale"`
	IsNullable   bool    `json:"is_nullable"`
	IsPrimaryKey bool    `json:"is_primary_key"`
	DefaultValue *string `json:"default_value"`
	IsEditing    bool    `json:"is_editing"`
}

// GetExternalTableStructure 获取外部数据库表结构
func GetExternalTableStructure(c *gin.Context) {
	var request struct {
		Config    ExternalDatabaseConfig `json:"config" binding:"required"`
		Schema    string                 `json:"schema"`
		TableName string                 `json:"table_name" binding:"required"`
		Database  string                 `json:"database"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果请求中指定了数据库名称，更新配置中的数据库名称
	config := request.Config
	if request.Database != "" {
		config.Database = request.Database
	}

	db, err := connectToExternalDatabase(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "连接失败: " + err.Error()})
		return
	}
	defer db.Close()

	// 构建完整表名
	fullTableName := request.TableName
	if request.Schema != "" {
		if request.Config.Type == "sqlserver" {
			if request.Database != "" {
				fullTableName = fmt.Sprintf("[%s].[%s].[%s]", request.Database, request.Schema, request.TableName)
			} else {
				fullTableName = fmt.Sprintf("[%s].[%s]", request.Schema, request.TableName)
			}
		} else {
			fullTableName = fmt.Sprintf("\"%s\".\"%s\"", request.Schema, request.TableName)
		}
	} else {
		if request.Config.Type == "sqlserver" && request.Database != "" {
			fullTableName = fmt.Sprintf("[%s].[%s]", request.Database, request.TableName)
		}
	}

	// 获取主键信息
	primaryKeys, err := getPrimaryKeys(db, fullTableName, request.Config.Type)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取主键信息失败: " + err.Error()})
		return
	}

	primaryKeyMap := make(map[string]bool)
	for _, pk := range primaryKeys {
		primaryKeyMap[pk] = true
	}

	var columns []TableStructureColumn

	if request.Config.Type == "sqlserver" {
		// SQL Server 查询表结构
		query := `
			SELECT 
				c.COLUMN_NAME,
				c.DATA_TYPE,
				c.CHARACTER_MAXIMUM_LENGTH,
				c.NUMERIC_PRECISION,
				c.NUMERIC_SCALE,
				CASE WHEN c.IS_NULLABLE = 'YES' THEN 1 ELSE 0 END as IS_NULLABLE,
				c.COLUMN_DEFAULT
			FROM INFORMATION_SCHEMA.COLUMNS c
			WHERE c.TABLE_NAME = ?`

		// 构建查询参数
		var queryParams []interface{}
		queryParams = append(queryParams, request.TableName)

		// 如果指定了Schema，添加Schema条件
		if request.Schema != "" {
			query += " AND c.TABLE_SCHEMA = ?"
			queryParams = append(queryParams, request.Schema)
		}

		// 如果指定了Database，添加Database条件
		if request.Database != "" {
			query += " AND c.TABLE_CATALOG = ?"
			queryParams = append(queryParams, request.Database)
		}

		rows, err := db.Query(query, queryParams...)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询表结构失败: " + err.Error()})
			return
		}
		defer rows.Close()

		for rows.Next() {
			var column TableStructureColumn
			var isNullable int
			err := rows.Scan(
				&column.ColumnName,
				&column.DataType,
				&column.MaxLength,
				&column.Precision,
				&column.Scale,
				&isNullable,
				&column.DefaultValue,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "读取列信息失败: " + err.Error()})
				return
			}

			column.IsNullable = isNullable == 1
			column.IsPrimaryKey = primaryKeyMap[column.ColumnName]
			columns = append(columns, column)
		}
	} else if request.Config.Type == "postgresql" {
		// PostgreSQL 查询表结构
		query := `
			SELECT 
				c.column_name,
				c.data_type,
				c.character_maximum_length,
				c.numeric_precision,
				c.numeric_scale,
				CASE WHEN c.is_nullable = 'YES' THEN true ELSE false END as is_nullable,
				c.column_default
			FROM information_schema.columns c
			WHERE c.table_name = $1 AND c.table_schema = $2
			ORDER BY c.ordinal_position`

		rows, err := db.Query(query, request.TableName, request.Schema)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询表结构失败: " + err.Error()})
			return
		}
		defer rows.Close()

		for rows.Next() {
			var column TableStructureColumn
			err := rows.Scan(
				&column.ColumnName,
				&column.DataType,
				&column.MaxLength,
				&column.Precision,
				&column.Scale,
				&column.IsNullable,
				&column.DefaultValue,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "读取列信息失败: " + err.Error()})
				return
			}

			column.IsPrimaryKey = primaryKeyMap[column.ColumnName]
			columns = append(columns, column)
		}
	}

	c.JSON(http.StatusOK, gin.H{"columns": columns})
}
