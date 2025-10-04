package excel

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"table_tool/common"
	"table_tool/tablelock"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type ColumnInfo struct {
	ColumnName string `gorm:"column:COLUMN_NAME"`
	ColumnType string `gorm:"column:COLUMN_TYPE"`
}

var typeMapping = map[string][]string{
	"string": {"varchar", "text", "char"},
	"int":    {"int", "bigint", "smallint"},
	"float":  {"float", "double", "decimal"},
	"bool":   {"tinyint"},
}

// 读取excel文件的数据到mysql中

func ReadExcelToMysql() error {
	files := os.Args[1:]
	if len(files) < 1 {
		return errors.New("请传入excel文件路径")
	}
	var wg sync.WaitGroup
	errChan := make(chan error, len(files))
	for _, file := range files {
		wg.Add(1)
		go func(file string) {
			defer wg.Done()
			fmt.Println("读取文件:", file)
			err := ReadExcelData(file)
			if err != nil {
				errChan <- fmt.Errorf("文件: %s 导入失败: %w", file, err)
			} else {
				fmt.Println("文件导入成功:", file)
			}
		}(file)
	}
	wg.Wait()
	close(errChan)
	// 收集错误
	var errList []string
	for err := range errChan {
		errList = append(errList, err.Error())
	}
	if len(errList) > 0 {
		return fmt.Errorf("导入出错:\n%s", strings.Join(errList, "\n"))
	}
	return nil
}

func ReadExcelData(file string) error {
	f, err := excelize.OpenFile(file)
	if err != nil {
		return err
	}
	// 获取所有的sheet
	defer f.Close()
	sheetList := f.GetSheetList()
	for _, sheetName := range sheetList {
		// 处理单个sheet
		rows, err := f.GetRows(sheetName)
		if err != nil {
			return err
		}

		if len(rows) < 4 {
			return fmt.Errorf("sheet %s 格式不正确", sheetName)
		}
		cols := rows[1]
		types := rows[2]
		err = CheckExcelFormat(common.MysqlDB, sheetName, cols, types)
		if err != nil {
			return err
		}

		// ====== 清空表数据 ======

		tablelock.TableLock.Lock(sheetName)
		if err := common.MysqlDB.Exec(fmt.Sprintf("TRUNCATE TABLE %s", sheetName)).Error; err != nil {
			return fmt.Errorf("清空表 %s 失败: %w", sheetName, err)
		}
		tablelock.TableLock.Unlock(sheetName)
		// ====== 插入数据 ======
		// 生成 insert 语句
		placeholders := make([]string, len(cols)) // 每列占位符
		for i := range placeholders {
			placeholders[i] = "?"
		}

		insertSQL := fmt.Sprintf(
			"INSERT INTO %s (%s) VALUES (%s)",
			sheetName,
			strings.Join(cols, ","),
			strings.Join(placeholders, ","),
		)

		// 遍历数据行（从第4行开始）
		for _, row := range rows[3:] {
			// row 可能比 cols 少（Excel 空单元格），要补齐
			values := make([]interface{}, len(cols))
			for i := range cols {
				if i < len(row) {
					values[i] = row[i]
				} else {
					values[i] = nil
				}
			}

			if err := common.MysqlDB.Exec(insertSQL, values...).Error; err != nil {
				return fmt.Errorf("表 %s 插入数据失败: %w", sheetName, err)
			}
		}
	}

	return nil
}

func CheckExcelFormat(db *gorm.DB, table string, cols, types []string) error {
	var columns []ColumnInfo

	query := `
        SELECT COLUMN_NAME, COLUMN_TYPE
        FROM INFORMATION_SCHEMA.COLUMNS
        WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
    `
	if err := db.Raw(query, table).Scan(&columns).Error; err != nil {
		return err
	}

	if len(columns) == 0 {
		return fmt.Errorf("table: %s not exist in database", table)
	}

	// 转 map，方便对比
	dbCols := make(map[string]string)
	for _, col := range columns {
		dbCols[strings.ToLower(col.ColumnName)] = strings.ToLower(col.ColumnType)
	}

	// 校验字段数量和类型
	for i, col := range cols {
		dbType, ok := dbCols[strings.ToLower(col)]
		if !ok {
			return fmt.Errorf("table %s missing column: %s", table, col)
		}

		excelType := strings.ToLower(types[i])
		validTypes, ok := typeMapping[excelType]
		if !ok {
			return fmt.Errorf("unsupported excel type: %s", excelType)
		}

		// 检查数据库类型是否在映射表里
		match := false
		for _, t := range validTypes {
			if strings.Contains(dbType, t) {
				match = true
				break
			}
		}

		if !match {
			return fmt.Errorf("column %s type not consistent: Excel=%s, DB=%s", col, excelType, dbType)
		}
	}

	return nil
}
