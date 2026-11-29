package models

// Статистика расходов по категориям
type CategoryStat struct {
    Category string `json:"category"`
    Total    int    `json:"total"`
}

// Статистика расходов по месяцам
type MonthlyStat struct {
    Month int `json:"month"`
    Total int `json:"total"`
}
