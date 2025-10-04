package main

import (
	"log"
	"table_tool/common"
	"table_tool/excel"
)

func main(){
	common.MySqlInit()
	defer common.MySqlFini()
	err:=excel.ReadExcelToMysql()
	if err!= nil {
		log.Printf("push excel to mysql error: %v",err)
	}
}